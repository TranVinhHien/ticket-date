package middlewares

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

func TestParseRateWindow(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Duration
		wantErr bool
	}{
		{name: "empty defaults to 1m", input: "", want: time.Minute},
		{name: "whitespace defaults to 1m", input: "  ", want: time.Minute},
		{name: "valid seconds", input: "30s", want: 30 * time.Second},
		{name: "valid minutes", input: "5m", want: 5 * time.Minute},
		{name: "invalid string", input: "abc", wantErr: true},
		{name: "zero duration", input: "0s", wantErr: true},
		{name: "negative duration", input: "-10s", wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRateWindow(tc.input)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got nil", tc.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestRateLimiterSlidingWindow(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	limiter := NewRateLimiter(3, time.Minute, nil)
	limiter.now = func() time.Time { return now }

	// 3 requests at t=0s should all be allowed
	for i := 0; i < 3; i++ {
		res := limiter.Allow("ip:1.2.3.4")
		if !res.Allowed {
			t.Fatalf("request %d should be allowed", i+1)
		}
		if res.Remaining != 2-i {
			t.Fatalf("request %d remaining = %d, want %d", i+1, res.Remaining, 2-i)
		}
	}

	// 4th request in same window must be rejected
	res := limiter.Allow("ip:1.2.3.4")
	if res.Allowed {
		t.Fatalf("4th request should be rejected")
	}
	if res.RetryAfter < 1 {
		t.Fatalf("expected RetryAfter >= 1, got %d", res.RetryAfter)
	}

	// Different client key still has full quota
	other := limiter.Allow("ip:5.6.7.8")
	if !other.Allowed || other.Remaining != 2 {
		t.Fatalf("other client should be allowed with remaining=2, got %+v", other)
	}

	// Move halfway into next window (t = 1m30s): prevCount=3 with weight=0.5 -> estimated=1.5
	now = now.Add(90 * time.Second)
	res = limiter.Allow("ip:1.2.3.4")
	if !res.Allowed {
		t.Fatalf("request at 50%% into next window should be allowed (estimated=1.5+1 <= 3)")
	}
	// Next request: estimated=1.5 + currCount(1) + 1 = 3.5 > 3 -> rejected
	res = limiter.Allow("ip:1.2.3.4")
	if res.Allowed {
		t.Fatalf("second request at 50%% into next window should be rejected")
	}

	// Move 2+ windows ahead: previous counts are completely expired
	now = now.Add(3 * time.Minute)
	res = limiter.Allow("ip:1.2.3.4")
	if !res.Allowed || res.Remaining != 2 {
		t.Fatalf("after idle windows, quota should reset, got %+v", res)
	}
}

func TestRateLimiterStaleCleanup(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	limiter := NewRateLimiter(5, time.Minute, nil)
	limiter.now = func() time.Time { return now }
	limiter.lastCleanup = now

	limiter.Allow("ip:stale")
	if len(limiter.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(limiter.entries))
	}

	// Advance past 2*window and trigger Allow from another key
	now = now.Add(3 * time.Minute)
	limiter.Allow("ip:fresh")

	if _, exists := limiter.entries["ip:stale"]; exists {
		t.Fatalf("expected stale entry to be cleaned up")
	}
	if _, exists := limiter.entries["ip:fresh"]; !exists {
		t.Fatalf("expected fresh entry to remain")
	}
}

func TestRateLimiterMiddlewareHeadersAnd429(t *testing.T) {
	gin.SetMode(gin.TestMode)
	logger := zerolog.Nop()
	limiter := NewRateLimiter(2, time.Minute, &logger)

	r := gin.New()
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User"); uid != "" {
			c.Set(constants.CtxKeyUserID, uid)
		}
		c.Next()
	})
	r.Use(limiter.Middleware())
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// First 2 requests succeed
	for i := 0; i < 2; i++ {
		req, _ := http.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		resp := httptest.NewRecorder()
		r.ServeHTTP(resp, req)

		if resp.Code != http.StatusOK {
			t.Fatalf("request %d expected 200, got %d", i+1, resp.Code)
		}
		if resp.Header().Get("X-RateLimit-Limit") != "2" {
			t.Fatalf("expected X-RateLimit-Limit=2, got %q", resp.Header().Get("X-RateLimit-Limit"))
		}
	}

	// 3rd request returns 429
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	resp := httptest.NewRecorder()
	r.ServeHTTP(resp, req)

	if resp.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 Too Many Requests, got %d", resp.Code)
	}
	if resp.Header().Get("Retry-After") == "" {
		t.Fatalf("expected Retry-After header on 429 response")
	}
	if resp.Header().Get("X-RateLimit-Remaining") != "0" {
		t.Fatalf("expected X-RateLimit-Remaining=0, got %q", resp.Header().Get("X-RateLimit-Remaining"))
	}

	var body map[string]interface{}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode 429 body: %v", err)
	}
	if body["code"] != "429" {
		t.Fatalf("expected code '429', got %v", body["code"])
	}

	// Authenticated user on same IP gets separate bucket
	reqUser, _ := http.NewRequest(http.MethodGet, "/test", nil)
	reqUser.RemoteAddr = "10.0.0.1:1234"
	reqUser.Header.Set("X-Test-User", "user-123")
	respUser := httptest.NewRecorder()
	r.ServeHTTP(respUser, reqUser)

	if respUser.Code != http.StatusOK {
		t.Fatalf("authenticated user should have independent bucket, got %d", respUser.Code)
	}
}
