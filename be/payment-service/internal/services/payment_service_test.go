package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type mockQuerier struct {
	providers    map[uuid.UUID]db.PaymentProvider
	transactions map[uuid.UUID]db.PaymentTransaction
}

func newMockQuerier() *mockQuerier {
	return &mockQuerier{
		providers:    make(map[uuid.UUID]db.PaymentProvider),
		transactions: make(map[uuid.UUID]db.PaymentTransaction),
	}
}

func (m *mockQuerier) CountPaymentProviders(_ context.Context) (int64, error) {
	return int64(len(m.providers)), nil
}

func (m *mockQuerier) CountPaymentTransactionsByUserID(_ context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	for _, tx := range m.transactions {
		if tx.UserID == userID {
			count++
		}
	}
	return count, nil
}

func (m *mockQuerier) CreatePaymentProvider(_ context.Context, arg db.CreatePaymentProviderParams) (db.PaymentProvider, error) {
	for _, p := range m.providers {
		if p.Code == arg.Code {
			return db.PaymentProvider{}, errors.New("duplicate code")
		}
	}
	now := time.Now()
	p := db.PaymentProvider{
		ID:        uuid.New(),
		Code:      arg.Code,
		Name:      arg.Name,
		IsActive:  arg.IsActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.providers[p.ID] = p
	return p, nil
}

func (m *mockQuerier) CreatePaymentTransaction(_ context.Context, arg db.CreatePaymentTransactionParams) (db.PaymentTransaction, error) {
	now := time.Now()
	tx := db.PaymentTransaction{
		ID:             uuid.New(),
		OrderID:        arg.OrderID,
		UserID:         arg.UserID,
		ProviderID:     arg.ProviderID,
		Amount:         arg.Amount,
		Currency:       arg.Currency,
		Status:         dto.PaymentStatusNotStarted,
		IdempotencyKey: arg.IdempotencyKey,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	m.transactions[tx.ID] = tx
	return tx, nil
}

func (m *mockQuerier) DeletePaymentProvider(_ context.Context, id uuid.UUID) error {
	delete(m.providers, id)
	return nil
}

func (m *mockQuerier) GetPaymentProviderByCode(_ context.Context, code string) (db.PaymentProvider, error) {
	for _, p := range m.providers {
		if p.Code == code {
			return p, nil
		}
	}
	return db.PaymentProvider{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetPaymentProviderByID(_ context.Context, id uuid.UUID) (db.PaymentProvider, error) {
	p, ok := m.providers[id]
	if !ok {
		return db.PaymentProvider{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockQuerier) GetPaymentTransactionByID(_ context.Context, id uuid.UUID) (db.PaymentTransaction, error) {
	tx, ok := m.transactions[id]
	if !ok {
		return db.PaymentTransaction{}, pgx.ErrNoRows
	}
	return tx, nil
}

func (m *mockQuerier) GetPaymentTransactionByIdempotencyKey(_ context.Context, key string) (db.PaymentTransaction, error) {
	for _, tx := range m.transactions {
		if tx.IdempotencyKey == key {
			return tx, nil
		}
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetPaymentTransactionByOrderID(_ context.Context, orderID uuid.UUID) (db.PaymentTransaction, error) {
	for _, tx := range m.transactions {
		if tx.OrderID == orderID {
			return tx, nil
		}
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) ListActivePaymentProviders(_ context.Context) ([]db.PaymentProvider, error) {
	var res []db.PaymentProvider
	for _, p := range m.providers {
		if p.IsActive {
			res = append(res, p)
		}
	}
	return res, nil
}

func (m *mockQuerier) ListPaymentProviders(_ context.Context, _ db.ListPaymentProvidersParams) ([]db.PaymentProvider, error) {
	var res []db.PaymentProvider
	for _, p := range m.providers {
		res = append(res, p)
	}
	return res, nil
}

func (m *mockQuerier) ListPaymentTransactionsByUserID(_ context.Context, arg db.ListPaymentTransactionsByUserIDParams) ([]db.PaymentTransaction, error) {
	var res []db.PaymentTransaction
	for _, tx := range m.transactions {
		if tx.UserID == arg.UserID {
			res = append(res, tx)
		}
	}
	return res, nil
}

func (m *mockQuerier) UpdatePaymentProvider(_ context.Context, arg db.UpdatePaymentProviderParams) (db.PaymentProvider, error) {
	p, ok := m.providers[arg.ID]
	if !ok {
		return db.PaymentProvider{}, pgx.ErrNoRows
	}
	p.Code = arg.Code
	p.Name = arg.Name
	p.IsActive = arg.IsActive
	p.UpdatedAt = time.Now()
	m.providers[p.ID] = p
	return p, nil
}

type mockPaymentRepo struct {
	q *mockQuerier
}

func (r *mockPaymentRepo) Queries() db.Querier { return r.q }
func (r *mockPaymentRepo) GetPool() *pgxpool.Pool { return nil }
func (r *mockPaymentRepo) ExecTx(ctx context.Context, fn func(q db.Querier) error) error {
	return fn(r.q)
}

func TestPaymentProviderCRUD(t *testing.T) {
	repo := &mockPaymentRepo{q: newMockQuerier()}
	svc := NewPaymentProviderService(repo)
	ctx := context.Background()

	created, err := svc.Create(ctx, dto.CreatePaymentProviderRequest{
		Code: "vnpay",
		Name: "VNPay",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if created.Code != "VNPAY" || !created.IsActive {
		t.Fatalf("unexpected provider: %+v", created)
	}

	got, err := svc.GetByID(ctx, created.ID)
	if err != nil || got.ID != created.ID {
		t.Fatalf("GetByID failed: %v", err)
	}

	inactive := false
	updated, err := svc.Update(ctx, created.ID, dto.UpdatePaymentProviderRequest{
		Code:     "vnpay_qr",
		Name:     "VNPay QR",
		IsActive: &inactive,
	})
	if err != nil || updated.Code != "VNPAY_QR" || updated.IsActive {
		t.Fatalf("Update failed: %+v, err=%v", updated, err)
	}

	if err := svc.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := svc.GetByID(ctx, created.ID); !errors.Is(err, dto.ErrProviderNotFound) {
		t.Fatalf("expected ErrProviderNotFound, got %v", err)
	}
}

func TestCreatePaymentTransaction_NotStarted(t *testing.T) {
	repo := &mockPaymentRepo{q: newMockQuerier()}
	providerSvc := NewPaymentProviderService(repo)
	txSvc := NewPaymentTransactionService(repo)
	ctx := context.Background()

	provider, err := providerSvc.Create(ctx, dto.CreatePaymentProviderRequest{
		Code: "MOMO",
		Name: "MoMo",
	})
	if err != nil {
		t.Fatalf("provider Create failed: %v", err)
	}

	userID := uuid.New()
	orderID := uuid.New()

	tx, err := txSvc.CreatePaymentTransaction(ctx, userID, dto.CreatePaymentTransactionRequest{
		OrderID:        orderID,
		ProviderID:     provider.ID,
		Amount:         500000,
		Currency:       "vnd",
		IdempotencyKey: "pay-" + orderID.String(),
	})
	if err != nil {
		t.Fatalf("CreatePaymentTransaction failed: %v", err)
	}
	if tx.Status != dto.PaymentStatusNotStarted {
		t.Fatalf("expected status NOT_STARTED, got %s", tx.Status)
	}
	if tx.Currency != "VND" {
		t.Fatalf("expected currency VND, got %s", tx.Currency)
	}

	// Idempotent retry returns same transaction
	tx2, err := txSvc.CreatePaymentTransaction(ctx, userID, dto.CreatePaymentTransactionRequest{
		OrderID:        orderID,
		ProviderID:     provider.ID,
		Amount:         500000,
		IdempotencyKey: "pay-" + orderID.String(),
	})
	if err != nil || tx2.ID != tx.ID {
		t.Fatalf("expected idempotent transaction %s, got %+v, err=%v", tx.ID, tx2, err)
	}
}
