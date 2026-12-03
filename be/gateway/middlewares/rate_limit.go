package middlewares

import (
	"fmt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

const DefaultRateWindow = time.Minute

type windowEntry struct {
	prevCount   int
	currCount   int
	windowStart time.Time
}

// RateLimitResult describes the outcome of a single rate limit check.
type RateLimitResult struct {
	Allowed    bool
	Limit      int
	Remaining  int
	ResetAt    time.Time
	RetryAfter int
}

// RateLimiter implements an in-memory sliding window counter rate limiter.
type RateLimiter struct {
	mu          sync.Mutex
	limit       int
	window      time.Duration
	entries     map[string]*windowEntry
	lastCleanup time.Time
	now         func() time.Time
	logger      *zerolog.Logger
}

// NewRateLimiter creates a RateLimiter allowing at most `limit` requests per `window`.
// If window <= 0, it defaults to DefaultRateWindow (1m).
func NewRateLimiter(limit int, window time.Duration, logger *zerolog.Logger) *RateLimiter {
	if window <= 0 {
		window = DefaultRateWindow
	}
	now := time.Now
	return &RateLimiter{
		limit:       limit,
		window:      window,
		entries:     make(map[string]*windowEntry),
		lastCleanup: now(),
		now:         now,
		logger:      logger,
	}
}

// ParseRateWindow parses a duration string (e.g. "1m", "30s", "1h").
// Empty strings default to DefaultRateWindow.
func ParseRateWindow(raw string) (time.Duration, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return DefaultRateWindow, nil
	}
	d, err := time.ParseDuration(trimmed)
	if err != nil {
		return 0, fmt.Errorf("invalid rate_window %q: %w", raw, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("rate_window must be positive, got %q", raw)
	}
	return d, nil
}

// Allow checks and records a request for the given client key.
func (l *RateLimiter) Allow(key string) RateLimitResult {
	now := l.now()
	currWindow := now.Truncate(l.window)
	resetAt := currWindow.Add(l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= l.window {
		l.cleanupLocked(currWindow)
		l.lastCleanup = now
	}

	entry, exists := l.entries[key]
	if !exists {
		entry = &windowEntry{windowStart: currWindow}
		l.entries[key] = entry
	} else if currWindow.After(entry.windowStart) {
		elapsedWindows := currWindow.Sub(entry.windowStart) / l.window
		if elapsedWindows == 1 {
			entry.prevCount = entry.currCount
		} else {
			entry.prevCount = 0
		}
		entry.currCount = 0
		entry.windowStart = currWindow
	}

	elapsed := now.Sub(currWindow)
	weight := float64(l.window-elapsed) / float64(l.window)
	if weight < 0 {
		weight = 0
	} else if weight > 1 {
		weight = 1
	}

	estimated := float64(entry.prevCount)*weight + float64(entry.currCount)
	if estimated+1 > float64(l.limit) {
		retryAfter := int(math.Ceil(resetAt.Sub(now).Seconds()))
		if retryAfter < 1 {
			retryAfter = 1
		}
		return RateLimitResult{
			Allowed:    false,
			Limit:      l.limit,
			Remaining:  0,
			ResetAt:    resetAt,
			RetryAfter: retryAfter,
		}
	}

	entry.currCount++
	remaining := l.limit - int(math.Ceil(estimated+1))
	if remaining < 0 {
		remaining = 0
	}

	return RateLimitResult{
		Allowed:   true,
		Limit:     l.limit,
		Remaining: remaining,
		ResetAt:   resetAt,
	}
}

func (l *RateLimiter) cleanupLocked(currWindow time.Time) {
	staleCutoff := 2 * l.window
	for k, entry := range l.entries {
		if currWindow.Sub(entry.windowStart) >= staleCutoff {
			delete(l.entries, k)
		}
	}
}

// Middleware returns a Gin middleware that enforces this RateLimiter per user (if authenticated) or client IP.
func (l *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := clientRateKey(c)
		res := l.Allow(key)

		c.Header("X-RateLimit-Limit", strconv.Itoa(res.Limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(res.Remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(res.ResetAt.Unix(), 10))

		if !res.Allowed {
			c.Header("Retry-After", strconv.Itoa(res.RetryAfter))
			if l.logger != nil {
				l.logger.Warn().
					Str("client_key", key).
					Str("method", c.Request.Method).
					Str("path", c.Request.URL.Path).
					Int("limit", res.Limit).
					Dur("window", l.window).
					Msg("[Gateway] Rate limit exceeded")
			}
			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":    "429",
				"message": "Too Many Requests: rate limit exceeded, please try again later",
				"meta":    nil,
				"data":    nil,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

func clientRateKey(c *gin.Context) string {
	if userID := c.GetString(constants.CtxKeyUserID); userID != "" {
		return "user:" + userID
	}
	return "ip:" + c.ClientIP()
}
