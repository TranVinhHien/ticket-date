package middlewares

import (
	commonmw "github.com/TranVinhHien/ticket-date/be/common/middleware"
	"github.com/gin-gonic/gin"
)

// RequestID validates or generates a unique request ID and correlation ID across incoming and proxied requests.
func RequestID() gin.HandlerFunc {
	return commonmw.RequestID()
}
