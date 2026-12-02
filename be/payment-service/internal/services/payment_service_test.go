package services

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	pbOrder "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/order"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/db"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type mockQuerier struct {
	mu           sync.Mutex
	providers    map[uuid.UUID]db.PaymentProvider
	transactions map[uuid.UUID]db.PaymentTransaction
	webhooks     map[string]db.PaymentWebhookEvent
	cursors      map[uuid.UUID]db.ReconciliationCursor
	reconciled   map[string]struct{}
}

func newMockQuerier() *mockQuerier {
	return &mockQuerier{
		providers:    make(map[uuid.UUID]db.PaymentProvider),
		transactions: make(map[uuid.UUID]db.PaymentTransaction),
		webhooks:     make(map[string]db.PaymentWebhookEvent),
		cursors:      make(map[uuid.UUID]db.ReconciliationCursor),
		reconciled:   make(map[string]struct{}),
	}
}

func (m *mockQuerier) CountPaymentProviders(_ context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return int64(len(m.providers)), nil
}

func (m *mockQuerier) CountPaymentTransactionsByUserID(_ context.Context, userID uuid.UUID) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var count int64
	for _, tx := range m.transactions {
		if tx.UserID == userID {
			count++
		}
	}
	return count, nil
}

func (m *mockQuerier) CreatePaymentProvider(_ context.Context, arg db.CreatePaymentProviderParams) (db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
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
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	tx := db.PaymentTransaction{
		ID:                    uuid.New(),
		OrderID:               arg.OrderID,
		UserID:                arg.UserID,
		ProviderID:            arg.ProviderID,
		Amount:                arg.Amount,
		Currency:              arg.Currency,
		Status:                arg.Status,
		PaymentCode:           arg.PaymentCode,
		CheckoutUrl:           arg.CheckoutUrl,
		ProviderTransactionID: arg.ProviderTransactionID,
		ExpiredAt:             arg.ExpiredAt,
		IdempotencyKey:        arg.IdempotencyKey,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	m.transactions[tx.ID] = tx
	return tx, nil
}

func (m *mockQuerier) DeletePaymentProvider(_ context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.providers, id)
	return nil
}

func (m *mockQuerier) GetPaymentProviderByCode(_ context.Context, code string) (db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, p := range m.providers {
		if strings.EqualFold(p.Code, code) {
			return p, nil
		}
	}
	return db.PaymentProvider{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetPaymentProviderByID(_ context.Context, id uuid.UUID) (db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.providers[id]
	if !ok {
		return db.PaymentProvider{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockQuerier) GetPaymentTransactionByID(_ context.Context, id uuid.UUID) (db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tx, ok := m.transactions[id]
	if !ok {
		return db.PaymentTransaction{}, pgx.ErrNoRows
	}
	return tx, nil
}

func (m *mockQuerier) GetPaymentTransactionByIdempotencyKey(_ context.Context, key string) (db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, tx := range m.transactions {
		if tx.IdempotencyKey == key {
			return tx, nil
		}
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetPaymentTransactionByOrderID(_ context.Context, orderID uuid.UUID) (db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, tx := range m.transactions {
		if tx.OrderID == orderID {
			return tx, nil
		}
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetPaymentTransactionByPaymentCode(_ context.Context, paymentCode string) (db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, tx := range m.transactions {
		if tx.PaymentCode != nil && strings.EqualFold(*tx.PaymentCode, paymentCode) {
			return tx, nil
		}
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) MarkPaymentTransactionSuccessAtomic(_ context.Context, arg db.MarkPaymentTransactionSuccessAtomicParams) (db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for id, tx := range m.transactions {
		if tx.PaymentCode == nil || !strings.EqualFold(*tx.PaymentCode, arg.PaymentCode) {
			continue
		}
		if tx.Status != dto.PaymentStatusNotStarted && tx.Status != dto.PaymentStatusExecuting {
			continue
		}
		if tx.Amount != arg.PaidAmount {
			continue
		}
		if tx.ExpiredAt != nil && !tx.ExpiredAt.After(now) {
			continue
		}
		tx.Status = dto.PaymentStatusSuccess
		tx.ProviderTransactionID = arg.ProviderTransactionID
		tx.ReferenceCode = arg.ReferenceCode
		tx.PaidAmount = arg.PaidAmount
		tx.PaidAt = arg.PaidAt
		tx.UpdatedAt = now
		m.transactions[id] = tx
		return tx, nil
	}
	return db.PaymentTransaction{}, pgx.ErrNoRows
}

func (m *mockQuerier) InsertWebhookEventIgnoreConflict(_ context.Context, arg db.InsertWebhookEventIgnoreConflictParams) (db.PaymentWebhookEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	evID := ""
	if arg.ProviderEventID != nil {
		evID = *arg.ProviderEventID
	}
	key := arg.ProviderID.String() + ":" + evID
	if _, exists := m.webhooks[key]; exists {
		return db.PaymentWebhookEvent{}, pgx.ErrNoRows
	}
	ev := db.PaymentWebhookEvent{
		ID:               uuid.New(),
		ProviderID:       arg.ProviderID,
		ProviderEventID:  arg.ProviderEventID,
		EventType:        arg.EventType,
		Payload:          arg.Payload,
		ProcessingStatus: "PENDING",
		ReceivedAt:       time.Now(),
	}
	m.webhooks[key] = ev
	return ev, nil
}

func (m *mockQuerier) GetWebhookEventByProviderEventID(_ context.Context, arg db.GetWebhookEventByProviderEventIDParams) (db.PaymentWebhookEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	evID := ""
	if arg.ProviderEventID != nil {
		evID = *arg.ProviderEventID
	}
	key := arg.ProviderID.String() + ":" + evID
	ev, ok := m.webhooks[key]
	if !ok {
		return db.PaymentWebhookEvent{}, pgx.ErrNoRows
	}
	return ev, nil
}

func (m *mockQuerier) UpdateWebhookEventVerdict(_ context.Context, arg db.UpdateWebhookEventVerdictParams) (db.PaymentWebhookEvent, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, ev := range m.webhooks {
		if ev.ID == arg.ID {
			now := time.Now()
			ev.PaymentTransactionID = arg.PaymentTransactionID
			ev.ProcessingStatus = arg.ProcessingStatus
			ev.Verdict = arg.Verdict
			ev.ErrorReason = arg.ErrorReason
			ev.ProcessedAt = &now
			m.webhooks[k] = ev
			return ev, nil
		}
	}
	return db.PaymentWebhookEvent{}, pgx.ErrNoRows
}

func (m *mockQuerier) GetReconciliationCursor(_ context.Context, providerID uuid.UUID) (db.ReconciliationCursor, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.cursors[providerID]
	if !ok {
		return db.ReconciliationCursor{}, pgx.ErrNoRows
	}
	return c, nil
}

func (m *mockQuerier) UpsertReconciliationCursor(_ context.Context, arg db.UpsertReconciliationCursorParams) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.cursors[arg.ProviderID] = db.ReconciliationCursor{
		ProviderID:  arg.ProviderID,
		LastSinceID: arg.LastSinceID,
		UpdatedAt:   time.Now(),
	}
	return nil
}

func (m *mockQuerier) InsertProcessedReconciliationTxIgnoreConflict(_ context.Context, arg db.InsertProcessedReconciliationTxIgnoreConflictParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := arg.ProviderID.String() + ":" + arg.ApiTransactionID
	if _, ok := m.reconciled[key]; ok {
		return 0, nil
	}
	m.reconciled[key] = struct{}{}
	return 1, nil
}

func (m *mockQuerier) ListActivePaymentProviders(_ context.Context) ([]db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []db.PaymentProvider
	for _, p := range m.providers {
		if p.IsActive {
			res = append(res, p)
		}
	}
	return res, nil
}

func (m *mockQuerier) ListPaymentProviders(_ context.Context, _ db.ListPaymentProvidersParams) ([]db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []db.PaymentProvider
	for _, p := range m.providers {
		res = append(res, p)
	}
	return res, nil
}

func (m *mockQuerier) ListPaymentTransactionsByUserID(_ context.Context, arg db.ListPaymentTransactionsByUserIDParams) ([]db.PaymentTransaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res []db.PaymentTransaction
	for _, tx := range m.transactions {
		if tx.UserID == arg.UserID {
			res = append(res, tx)
		}
	}
	return res, nil
}

func (m *mockQuerier) UpdatePaymentProvider(_ context.Context, arg db.UpdatePaymentProviderParams) (db.PaymentProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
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

func (r *mockPaymentRepo) Queries() db.Querier  { return r.q }
func (r *mockPaymentRepo) GetPool() *pgxpool.Pool { return nil }
func (r *mockPaymentRepo) ExecTx(ctx context.Context, fn func(q db.Querier) error) error {
	return fn(r.q)
}

type mockOrderClient struct {
	order *pbOrder.Order
	err   error
}

func (m *mockOrderClient) GetOrderByID(_ context.Context, _ *pbOrder.GetOrderByIDRequest, _ ...grpc.CallOption) (*pbOrder.GetOrderByIDResponse, error) {
	if m.err != nil {
		return nil, m.err
	}
	return &pbOrder.GetOrderByIDResponse{Order: m.order}, nil
}

func signSePay(secret, ts string, body []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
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

func TestCreatePaymentTransaction_ViaGRPC(t *testing.T) {
	repo := &mockPaymentRepo{q: newMockQuerier()}
	providerSvc := NewPaymentProviderService(repo)

	cfg := &config.Config{
		SePay: config.SePayConfig{
			BankCode:       "MB",
			AccountNumber:  "0123456789",
			PayCodePrefix:  "TD",
			VietQRTemplate: "compact",
		},
	}
	registry := providers.NewDefaultRegistry(cfg)

	userID := uuid.New()
	orderID := uuid.New()
	orderClient := &mockOrderClient{
		order: &pbOrder.Order{
			Id:          orderID.String(),
			UserId:      userID.String(),
			OrderCode:   "ORD-001",
			TotalAmount: 500000,
			Currency:    "VND",
			Status:      "RESERVED",
			ExpiresAt:   timestamppb.New(time.Now().Add(15 * time.Minute)),
		},
	}

	txSvc := NewPaymentTransactionService(repo, orderClient, registry, "TD")
	ctx := context.Background()

	provider, err := providerSvc.Create(ctx, dto.CreatePaymentProviderRequest{
		Code: "SEPAY",
		Name: "SePay VietQR",
	})
	if err != nil {
		t.Fatalf("provider Create failed: %v", err)
	}

	tx, err := txSvc.CreatePaymentTransaction(ctx, userID, dto.CreatePaymentTransactionRequest{
		OrderID:        orderID,
		ProviderID:     provider.ID,
		IdempotencyKey: "pay-" + orderID.String(),
	})
	if err != nil {
		t.Fatalf("CreatePaymentTransaction failed: %v", err)
	}
	if tx.Status != dto.PaymentStatusExecuting {
		t.Fatalf("expected status EXECUTING, got %s", tx.Status)
	}
	if tx.Amount != 500000 || tx.Currency != "VND" {
		t.Fatalf("expected amount=500000 VND from gRPC, got %d %s", tx.Amount, tx.Currency)
	}
	if tx.PaymentCode == nil || !strings.HasPrefix(*tx.PaymentCode, "TD") {
		t.Fatalf("expected payment_code with TD prefix, got %v", tx.PaymentCode)
	}
	if tx.CheckoutURL == nil || !strings.Contains(*tx.CheckoutURL, "vietqr.app/img") {
		t.Fatalf("expected VietQR checkout URL, got %v", tx.CheckoutURL)
	}

	// Idempotent retry returns same transaction
	tx2, err := txSvc.CreatePaymentTransaction(ctx, userID, dto.CreatePaymentTransactionRequest{
		OrderID:        orderID,
		ProviderID:     provider.ID,
		IdempotencyKey: "pay-" + orderID.String(),
	})
	if err != nil || tx2.ID != tx.ID {
		t.Fatalf("expected idempotent transaction %s, got %+v, err=%v", tx.ID, tx2, err)
	}
}

func TestWebhookService_SePay_PoliciesAndConcurrency(t *testing.T) {
	ctx := context.Background()
	secret := "webhook-secret-123"
	cfg := &config.Config{
		SePay: config.SePayConfig{
			WebhookSecret: secret,
			BankCode:      "MB",
			AccountNumber: "0123456789",
			PayCodePrefix: "TD",
		},
	}

	setup := func(amount int64, status string, expiredAt *time.Time) (*mockPaymentRepo, WebhookService, string) {
		repo := &mockPaymentRepo{q: newMockQuerier()}
		prov, _ := repo.Queries().CreatePaymentProvider(ctx, db.CreatePaymentProviderParams{
			Code:     "SEPAY",
			Name:     "SePay",
			IsActive: true,
		})
		payCode := "TD12345678"
		_, _ = repo.Queries().CreatePaymentTransaction(ctx, db.CreatePaymentTransactionParams{
			OrderID:        uuid.New(),
			UserID:         uuid.New(),
			ProviderID:     prov.ID,
			Amount:         amount,
			Currency:       "VND",
			Status:         status,
			PaymentCode:    &payCode,
			ExpiredAt:      expiredAt,
			IdempotencyKey: uuid.NewString(),
		})
		reg := providers.NewDefaultRegistry(cfg)
		whSvc := NewWebhookService(repo, reg, nil)
		return repo, whSvc, payCode
	}

	sendWebhook := func(whSvc WebhookService, id int64, code string, transferAmount int64) (int, map[string]bool) {
		body := []byte(fmt.Sprintf(`{"id":%d,"transactionDate":"2026-12-02 15:00:00","accountNumber":"0123456789","code":"%s","transferType":"in","transferAmount":%d,"referenceCode":"FT001"}`,
			id, code, transferAmount))
		ts := fmt.Sprintf("%d", time.Now().Unix())
		h := http.Header{}
		h.Set("X-SePay-Timestamp", ts)
		h.Set("X-SePay-Signature", signSePay(secret, ts, body))
		statusCode, respBody, _ := whSvc.ProcessWebhook(ctx, "sepay", h, body)
		res, _ := respBody.(map[string]bool)
		return statusCode, res
	}

	t.Run("exact amount match succeeds and replay returns stored verdict", func(t *testing.T) {
		_, whSvc, code := setup(100000, dto.PaymentStatusExecuting, nil)

		sc1, body1 := sendWebhook(whSvc, 1001, code, 100000)
		if sc1 != http.StatusOK || !body1["success"] {
			t.Fatalf("expected 200 success=true, got %d %+v", sc1, body1)
		}

		// Replay same event ID -> must still return true
		sc2, body2 := sendWebhook(whSvc, 1001, code, 100000)
		if sc2 != http.StatusOK || !body2["success"] {
			t.Fatalf("expected replay 200 success=true, got %d %+v", sc2, body2)
		}
	})

	t.Run("wrong amount returns success=false and does not mark paid", func(t *testing.T) {
		repo, whSvc, code := setup(100000, dto.PaymentStatusExecuting, nil)

		sc, body := sendWebhook(whSvc, 1002, code, 90000)
		if sc != http.StatusOK || body["success"] {
			t.Fatalf("expected 200 success=false, got %d %+v", sc, body)
		}
		tx, _ := repo.Queries().GetPaymentTransactionByPaymentCode(ctx, code)
		if tx.Status != dto.PaymentStatusExecuting {
			t.Fatalf("expected status EXECUTING, got %s", tx.Status)
		}
	})

	t.Run("expired payment returns success=false and is not reopened", func(t *testing.T) {
		past := time.Now().Add(-5 * time.Minute)
		repo, whSvc, code := setup(100000, dto.PaymentStatusExecuting, &past)

		sc, body := sendWebhook(whSvc, 1003, code, 100000)
		if sc != http.StatusOK || body["success"] {
			t.Fatalf("expected 200 success=false for expired payment, got %d %+v", sc, body)
		}
		tx, _ := repo.Queries().GetPaymentTransactionByPaymentCode(ctx, code)
		if tx.Status == dto.PaymentStatusSuccess {
			t.Fatalf("expired payment must not become SUCCESS")
		}
	})

	t.Run("parallel different transactions for one order give exactly one success", func(t *testing.T) {
		_, whSvc, code := setup(100000, dto.PaymentStatusExecuting, nil)

		var wg sync.WaitGroup
		results := make(chan bool, 2)
		for _, evID := range []int64{2001, 2002} {
			wg.Add(1)
			go func(id int64) {
				defer wg.Done()
				_, body := sendWebhook(whSvc, id, code, 100000)
				results <- body["success"]
			}(evID)
		}
		wg.Wait()
		close(results)

		trueCount := 0
		for ok := range results {
			if ok {
				trueCount++
			}
		}
		if trueCount != 1 {
			t.Fatalf("expected exactly 1 success=true under parallel requests, got %d", trueCount)
		}
	})
}
