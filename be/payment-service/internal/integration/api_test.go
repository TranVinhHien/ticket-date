//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
)

func request(t *testing.T, method, path string, body any, userID *string) *httptest.ResponseRecorder {
	t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if userID != nil {
		req.Header.Set("X-User-ID", *userID)
	}
	w := httptest.NewRecorder()
	testRouter.ServeHTTP(w, req)
	return w
}

func TestPaymentService_EndToEndLifecycle(t *testing.T) {
	// 1. Health check
	if w := request(t, http.MethodGet, "/health", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("expected /health 200, got %d: %s", w.Code, w.Body.String())
	}

	// 2. List active providers (should include seeded active provider)
	if w := request(t, http.MethodGet, "/api/v1/payment-providers/active", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("list active providers failed: %d %s", w.Code, w.Body.String())
	}

	// 3. Create, Get, Update, Delete a payment provider
	code := fmt.Sprintf("STRIPE_%d", time.Now().UnixNano())
	w := request(t, http.MethodPost, "/api/v1/payment-providers", map[string]any{
		"code":      code,
		"name":      "Stripe Test",
		"is_active": true,
	}, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("create provider failed: %d %s", w.Code, w.Body.String())
	}
	var providerRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &providerRes)
	providerID := providerRes.Data.ID

	if w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/payment-providers/%s", providerID), nil, nil); w.Code != http.StatusOK {
		t.Fatalf("get provider by ID failed: %d %s", w.Code, w.Body.String())
	}

	w = request(t, http.MethodPut, fmt.Sprintf("/api/v1/payment-providers/%s", providerID), map[string]any{
		"code":      code,
		"name":      "Stripe Test Updated",
		"is_active": false,
	}, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("update provider failed: %d %s", w.Code, w.Body.String())
	}

	if w = request(t, http.MethodDelete, fmt.Sprintf("/api/v1/payment-providers/%s", providerID), nil, nil); w.Code != http.StatusOK {
		t.Fatalf("delete provider failed: %d %s", w.Code, w.Body.String())
	}

	// 4. Query seeded transaction
	seededUser := seededPaymentUserID.String()
	if w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/payments/%s", seededTransactionID), nil, &seededUser); w.Code != http.StatusOK {
		t.Fatalf("get seeded payment by ID failed: %d %s", w.Code, w.Body.String())
	}
	if w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/payments/order/%s", seededPaymentOrderID), nil, &seededUser); w.Code != http.StatusOK {
		t.Fatalf("get seeded payment by order ID failed: %d %s", w.Code, w.Body.String())
	}
	if w = request(t, http.MethodGet, "/api/v1/payments?page=1&limit=10", nil, &seededUser); w.Code != http.StatusOK {
		t.Fatalf("list seeded user payments failed: %d %s", w.Code, w.Body.String())
	}

	// 5. Create new payment transaction using seeded active provider
	buyerID := uuid.New().String()
	orderID := uuid.New().String()
	idemKey := fmt.Sprintf("pay-idem-%s", uuid.New().String())
	txPayload := map[string]any{
		"order_id":        orderID,
		"provider_id":     seededProviderID.String(),
		"amount":          750000,
		"currency":        "VND",
		"idempotency_key": idemKey,
	}
	w = request(t, http.MethodPost, "/api/v1/payments", txPayload, &buyerID)
	if w.Code != http.StatusCreated {
		t.Fatalf("create payment transaction failed: %d %s", w.Code, w.Body.String())
	}

	// 6. Duplicate order payment with different idempotency key should return 409 Conflict
	txPayload["idempotency_key"] = fmt.Sprintf("pay-idem-%s", uuid.New().String())
	w = request(t, http.MethodPost, "/api/v1/payments", txPayload, &buyerID)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate order payment, got %d %s", w.Code, w.Body.String())
	}
}
