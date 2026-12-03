package middleware

import (
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/constants"
	"github.com/TranVinhHien/ticket-date/be/common/logger"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// AccessLogger returns a Gin middleware that emits standardized ACCESS logs via common/logger.
func AccessLogger(log *logger.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		if log == nil {
			return
		}

		log.Access(c, logger.AccessLogParams{
			Protocol:   logger.ProtocolHTTP,
			Method:     c.Request.Method,
			Path:       path,
			StatusCode: c.Writer.Status(),
			DurationMS: time.Since(start).Milliseconds(),
			ClientIP:   c.ClientIP(),
		})
	}
}

// Logger returns a Gin middleware that logs HTTP requests using zerolog.
// Deprecated: Prefer AccessLogger with *logger.Logger for full standardized schema.
func Logger(zl *zerolog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path

		c.Next()

		if zl == nil {
			return
		}

		latency := time.Since(start)
		statusCode := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method
		reqID := c.GetString(constants.HeaderRequestID)
		corrID := c.GetString(constants.HeaderCorrelationID)
		if corrID == "" {
			corrID = reqID
		}
		userID := c.GetString(constants.HeaderUserID)
		if userID == "" {
			userID = c.GetHeader(constants.HeaderUserID)
		}

		event := zl.Info()
		if statusCode >= 500 {
			event = zl.Error()
		} else if statusCode >= 400 {
			event = zl.Warn()
		}

		event.
			Str(logger.FieldLogType, string(logger.LogTypeAccess)).
			Str(logger.FieldProtocol, logger.ProtocolHTTP).
			Int(logger.FieldStatusCode, statusCode).
			Str(logger.FieldMethod, method).
			Str(logger.FieldPath, path).
			Str(logger.FieldClientIP, clientIP).
			Int64(logger.FieldDurationMS, latency.Milliseconds()).
			Str(logger.FieldRequestID, reqID).
			Str(logger.FieldCorrelationID, corrID).
			Str(logger.FieldUserID, userID).
			Msg("Request completed")
	}
}
