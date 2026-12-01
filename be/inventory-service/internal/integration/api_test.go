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

func TestInventoryService_EndToEndLifecycle(t *testing.T) {
	adminID := uuid.New().String()

	// 1. Health check
	if w := request(t, http.MethodGet, "/health", nil, nil); w.Code != http.StatusOK {
		t.Fatalf("expected /health 200, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Get seeded stock by path param
	w := request(t, http.MethodGet, fmt.Sprintf("/api/v1/inventories/stock/%s", seededTicketTypeID), nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get seeded stock failed: %d %s", w.Code, w.Body.String())
	}
	var seededRes struct {
		Data struct {
			TicketTypeID      string `json:"ticket_type_id"`
			TotalQuantity     int32  `json:"total_quantity"`
			HeldQuantity      int32  `json:"held_quantity"`
			SoldQuantity      int32  `json:"sold_quantity"`
			AvailableQuantity int32  `json:"available_quantity"`
			HasStock          bool   `json:"has_stock"`
		} `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &seededRes); err != nil {
		t.Fatalf("unmarshal seeded stock: %v", err)
	}
	if seededRes.Data.AvailableQuantity != 85 || !seededRes.Data.HasStock {
		t.Fatalf("expected seeded available=85 has_stock=true, got %+v", seededRes.Data)
	}

	// 3. Create Inventory Batch
	ticketTypeID := uuid.New()
	w = request(t, http.MethodPost, "/api/v1/inventories", map[string]any{
		"note": "Initial batch",
		"items": []map[string]any{
			{
				"ticket_type_id": ticketTypeID.String(),
				"total_quantity": 50,
			},
		},
	}, &adminID)
	if w.Code != http.StatusCreated {
		t.Fatalf("create inventory batch failed: %d %s", w.Code, w.Body.String())
	}

	// 4. Duplicate create should return 409 Conflict
	w = request(t, http.MethodPost, "/api/v1/inventories", map[string]any{
		"items": []map[string]any{
			{
				"ticket_type_id": ticketTypeID.String(),
				"total_quantity": 50,
			},
		},
	}, &adminID)
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate inventory, got %d %s", w.Code, w.Body.String())
	}

	// 5. Get Stock via query param
	w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/inventories/stock?ticket_type_id=%s", ticketTypeID), nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get stock by query failed: %d %s", w.Code, w.Body.String())
	}

	// 6. Update Inventory Stock Batch
	w = request(t, http.MethodPut, "/api/v1/inventories/stock", map[string]any{
		"note": "Restock",
		"items": []map[string]any{
			{
				"ticket_type_id": ticketTypeID.String(),
				"total_quantity": 120,
			},
		},
	}, &adminID)
	if w.Code != http.StatusOK {
		t.Fatalf("update stock failed: %d %s", w.Code, w.Body.String())
	}

	// 7. Verify updated stock
	w = request(t, http.MethodGet, fmt.Sprintf("/api/v1/inventories/stock/%s", ticketTypeID), nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("get updated stock failed: %d %s", w.Code, w.Body.String())
	}
	var updatedRes struct {
		Data struct {
			AvailableQuantity int32 `json:"available_quantity"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &updatedRes)
	if updatedRes.Data.AvailableQuantity != 120 {
		t.Fatalf("expected updated available=120, got %d", updatedRes.Data.AvailableQuantity)
	}
}
