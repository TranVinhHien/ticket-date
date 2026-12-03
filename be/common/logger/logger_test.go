package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestLoggerJSONSchemaAndContextInjection(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(Config{
		Service:     "order-service",
		Environment: "production",
		Version:     "1.2.3",
		Level:       "DEBUG",
	}, &buf)

	ctx := WithRequestID(context.Background(), "req-12345678")
	ctx = WithCorrelationID(ctx, "corr-87654321")
	ctx = WithUserID(ctx, "user-123")

	log.Error(ctx, "DATABASE_ERROR", errors.New("connection timeout"), "Failed to create order", Fields{
		"order_id": "ord-456",
		"password": "my-secret-password",
	})

	var out map[string]any
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("failed to parse JSON log: %v\nraw: %s", err, buf.String())
	}

	if out["level"] != "ERROR" {
		t.Fatalf("expected level=ERROR, got %v", out["level"])
	}
	if out["log_type"] != string(LogTypeError) {
		t.Fatalf("expected log_type=ERROR, got %v", out["log_type"])
	}
	if out["service"] != "order-service" || out["environment"] != "production" || out["version"] != "1.2.3" {
		t.Fatalf("unexpected service metadata: %+v", out)
	}
	if out["request_id"] != "req-12345678" || out["correlation_id"] != "corr-87654321" || out["user_id"] != "user-123" {
		t.Fatalf("unexpected tracing/user fields: %+v", out)
	}

	tsStr, _ := out["timestamp"].(string)
	if !strings.HasSuffix(tsStr, "Z") {
		t.Fatalf("expected UTC timestamp ending with Z, got %q", tsStr)
	}
	if _, err := time.Parse(time.RFC3339Nano, tsStr); err != nil {
		t.Fatalf("invalid RFC3339Nano timestamp %q: %v", tsStr, err)
	}

	errObj, ok := out["error"].(map[string]any)
	if !ok || errObj["code"] != "DATABASE_ERROR" || errObj["message"] != "connection timeout" {
		t.Fatalf("unexpected error object: %+v", out["error"])
	}

	meta, ok := out["metadata"].(map[string]any)
	if !ok || meta["order_id"] != "ord-456" || meta["password"] != RedactedValue {
		t.Fatalf("expected password redacted in metadata, got %+v", out["metadata"])
	}
}

func TestLoggerLogTypes(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter(Config{
		Service: "payment-service",
		Level:   "INFO",
	}, &buf)
	ctx := WithRequestID(context.Background(), "req-abcdefgh")

	log.Access(ctx, AccessLogParams{
		Protocol:   "http",
		Method:     "POST",
		Path:       "/api/v1/payments",
		StatusCode: 201,
		DurationMS: 42,
		ClientIP:   "10.0.0.1",
	})
	log.Audit(ctx, AuditLogParams{
		ActorID:    "user-1",
		Action:     "CANCEL_ORDER",
		Resource:   "order",
		ResourceID: "ord-99",
		Outcome:    "SUCCESS",
		Message:    "User cancelled order",
	})
	log.BusinessEvent(ctx, "PAYMENT_SUCCEEDED", "Payment confirmed", Fields{"amount": 50000})
	log.Security(ctx, "FAILED_LOGIN", "Invalid credentials", Fields{"email": MaskEmail("alice@example.com")})

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 log lines, got %d", len(lines))
	}

	expectedTypes := []string{"ACCESS", "AUDIT", "BUSINESS_EVENT", "SECURITY"}
	for i, line := range lines {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("line %d invalid JSON: %v", i, err)
		}
		if entry["log_type"] != expectedTypes[i] {
			t.Fatalf("line %d log_type = %v, want %s", i, entry["log_type"], expectedTypes[i])
		}
	}
}

func TestMaskingHelpers(t *testing.T) {
	if got := MaskEmail("alice@example.com"); got != "a***@example.com" {
		t.Fatalf("MaskEmail = %q", got)
	}
	if got := MaskLast4("4111111111111234"); got != "****1234" {
		t.Fatalf("MaskLast4 = %q", got)
	}
	sanitized := SanitizeMap(map[string]any{
		"access_token": "jwt-123",
		"nested": map[string]any{
			"otp":  "999999",
			"note": strings.Repeat("a", 50),
		},
	}, 20)
	if sanitized["access_token"] != RedactedValue {
		t.Fatalf("expected access_token redacted, got %v", sanitized["access_token"])
	}
	nested := sanitized["nested"].(map[string]any)
	if nested["otp"] != RedactedValue {
		t.Fatalf("expected nested otp redacted, got %v", nested["otp"])
	}
	if len(nested["note"].(string)) != 20 {
		t.Fatalf("expected truncated note len=20, got %d", len(nested["note"].(string)))
	}
}
