package logger

import (
	"context"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
)

// WithRequestID returns a child context carrying the given request_id.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if requestID == "" {
		return ctx
	}
	return context.WithValue(ctx, constants.HeaderRequestID, requestID)
}

// WithCorrelationID returns a child context carrying the given correlation_id.
func WithCorrelationID(ctx context.Context, correlationID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if correlationID == "" {
		return ctx
	}
	return context.WithValue(ctx, constants.HeaderCorrelationID, correlationID)
}

// WithUserID returns a child context carrying the given user_id.
func WithUserID(ctx context.Context, userID string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if userID == "" {
		return ctx
	}
	return context.WithValue(ctx, constants.HeaderUserID, userID)
}

// GetRequestID extracts request_id from context (works with both standard context.Context and *gin.Context).
func GetRequestID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(constants.HeaderRequestID).(string); ok {
		return v
	}
	return ""
}

// GetCorrelationID extracts correlation_id from context, falling back to request_id if unset.
func GetCorrelationID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(constants.HeaderCorrelationID).(string); ok && v != "" {
		return v
	}
	return GetRequestID(ctx)
}

// GetUserID extracts user_id from context.
func GetUserID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(constants.HeaderUserID).(string); ok {
		return v
	}
	return ""
}
