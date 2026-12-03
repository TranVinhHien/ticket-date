package middlewares

import (
	commonmw "github.com/TranVinhHien/ticket-date/be/common/middleware"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// Logger returns a Gin middleware that records structured HTTP access logs using the shared standard schema.
func Logger(logger *zerolog.Logger) gin.HandlerFunc {
	return commonmw.Logger(logger)
}
