package services

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	pbOrder "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/order"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	defaultPayCodePrefix = "TD"
	payCodeRandomLen     = 8
	payCodeAlphabet      = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
)

type PaymentTransactionService interface {
	CreatePaymentTransaction(ctx context.Context, userID uuid.UUID, req dto.CreatePaymentTransactionRequest) (*dto.PaymentTransactionResponse, error)
	GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*dto.PaymentTransactionResponse, error)
	GetByOrderID(ctx context.Context, userID uuid.UUID, orderID uuid.UUID) (*dto.PaymentTransactionResponse, error)
	ListMyTransactions(ctx context.Context, userID uuid.UUID, page, limit int) ([]dto.PaymentTransactionResponse, int64, error)
}

type paymentTransactionService struct {
	repo          repository.PaymentRepository
	orderClient   pbOrder.OrderServiceClient
	registry      *providers.Registry
	payCodePrefix string
}

func NewPaymentTransactionService(
	repo repository.PaymentRepository,
	orderClient pbOrder.OrderServiceClient,
	registry *providers.Registry,
	payCodePrefix string,
) PaymentTransactionService {
	prefix := strings.ToUpper(strings.TrimSpace(payCodePrefix))
	if prefix == "" {
		prefix = defaultPayCodePrefix
	}
	return &paymentTransactionService{
		repo:          repo,
		orderClient:   orderClient,
		registry:      registry,
		payCodePrefix: prefix,
	}
}

func (s *paymentTransactionService) CreatePaymentTransaction(
	ctx context.Context,
	userID uuid.UUID,
	req dto.CreatePaymentTransactionRequest,
) (*dto.PaymentTransactionResponse, error) {
	if userID == uuid.Nil {
		return nil, dto.ErrInvalidUserID
	}
	if req.OrderID == uuid.Nil {
		return nil, dto.ErrInvalidOrderID
	}
	if req.ProviderID == uuid.Nil {
		return nil, dto.ErrInvalidProviderID
	}

	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		return nil, dto.ErrInvalidIdempotencyKey
	}

	// Idempotency check
	existingByKey, err := s.repo.Queries().GetPaymentTransactionByIdempotencyKey(ctx, idempotencyKey)
	if err == nil {
		if existingByKey.UserID != userID {
			return nil, dto.ErrPaymentForbidden
		}
		return mapTransactionToDTO(existingByKey), nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Validate provider exists and is active
	provider, err := s.repo.Queries().GetPaymentProviderByID(ctx, req.ProviderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, dto.ErrProviderNotFound
		}
		return nil, err
	}
	if !provider.IsActive {
		return nil, dto.ErrProviderInactive
	}

	// Fetch authoritative order details via internal gRPC
	if s.orderClient == nil {
		return nil, dto.ErrOrderServiceUnavailable
	}
	orderResp, err := s.orderClient.GetOrderByID(ctx, &pbOrder.GetOrderByIDRequest{
		OrderId: req.OrderID.String(),
	})
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.NotFound:
				return nil, dto.ErrOrderNotFound
			case codes.InvalidArgument:
				return nil, dto.ErrInvalidOrderID
			}
		}
		return nil, fmt.Errorf("%w: %v", dto.ErrOrderServiceUnavailable, err)
	}
	order := orderResp.GetOrder()
	if order == nil {
		return nil, dto.ErrOrderNotFound
	}
	if order.GetUserId() != userID.String() {
		return nil, dto.ErrPaymentForbidden
	}
	if !strings.EqualFold(order.GetStatus(), "RESERVED") {
		return nil, dto.ErrOrderNotPayable
	}
	var expiredAt *time.Time
	if order.GetExpiresAt() != nil {
		exp := order.GetExpiresAt().AsTime()
		if !exp.After(time.Now()) {
			return nil, dto.ErrOrderExpired
		}
		expiredAt = &exp
	}
	if order.GetTotalAmount() <= 0 {
		return nil, dto.ErrInvalidAmount
	}

	currency := strings.ToUpper(strings.TrimSpace(order.GetCurrency()))
	if currency == "" {
		currency = "VND"
	}

	// Check if a payment transaction already exists for this order
	if _, err := s.repo.Queries().GetPaymentTransactionByOrderID(ctx, req.OrderID); err == nil {
		return nil, dto.ErrPaymentAlreadyExists
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	if s.registry == nil {
		return nil, providers.ErrProviderNotRegistered
	}
	adapter, err := s.registry.Get(provider.Code)
	if err != nil {
		return nil, err
	}

	// Retry on unique payment_code collision
	const maxAttempts = 5
	randomLen := config.App.SePay.PayCodeRandomLen
	if randomLen <= 0 {
		randomLen = payCodeRandomLen
	}
	for attempt := 0; attempt < maxAttempts; attempt++ {
		payCode, genErr := generatePaymentCode(s.payCodePrefix, randomLen)
		if genErr != nil {
			return nil, genErr
		}

		out, createErr := adapter.CreatePayment(ctx, providers.CreatePaymentInput{
			OrderID:     req.OrderID.String(),
			PaymentCode: payCode,
			Amount:      order.GetTotalAmount(),
			Currency:    currency,
			Description: payCode,
			ExpiredAt:   expiredAt,
		})
		if createErr != nil {
			return nil, createErr
		}

		var checkoutURL *string
		if strings.TrimSpace(out.CheckoutURL) != "" {
			u := out.CheckoutURL
			checkoutURL = &u
		}

		tx, err := s.repo.Queries().CreatePaymentTransaction(ctx, db.CreatePaymentTransactionParams{
			OrderID:               req.OrderID,
			UserID:                userID,
			ProviderID:            req.ProviderID,
			Amount:                order.GetTotalAmount(),
			Currency:              currency,
			Status:                dto.PaymentStatusExecuting,
			PaymentCode:           &payCode,
			CheckoutUrl:           checkoutURL,
			ProviderTransactionID: out.ProviderTransactionID,
			ExpiredAt:             expiredAt,
			IdempotencyKey:        idempotencyKey,
		})
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				if strings.Contains(pgErr.ConstraintName, "payment_code") {
					continue
				}
				return nil, dto.ErrPaymentAlreadyExists
			}
			return nil, err
		}

		return mapTransactionToDTO(tx), nil
	}

	return nil, errors.New("failed to allocate unique payment_code after retries")
}

func (s *paymentTransactionService) GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*dto.PaymentTransactionResponse, error) {
	tx, err := s.repo.Queries().GetPaymentTransactionByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, dto.ErrPaymentNotFound
		}
		return nil, err
	}
	if tx.UserID != userID {
		return nil, dto.ErrPaymentForbidden
	}
	return mapTransactionToDTO(tx), nil
}

func (s *paymentTransactionService) GetByOrderID(ctx context.Context, userID uuid.UUID, orderID uuid.UUID) (*dto.PaymentTransactionResponse, error) {
	tx, err := s.repo.Queries().GetPaymentTransactionByOrderID(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, dto.ErrPaymentNotFound
		}
		return nil, err
	}
	if tx.UserID != userID {
		return nil, dto.ErrPaymentForbidden
	}
	return mapTransactionToDTO(tx), nil
}

func (s *paymentTransactionService) ListMyTransactions(ctx context.Context, userID uuid.UUID, page, limit int) ([]dto.PaymentTransactionResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := int32((page - 1) * limit)

	total, err := s.repo.Queries().CountPaymentTransactionsByUserID(ctx, userID)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.repo.Queries().ListPaymentTransactionsByUserID(ctx, db.ListPaymentTransactionsByUserIDParams{
		UserID: userID,
		Limit:  int32(limit),
		Offset: offset,
	})
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.PaymentTransactionResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, *mapTransactionToDTO(r))
	}

	return items, total, nil
}

func mapTransactionToDTO(tx db.PaymentTransaction) *dto.PaymentTransactionResponse {
	return &dto.PaymentTransactionResponse{
		ID:                    tx.ID,
		OrderID:               tx.OrderID,
		UserID:                tx.UserID,
		ProviderID:            tx.ProviderID,
		Amount:                tx.Amount,
		Currency:              strings.TrimSpace(tx.Currency),
		Status:                tx.Status,
		PaymentCode:           tx.PaymentCode,
		ProviderTransactionID: tx.ProviderTransactionID,
		CheckoutURL:           tx.CheckoutUrl,
		ReferenceCode:         tx.ReferenceCode,
		PaidAmount:            tx.PaidAmount,
		PaidAt:                tx.PaidAt,
		ExpiredAt:             tx.ExpiredAt,
		IdempotencyKey:        tx.IdempotencyKey,
		CreatedAt:             tx.CreatedAt,
		UpdatedAt:             tx.UpdatedAt,
	}
}

func generatePaymentCode(prefix string, randomLen int) (string, error) {
	if randomLen <= 0 {
		randomLen = payCodeRandomLen
	}
	buf := make([]byte, randomLen)
	maxIdx := big.NewInt(int64(len(payCodeAlphabet)))
	for i := range buf {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		buf[i] = payCodeAlphabet[n.Int64()]
	}
	return prefix + string(buf), nil
}
