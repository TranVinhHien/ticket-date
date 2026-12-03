package middleware

import (
	"regexp"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var validRequestIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{8,64}$`)

// IsValidRequestID validates that an incoming request/correlation ID is safe and well-formed.
func IsValidRequestID(id string) bool {
	return validRequestIDPattern.MatchString(id)
}

// RequestID ensures every incoming request has a valid Request ID and Correlation ID.
// If the caller or Gateway provides a valid X-Request-ID, it reuses it; otherwise, it generates a new UUIDv4.
// It also sets X-Request-ID and X-Correlation-ID headers in the request and response.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader(constants.HeaderRequestID)
		if !IsValidRequestID(reqID) {
			reqID = uuid.New().String()
		}

		corrID := c.GetHeader(constants.HeaderCorrelationID)
		if !IsValidRequestID(corrID) {
			corrID = reqID
		}

		c.Set(constants.HeaderRequestID, reqID)
		c.Set(constants.HeaderCorrelationID, corrID)
		c.Request.Header.Set(constants.HeaderRequestID, reqID)
		c.Request.Header.Set(constants.HeaderCorrelationID, corrID)
		c.Writer.Header().Set(constants.HeaderRequestID, reqID)
		c.Writer.Header().Set(constants.HeaderCorrelationID, corrID)
		c.Next()
	}
}

// GetRequestID retrieves the Request ID from Gin context.
func GetRequestID(c *gin.Context) string {
	if val, exists := c.Get(constants.HeaderRequestID); exists {
		if id, ok := val.(string); ok {
			return id
		}
	}
	return c.GetHeader(constants.HeaderRequestID)
}
