package logger

import (
	"fmt"
	"strings"
)

const (
	// RedactedValue replaces sensitive fields in log output.
	RedactedValue = "***REDACTED***"

	// DefaultMaxFieldLength caps individual string values in metadata to keep logs bounded.
	DefaultMaxFieldLength = 2048

	maxSanitizeDepth = 5
)

var defaultSensitiveKeys = []string{
	"password",
	"passwd",
	"pwd",
	"secret",
	"api_secret",
	"api_key",
	"apikey",
	"token",
	"access_token",
	"refresh_token",
	"id_token",
	"authorization",
	"cookie",
	"set-cookie",
	"otp",
	"pin",
	"cvv",
	"cvc",
	"card_number",
	"pan",
	"credit_card",
	"private_key",
	"client_secret",
}

// IsSensitiveKey returns true if the field key matches a known sensitive pattern.
func IsSensitiveKey(key string) bool {
	lower := strings.ToLower(strings.TrimSpace(key))
	if lower == "" {
		return false
	}
	for _, pattern := range defaultSensitiveKeys {
		if strings.Contains(lower, pattern) {
			return true
		}
	}
	return false
}

// SanitizeMap returns a copy of m with sensitive keys masked and long strings truncated.
func SanitizeMap(m map[string]any, maxFieldLen int) map[string]any {
	if len(m) == 0 {
		return nil
	}
	if maxFieldLen <= 0 {
		maxFieldLen = DefaultMaxFieldLength
	}
	return sanitizeMapDepth(m, maxFieldLen, 0)
}

func sanitizeMapDepth(m map[string]any, maxFieldLen int, depth int) map[string]any {
	if depth >= maxSanitizeDepth {
		return map[string]any{"_truncated": "max depth reached"}
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		if IsSensitiveKey(k) {
			out[k] = RedactedValue
			continue
		}
		out[k] = sanitizeValue(v, maxFieldLen, depth+1)
	}
	return out
}

func sanitizeValue(v any, maxFieldLen int, depth int) any {
	if v == nil {
		return nil
	}
	switch val := v.(type) {
	case string:
		return TruncateString(val, maxFieldLen)
	case map[string]any:
		return sanitizeMapDepth(val, maxFieldLen, depth)
	case []any:
		if depth >= maxSanitizeDepth {
			return []any{"_truncated"}
		}
		out := make([]any, len(val))
		for i, item := range val {
			out[i] = sanitizeValue(item, maxFieldLen, depth+1)
		}
		return out
	case []string:
		out := make([]string, len(val))
		for i, item := range val {
			out[i] = TruncateString(item, maxFieldLen)
		}
		return out
	case fmt.Stringer:
		return TruncateString(val.String(), maxFieldLen)
	default:
		return val
	}
}

// TruncateString caps s at maxLen bytes (appending "..." when truncated).
func TruncateString(s string, maxLen int) string {
	if maxLen <= 0 {
		maxLen = DefaultMaxFieldLength
	}
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}

// MaskEmail partially masks an email address (e.g. "j***@example.com").
func MaskEmail(email string) string {
	parts := strings.SplitN(strings.TrimSpace(email), "@", 2)
	if len(parts) != 2 || parts[0] == "" {
		return RedactedValue
	}
	local := parts[0]
	if len(local) == 1 {
		return "*@" + parts[1]
	}
	return local[:1] + "***@" + parts[1]
}

// MaskLast4 keeps only the last 4 characters of an identifier/card number.
func MaskLast4(val string) string {
	trimmed := strings.TrimSpace(val)
	if len(trimmed) <= 4 {
		return "****"
	}
	return "****" + trimmed[len(trimmed)-4:]
}
