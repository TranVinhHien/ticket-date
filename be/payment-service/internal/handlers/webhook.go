package handlers

import (
	"io"
	"net/http"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
	"github.com/gin-gonic/gin"
)

const maxWebhookBodyBytes = 1 << 20 // 1 MiB

type WebhookHandler struct {
	service services.WebhookService
}

func NewWebhookHandler(service services.WebhookService) *WebhookHandler {
	return &WebhookHandler{service: service}
}

// HandleWebhook receives inbound payment notifications from external providers (e.g. SePay).
func (h *WebhookHandler) HandleWebhook(c *gin.Context) {
	providerCode := c.Param("providerCode")

	rawBody, err := io.ReadAll(io.LimitReader(c.Request.Body, maxWebhookBodyBytes))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read request body"})
		return
	}

	statusCode, body, _ := h.service.ProcessWebhook(c.Request.Context(), providerCode, c.Request.Header, rawBody)
	c.JSON(statusCode, body)
}
