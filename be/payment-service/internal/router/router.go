package router

import (
	"context"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	commonmw "github.com/TranVinhHien/ticket-date/be/common/middleware"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/middleware"
)

// SetupRouter initializes and configures the gin router for payment service.
func SetupRouter(
	providerHandler *handlers.PaymentProviderHandler,
	transactionHandler *handlers.PaymentTransactionHandler,
	webhookHandler *handlers.WebhookHandler,
) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(commonmw.RequestID())
	r.Use(commonmw.AccessLogger(logging.L()))

	// Public provider webhook endpoints (authenticated via provider signature, not user JWT)
	if webhookHandler != nil {
		r.POST("/api/v1/webhooks/:providerCode", webhookHandler.HandleWebhook)
	}

	// Gateway Auth Middleware extracts X-User-ID header passed by API Gateway
	r.Use(middleware.GatewayAuthMiddleware())

	// Health check with DB and Redis probe
	r.GET("/health", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "ok"
		if pool := database.GetPool(); pool == nil || pool.Ping(ctx) != nil {
			dbStatus = "down"
		}

		redisStatus := "ok"
		if err := database.PingRedis(ctx); err != nil {
			redisStatus = "down"
		}

		statusCode := 200
		statusMsg := "ok"
		if dbStatus != "ok" {
			statusCode = 503
			statusMsg = "degraded"
		}

		c.JSON(statusCode, dto.Response{
			Code:    fmt.Sprintf("%d", statusCode),
			Message: statusMsg,
			Data: gin.H{
				"database": dbStatus,
				"redis":    redisStatus,
			},
		})
	})

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := r.Group("/api/v1")
	{
		providers := api.Group("/payment-providers")
		{
			providers.POST("", providerHandler.CreateProvider)
			providers.GET("", providerHandler.ListProviders)
			providers.GET("/active", providerHandler.ListActiveProviders)
			providers.GET("/:id", providerHandler.GetProviderByID)
			providers.PUT("/:id", providerHandler.UpdateProvider)
			providers.DELETE("/:id", providerHandler.DeleteProvider)
		}

		payments := api.Group("/payments")
		{
			payments.POST("", transactionHandler.CreatePaymentTransaction)
			payments.GET("", transactionHandler.ListMyTransactions)
			payments.GET("/order/:orderId/events", transactionHandler.StreamOrderEvents)
			payments.GET("/order/:orderId", transactionHandler.GetByOrderID)
			payments.GET("/:id", transactionHandler.GetByID)
		}
	}

	return r
}
