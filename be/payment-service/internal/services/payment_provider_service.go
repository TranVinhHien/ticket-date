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

type PaymentProviderService interface {
	Create(ctx context.Context, req dto.CreatePaymentProviderRequest) (*dto.PaymentProviderResponse, error)
	GetByID(ctx context.Context, id uuid.UUID) (*dto.PaymentProviderResponse, error)
	List(ctx context.Context, page, limit int) ([]dto.PaymentProviderResponse, int64, error)
	ListActive(ctx context.Context) ([]dto.PaymentProviderResponse, error)
	Update(ctx context.Context, id uuid.UUID, req dto.UpdatePaymentProviderRequest) (*dto.PaymentProviderResponse, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type paymentProviderService struct {
	repo repository.PaymentRepository
}

func NewPaymentProviderService(repo repository.PaymentRepository) PaymentProviderService {
	return &paymentProviderService{repo: repo}
}

func (s *paymentProviderService) Create(ctx context.Context, req dto.CreatePaymentProviderRequest) (*dto.PaymentProviderResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		return nil, dto.ErrInvalidProviderCode
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, dto.ErrInvalidProviderName
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	provider, err := s.repo.Queries().CreatePaymentProvider(ctx, db.CreatePaymentProviderParams{
		Code:     code,
		Name:     name,
		IsActive: isActive,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, dto.ErrProviderCodeExists
		}
		return nil, err
	}

	return mapProviderToDTO(provider), nil
}

func (s *paymentProviderService) GetByID(ctx context.Context, id uuid.UUID) (*dto.PaymentProviderResponse, error) {
	provider, err := s.repo.Queries().GetPaymentProviderByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, dto.ErrProviderNotFound
		}
		return nil, err
	}

	return mapProviderToDTO(provider), nil
}

func (s *paymentProviderService) List(ctx context.Context, page, limit int) ([]dto.PaymentProviderResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	offset := int32((page - 1) * limit)

	total, err := s.repo.Queries().CountPaymentProviders(ctx)
	if err != nil {
		return nil, 0, err
	}

	rows, err := s.repo.Queries().ListPaymentProviders(ctx, db.ListPaymentProvidersParams{
		Limit:  int32(limit),
		Offset: offset,
	})
	if err != nil {
		return nil, 0, err
	}

	items := make([]dto.PaymentProviderResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, *mapProviderToDTO(r))
	}

	return items, total, nil
}

func (s *paymentProviderService) ListActive(ctx context.Context) ([]dto.PaymentProviderResponse, error) {
	rows, err := s.repo.Queries().ListActivePaymentProviders(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]dto.PaymentProviderResponse, 0, len(rows))
	for _, r := range rows {
		items = append(items, *mapProviderToDTO(r))
	}

	return items, nil
}

func (s *paymentProviderService) Update(ctx context.Context, id uuid.UUID, req dto.UpdatePaymentProviderRequest) (*dto.PaymentProviderResponse, error) {
	if _, err := s.repo.Queries().GetPaymentProviderByID(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, dto.ErrProviderNotFound
		}
		return nil, err
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		return nil, dto.ErrInvalidProviderCode
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, dto.ErrInvalidProviderName
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	provider, err := s.repo.Queries().UpdatePaymentProvider(ctx, db.UpdatePaymentProviderParams{
		ID:       id,
		Code:     code,
		Name:     name,
		IsActive: isActive,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, dto.ErrProviderCodeExists
		}
		return nil, err
	}

	return mapProviderToDTO(provider), nil
}

func (s *paymentProviderService) Delete(ctx context.Context, id uuid.UUID) error {
	if _, err := s.repo.Queries().GetPaymentProviderByID(ctx, id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return dto.ErrProviderNotFound
		}
		return err
	}

	if err := s.repo.Queries().DeletePaymentProvider(ctx, id); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" {
			return dto.ErrProviderInUse
		}
		return err
	}

	return nil
}

func mapProviderToDTO(p db.PaymentProvider) *dto.PaymentProviderResponse {
	return &dto.PaymentProviderResponse{
		ID:        p.ID,
		Code:      p.Code,
		Name:      p.Name,
		IsActive:  p.IsActive,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
