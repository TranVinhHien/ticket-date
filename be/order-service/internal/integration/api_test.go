//go:build integration

package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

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

func TestOrderService_EndToEndLifecycle(t *testing.T) {
	// 1. Health check
	if w := request(t, http.MethodGet, "/health", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("expected /health 200, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Get seeded order by ID
	seededUser := seededOrderUserID.String()
	w := request(t, http.MethodGet, fmt.Sprintf("/api/v1/orders/%s", seededOrderID), nil, &seededUser)
	if w.Code != http.StatusOK {
		t.Fatalf("get seeded order failed: %d %s", w.Code, w.Body.String())
	}

	// 3. List seeded user's orders
	w = request(t, http.MethodGet, "/api/v1/orders?page=1&limit=10", nil, &seededUser)
	if w.Code != http.StatusOK {
		t.Fatalf("list seeded orders failed: %d %s", w.Code, w.Body.String())
	}

	// 4. Unauthorized create order should return 401
	w = request(t, http.MethodPost, "/api/v1/orders", map[string]any{
		"currency": "VND",
		"items": []map[string]any{
			{
				"ticket_type_id": seededTicketTypeID.String(),
				"quantity":       1,
			},
		},
	}, nil)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing user id, got %d %s", w.Code, w.Body.String())
	}

	// 5. Create Order with Idempotency Key
	buyerID := uuid.New().String()
	idemKey := fmt.Sprintf("order-idem-%s", uuid.New().String())
	payload := map[string]any{
		"idempotency_key": idemKey,
		"currency":        "VND",
		"items": []map[string]any{
			{
				"ticket_type_id": seededTicketTypeID.String(),
				"quantity":       2,
			},
		},
	}
	w = request(t, http.MethodPost, "/api/v1/orders", payload, &buyerID)
	if w.Code != http.StatusCreated {
		t.Fatalf("create order failed: %d %s", w.Code, w.Body.String())
	}
	var createRes struct {
		Data struct {
			ID          string `json:"id"`
			OrderCode   string `json:"order_code"`
			TotalAmount int64  `json:"total_amount"`
			Status      string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &createRes); err != nil {
		t.Fatalf("unmarshal create order: %v", err)
	}
	if createRes.Data.ID == "" || createRes.Data.TotalAmount != 1000000 {
		t.Fatalf("unexpected created order: %+v", createRes.Data)
	}

	// 6. Idempotent replay returns same order ID
	w = request(t, http.MethodPost, "/api/v1/orders", payload, &buyerID)
	if w.Code != http.StatusCreated {
		t.Fatalf("idempotent replay failed: %d %s", w.Code, w.Body.String())
	}
	var replayRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &replayRes)
	if replayRes.Data.ID != createRes.Data.ID {
		t.Fatalf("expected replayed order ID %s, got %s", createRes.Data.ID, replayRes.Data.ID)
	}

	// 7. Get newly created order by ID
	w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/orders/%s", createRes.Data.ID), nil, &buyerID)
	if w.Code != http.StatusOK {
		t.Fatalf("get created order failed: %d %s", w.Code, w.Body.String())
	}
}
