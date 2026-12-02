package providers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
)

const (
	sepayProviderCode       = "sepay"
	sepayMaxWebhookSkew     = 5 * time.Minute
	sepayDefaultQRBaseURL   = "https://vietqr.app/img"
	sepayDefaultAPIBaseURL  = "https://userapi-sandbox.sepay.vn/v2"
	sepayDefaultQRTemplate  = "compact"
	sepayWebhookTimeLayout  = "2006-01-02 15:04:05"
)

var vietnamLoc = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		return time.FixedZone("ICT", 7*3600)
	}
	return loc
}()

// SePayProvider implements PaymentProvider for SePay Webhooks + VietQR + API v2 reconciliation.
type SePayProvider struct {
	cfg        config.SePayConfig
	httpClient *http.Client
	nowFn      func() time.Time
}

// NewSePayProvider creates a new SePay adapter instance.
func NewSePayProvider(cfg config.SePayConfig) *SePayProvider {
	if strings.TrimSpace(cfg.APIBaseURL) == "" {
		if strings.EqualFold(strings.TrimSpace(cfg.Env), "production") {
			cfg.APIBaseURL = "https://userapi.sepay.vn/v2"
		} else {
			cfg.APIBaseURL = sepayDefaultAPIBaseURL
		}
	}
	if strings.TrimSpace(cfg.VietQRTemplate) == "" {
		cfg.VietQRTemplate = sepayDefaultQRTemplate
	}
	if strings.TrimSpace(cfg.VietQRBaseURL) == "" {
		cfg.VietQRBaseURL = sepayDefaultQRBaseURL
	}
	if cfg.WebhookMaxSkew <= 0 {
		cfg.WebhookMaxSkew = sepayMaxWebhookSkew
	}
	return &SePayProvider{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		nowFn: time.Now,
	}
}

func (p *SePayProvider) Code() string {
	return sepayProviderCode
}

// CreatePayment builds a dynamic VietQR image URL containing the exact amount and payment code.
func (p *SePayProvider) CreatePayment(_ context.Context, input CreatePaymentInput) (*CreatePaymentOutput, error) {
	if strings.TrimSpace(p.cfg.AccountNumber) == "" || strings.TrimSpace(p.cfg.BankCode) == "" {
		return nil, fmt.Errorf("sepay bank_code and account_number must be configured")
	}

	memo := input.PaymentCode
	if prefix := strings.TrimSpace(p.cfg.BankMemoPrefix); prefix != "" {
		memo = prefix + " " + input.PaymentCode
	}

	q := url.Values{}
	q.Set("acc", strings.TrimSpace(p.cfg.AccountNumber))
	q.Set("bank", strings.TrimSpace(p.cfg.BankCode))
	q.Set("amount", strconv.FormatInt(input.Amount, 10))
	q.Set("des", memo)
	q.Set("template", p.cfg.VietQRTemplate)

	qrURL := fmt.Sprintf("%s?%s", strings.TrimRight(p.cfg.VietQRBaseURL, "/"), q.Encode())

	return &CreatePaymentOutput{
		CheckoutURL: qrURL,
		Metadata: map[string]string{
			"payment_code":   input.PaymentCode,
			"bank_code":      p.cfg.BankCode,
			"account_last4":  maskLast4(p.cfg.AccountNumber),
			"transfer_memo":  memo,
			"qr_template":    p.cfg.VietQRTemplate,
		},
	}, nil
}

type sepayWebhookPayload struct {
	ID              int64  `json:"id"`
	Gateway         string `json:"gateway"`
	TransactionDate string `json:"transactionDate"`
	AccountNumber   string `json:"accountNumber"`
	Code            string `json:"code"`
	Content         string `json:"content"`
	TransferType    string `json:"transferType"`
	TransferAmount  int64  `json:"transferAmount"`
	Accumulated     int64  `json:"accumulated"`
	SubAccount      string `json:"subAccount"`
	ReferenceCode   string `json:"referenceCode"`
	Description     string `json:"description"`
}

// ParseAndVerifyWebhook validates X-SePay-Timestamp + X-SePay-Signature (HMAC-SHA256 on raw body)
// and normalizes the SePay payload. Fails closed if WebhookSecret is empty.
func (p *SePayProvider) ParseAndVerifyWebhook(headers http.Header, rawBody []byte) (*WebhookEvent, error) {
	secret := strings.TrimSpace(p.cfg.WebhookSecret)
	if secret == "" {
		return nil, fmt.Errorf("%w: webhook secret is not configured", ErrWebhookUnauthorized)
	}

	tsHeader := strings.TrimSpace(headers.Get("X-SePay-Timestamp"))
	sigHeader := strings.TrimSpace(headers.Get("X-SePay-Signature"))
	if tsHeader == "" || sigHeader == "" {
		return nil, fmt.Errorf("%w: missing signature headers", ErrWebhookUnauthorized)
	}

	tsSec, err := strconv.ParseInt(tsHeader, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid timestamp header", ErrWebhookUnauthorized)
	}
	now := p.nowFn()
	diff := now.Sub(time.Unix(tsSec, 0))
	if diff < 0 {
		diff = -diff
	}
	if diff > p.cfg.WebhookMaxSkew {
		return nil, fmt.Errorf("%w: timestamp outside allowed %s window", ErrWebhookUnauthorized, p.cfg.WebhookMaxSkew)
	}

	const sigPrefix = "sha256="
	if !strings.HasPrefix(sigHeader, sigPrefix) {
		return nil, fmt.Errorf("%w: invalid signature format", ErrWebhookUnauthorized)
	}
	providedSig, err := hex.DecodeString(strings.TrimPrefix(sigHeader, sigPrefix))
	if err != nil {
		return nil, fmt.Errorf("%w: malformed signature hex", ErrWebhookUnauthorized)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(tsHeader))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	expectedSig := mac.Sum(nil)

	if !hmac.Equal(providedSig, expectedSig) {
		return nil, fmt.Errorf("%w: signature mismatch", ErrWebhookUnauthorized)
	}

	var payload sepayWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrWebhookInvalidPayload, err)
	}
	if payload.ID <= 0 {
		return nil, fmt.Errorf("%w: missing transaction id", ErrWebhookInvalidPayload)
	}

	occurredAt := parseVietnamDateTime(payload.TransactionDate, now)
	eventID := strconv.FormatInt(payload.ID, 10)

	return &WebhookEvent{
		ProviderEventID:       eventID,
		EventType:             "transaction." + strings.ToLower(strings.TrimSpace(payload.TransferType)),
		IsInbound:             strings.EqualFold(strings.TrimSpace(payload.TransferType), "in"),
		PaymentCode:           strings.TrimSpace(payload.Code),
		SubAccount:            strings.TrimSpace(payload.SubAccount),
		MaskedAccount:         maskLast4(payload.AccountNumber),
		Amount:                payload.TransferAmount,
		ReferenceCode:         strings.TrimSpace(payload.ReferenceCode),
		ProviderTransactionID: eventID,
		OccurredAt:            occurredAt,
		RawPayload:            rawBody,
	}, nil
}

// BuildWebhookResponse returns HTTP 200 {"success": true/false} as required by SePay payment verification.
func (p *SePayProvider) BuildWebhookResponse(accepted bool, _ string) (int, any) {
	return http.StatusOK, map[string]bool{"success": accepted}
}

type sepayAPITransactionsResponse struct {
	Data []struct {
		ID              string `json:"id"`
		TransactionDate string `json:"transaction_date"`
		AccountNumber   string `json:"account_number"`
		SubAccount      string `json:"sub_account"`
		Code            string `json:"code"`
		TransferType    string `json:"transfer_type"`
		TransferAmount  int64  `json:"transfer_amount"`
		ReferenceNumber string `json:"reference_number"`
	} `json:"data"`
}

// Reconcile pulls transactions from SePay API v2 (/v2/transactions) starting from sinceID.
func (p *SePayProvider) Reconcile(ctx context.Context, sinceID string, from *time.Time) ([]ReconcileTransaction, string, error) {
	apiKey := strings.TrimSpace(p.cfg.APIKey)
	if apiKey == "" {
		return nil, sinceID, nil
	}

	baseURL := strings.TrimRight(p.cfg.APIBaseURL, "/")
	var all []ReconcileTransaction
	cursor := strings.TrimSpace(sinceID)

	for {
		u, err := url.Parse(baseURL + "/transactions")
		if err != nil {
			return nil, cursor, err
		}
		q := u.Query()
		q.Set("per_page", "100")
		if cursor != "" {
			q.Set("since_id", cursor)
		} else if from != nil {
			q.Set("transaction_date_from", from.In(vietnamLoc).Format(sepayWebhookTimeLayout))
		}
		u.RawQuery = q.Encode()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
		if err != nil {
			return nil, cursor, err
		}
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("Accept", "application/json")

		resp, err := p.httpClient.Do(req)
		if err != nil {
			return nil, cursor, err
		}
		body, readErr := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if readErr != nil {
			return nil, cursor, readErr
		}
		if resp.StatusCode == http.StatusTooManyRequests {
			return all, cursor, fmt.Errorf("sepay API rate limited (429)")
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return all, cursor, fmt.Errorf("sepay API returned status %d", resp.StatusCode)
		}

		var parsed sepayAPITransactionsResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return all, cursor, err
		}
		if len(parsed.Data) == 0 {
			break
		}

		for _, item := range parsed.Data {
			all = append(all, ReconcileTransaction{
				APITransactionID: item.ID,
				IsInbound:        strings.EqualFold(strings.TrimSpace(item.TransferType), "in"),
				PaymentCode:      strings.TrimSpace(item.Code),
				SubAccount:       strings.TrimSpace(item.SubAccount),
				MaskedAccount:    maskLast4(item.AccountNumber),
				Amount:           item.TransferAmount,
				ReferenceNumber:  strings.TrimSpace(item.ReferenceNumber),
				OccurredAt:       parseVietnamDateTime(item.TransactionDate, p.nowFn()),
			})
			cursor = item.ID
		}

		if len(parsed.Data) < 100 {
			break
		}
		// Polite pause between pages to respect rate limits
		select {
		case <-ctx.Done():
			return all, cursor, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}

	return all, cursor, nil
}

func parseVietnamDateTime(raw string, fallback time.Time) time.Time {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	t, err := time.ParseInLocation(sepayWebhookTimeLayout, trimmed, vietnamLoc)
	if err != nil {
		return fallback
	}
	return t.UTC()
}

func maskLast4(acc string) string {
	trimmed := strings.TrimSpace(acc)
	if len(trimmed) <= 4 {
		return trimmed
	}
	return "****" + trimmed[len(trimmed)-4:]
}
