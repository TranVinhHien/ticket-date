package services

import (
	"context"
	"errors"
	"strings"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type PaymentTransactionService interface {
	CreatePaymentTransaction(ctx context.Context, userID uuid.UUID, req dto.CreatePaymentTransactionRequest) (*dto.PaymentTransactionResponse, error)
	GetByID(ctx context.Context, userID uuid.UUID, id uuid.UUID) (*dto.PaymentTransactionResponse, error)
	GetByOrderID(ctx context.Context, userID uuid.UUID, orderID uuid.UUID) (*dto.PaymentTransactionResponse, error)
	ListMyTransactions(ctx context.Context, userID uuid.UUID, page, limit int) ([]dto.PaymentTransactionResponse, int64, error)
}

type paymentTransactionService struct {
	repo repository.PaymentRepository
}

func NewPaymentTransactionService(repo repository.PaymentRepository) PaymentTransactionService {
	return &paymentTransactionService{repo: repo}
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
	if req.Amount <= 0 {
		return nil, dto.ErrInvalidAmount
	}

	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		return nil, dto.ErrInvalidIdempotencyKey
	}

	currency := strings.ToUpper(strings.TrimSpace(req.Currency))
	if currency == "" {
		currency = "VND"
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

	// Check if a payment transaction already exists for this order
	if _, err := s.repo.Queries().GetPaymentTransactionByOrderID(ctx, req.OrderID); err == nil {
		return nil, dto.ErrPaymentAlreadyExists
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	tx, err := s.repo.Queries().CreatePaymentTransaction(ctx, db.CreatePaymentTransactionParams{
		OrderID:        req.OrderID,
		UserID:         userID,
		ProviderID:     req.ProviderID,
		Amount:         req.Amount,
		Currency:       currency,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, dto.ErrPaymentAlreadyExists
		}
		return nil, err
	}

	return mapTransactionToDTO(tx), nil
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
		ProviderTransactionID: tx.ProviderTransactionID,
		CheckoutURL:           tx.CheckoutUrl,
		IdempotencyKey:        tx.IdempotencyKey,
		CreatedAt:             tx.CreatedAt,
		UpdatedAt:             tx.UpdatedAt,
	}
}
