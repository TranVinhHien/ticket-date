package providers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
)

func signSePayPayload(secret, ts string, rawBody []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(ts))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestSePayProvider_CreatePayment_VietQR(t *testing.T) {
	p := NewSePayProvider(config.SePayConfig{
		BankCode:       "MB",
		AccountNumber:  "0123456789",
		VietQRTemplate: "compact",
	})

	out, err := p.CreatePayment(context.Background(), CreatePaymentInput{
		OrderID:     "order-1",
		PaymentCode: "TD12345678",
		Amount:      150000,
		Currency:    "VND",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	u, err := url.Parse(out.CheckoutURL)
	if err != nil {
		t.Fatalf("invalid checkout URL: %v", err)
	}
	if u.Host != "vietqr.app" {
		t.Fatalf("expected vietqr.app host, got %s", u.Host)
	}
	q := u.Query()
	if q.Get("acc") != "0123456789" || q.Get("bank") != "MB" || q.Get("amount") != "150000" || q.Get("des") != "TD12345678" {
		t.Fatalf("unexpected QR query params: %v", q)
	}
}

func TestSePayProvider_ParseAndVerifyWebhook(t *testing.T) {
	fixedNow := time.Unix(1700000000, 0)
	body := []byte(`{"id":99123,"gateway":"MBBank","transactionDate":"2026-12-02 15:00:00","accountNumber":"0123456789","code":"TD12345678","content":"TD12345678","transferType":"in","transferAmount":150000,"referenceCode":"FT26001"}`)
	ts := fmt.Sprintf("%d", fixedNow.Unix())

	t.Run("empty secret fails closed", func(t *testing.T) {
		p := NewSePayProvider(config.SePayConfig{WebhookSecret: ""})
		p.nowFn = func() time.Time { return fixedNow }

		headers := http.Header{}
		headers.Set("X-SePay-Timestamp", ts)
		headers.Set("X-SePay-Signature", "sha256=deadbeef")

		_, err := p.ParseAndVerifyWebhook(headers, body)
		if !errors.Is(err, ErrWebhookUnauthorized) {
			t.Fatalf("expected ErrWebhookUnauthorized, got %v", err)
		}
	})

	t.Run("bad signature rejected", func(t *testing.T) {
		p := NewSePayProvider(config.SePayConfig{WebhookSecret: "top-secret"})
		p.nowFn = func() time.Time { return fixedNow }

		headers := http.Header{}
		headers.Set("X-SePay-Timestamp", ts)
		headers.Set("X-SePay-Signature", "sha256=0000000000000000000000000000000000000000000000000000000000000000")

		_, err := p.ParseAndVerifyWebhook(headers, body)
		if !errors.Is(err, ErrWebhookUnauthorized) {
			t.Fatalf("expected ErrWebhookUnauthorized, got %v", err)
		}
	})

	t.Run("expired timestamp rejected", func(t *testing.T) {
		p := NewSePayProvider(config.SePayConfig{WebhookSecret: "top-secret"})
		p.nowFn = func() time.Time { return fixedNow }

		oldTS := fmt.Sprintf("%d", fixedNow.Add(-10*time.Minute).Unix())
		headers := http.Header{}
		headers.Set("X-SePay-Timestamp", oldTS)
		headers.Set("X-SePay-Signature", signSePayPayload("top-secret", oldTS, body))

		_, err := p.ParseAndVerifyWebhook(headers, body)
		if !errors.Is(err, ErrWebhookUnauthorized) {
			t.Fatalf("expected ErrWebhookUnauthorized, got %v", err)
		}
	})

	t.Run("valid signature accepted and normalized", func(t *testing.T) {
		p := NewSePayProvider(config.SePayConfig{WebhookSecret: "top-secret"})
		p.nowFn = func() time.Time { return fixedNow }

		headers := http.Header{}
		headers.Set("X-SePay-Timestamp", ts)
		headers.Set("X-SePay-Signature", signSePayPayload("top-secret", ts, body))

		ev, err := p.ParseAndVerifyWebhook(headers, body)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.ProviderEventID != "99123" || ev.PaymentCode != "TD12345678" || ev.Amount != 150000 || !ev.IsInbound {
			t.Fatalf("unexpected normalized event: %+v", ev)
		}
		if ev.MaskedAccount != "****6789" {
			t.Fatalf("expected masked account ****6789, got %s", ev.MaskedAccount)
		}
	})
}
