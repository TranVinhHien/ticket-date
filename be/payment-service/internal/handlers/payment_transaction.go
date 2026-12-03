package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/pagination"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/middleware"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentTransactionHandler struct {
	service     services.PaymentTransactionService
	eventBroker services.PaymentEventBroker
}

func NewPaymentTransactionHandler(service services.PaymentTransactionService) *PaymentTransactionHandler {
	return &PaymentTransactionHandler{service: service}
}

func (h *PaymentTransactionHandler) SetEventBroker(broker services.PaymentEventBroker) {
	h.eventBroker = broker
}

// CreatePaymentTransaction creates a new payment transaction with status NOT_STARTED.
// @Summary Create payment transaction
// @Description Creates a payment transaction in NOT_STARTED status for a reserved order.
// @Tags PaymentTransaction
// @Accept json
// @Produce json
// @Param request body dto.CreatePaymentTransactionRequest true "Create Payment Transaction Request"
// @Success 201 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 403 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 409 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payments [post]
func (h *PaymentTransactionHandler) CreatePaymentTransaction(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == nil || *userID == uuid.Nil {
		respondError(c, http.StatusUnauthorized, errors.New("unauthorized: missing or invalid user id"))
		return
	}

	var req dto.CreatePaymentTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}
	if strings.TrimSpace(req.IdempotencyKey) == "" {
		req.IdempotencyKey = strings.TrimSpace(c.GetHeader("Idempotency-Key"))
	}

	result, err := h.service.CreatePaymentTransaction(c.Request.Context(), *userID, req)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrInvalidOrderID),
			errors.Is(err, dto.ErrInvalidProviderID),
			errors.Is(err, dto.ErrInvalidAmount),
			errors.Is(err, dto.ErrInvalidIdempotencyKey),
			errors.Is(err, dto.ErrProviderInactive),
			errors.Is(err, dto.ErrOrderNotPayable),
			errors.Is(err, dto.ErrOrderExpired):
			respondError(c, http.StatusBadRequest, err)
		case errors.Is(err, dto.ErrInvalidUserID):
			respondError(c, http.StatusUnauthorized, err)
		case errors.Is(err, dto.ErrPaymentForbidden):
			respondError(c, http.StatusForbidden, err)
		case errors.Is(err, dto.ErrProviderNotFound),
			errors.Is(err, dto.ErrOrderNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrPaymentAlreadyExists):
			respondError(c, http.StatusConflict, err)
		case errors.Is(err, dto.ErrOrderServiceUnavailable):
			respondError(c, http.StatusServiceUnavailable, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusCreated, "payment transaction created successfully", result)
}

// ListMyTransactions retrieves paginated payment transactions for the authenticated user.
// @Summary List user payment transactions
// @Description Retrieves payment transactions belonging to the authenticated user.
// @Tags PaymentTransaction
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page limit (default 10, max 100)"
// @Success 200 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payments [get]
func (h *PaymentTransactionHandler) ListMyTransactions(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == nil || *userID == uuid.Nil {
		respondError(c, http.StatusUnauthorized, errors.New("unauthorized: missing or invalid user id"))
		return
	}

	var query dto.BaseQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	items, total, err := h.service.ListMyTransactions(c.Request.Context(), *userID, query.GetPage(), query.GetLimit())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	meta := pagination.NewPaginationMeta(total, query.GetPage(), query.GetLimit())
	respondPaginated(c, items, meta)
}

// GetByID retrieves a payment transaction by ID.
// @Summary Get payment transaction by ID
// @Description Retrieves a payment transaction by its UUID.
// @Tags PaymentTransaction
// @Produce json
// @Param id path string true "Payment Transaction ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 403 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payments/{id} [get]
func (h *PaymentTransactionHandler) GetByID(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == nil || *userID == uuid.Nil {
		respondError(c, http.StatusUnauthorized, errors.New("unauthorized: missing or invalid user id"))
		return
	}

	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid payment transaction id"))
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), *userID, id)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrPaymentNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrPaymentForbidden):
			respondError(c, http.StatusForbidden, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusOK, "payment transaction retrieved successfully", result)
}

// GetByOrderID retrieves a payment transaction by order ID.
// @Summary Get payment transaction by order ID
// @Description Retrieves the payment transaction associated with a given order ID.
// @Tags PaymentTransaction
// @Produce json
// @Param orderId path string true "Order ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 401 {object} dto.Response
// @Failure 403 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payments/order/{orderId} [get]
func (h *PaymentTransactionHandler) GetByOrderID(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == nil || *userID == uuid.Nil {
		respondError(c, http.StatusUnauthorized, errors.New("unauthorized: missing or invalid user id"))
		return
	}

	orderID, err := uuid.Parse(c.Param("orderId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid order id"))
		return
	}

	result, err := h.service.GetByOrderID(c.Request.Context(), *userID, orderID)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrPaymentNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrPaymentForbidden):
			respondError(c, http.StatusForbidden, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusOK, "payment transaction retrieved successfully", result)
}

// StreamOrderEvents streams realtime payment status updates for an order via Server-Sent Events (SSE).
func (h *PaymentTransactionHandler) StreamOrderEvents(c *gin.Context) {
	userID := middleware.GetUserID(c)
	if userID == nil || *userID == uuid.Nil {
		respondError(c, http.StatusUnauthorized, errors.New("unauthorized: missing or invalid user id"))
		return
	}

	orderID, err := uuid.Parse(c.Param("orderId"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid order id"))
		return
	}

	currentTx, err := h.service.GetByOrderID(c.Request.Context(), *userID, orderID)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrPaymentNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrPaymentForbidden):
			respondError(c, http.StatusForbidden, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)

	writeSSE := func(eventName string, payload any) bool {
		data, marshalErr := json.Marshal(payload)
		if marshalErr != nil {
			return false
		}
		if _, writeErr := fmt.Fprintf(c.Writer, "event: %s\ndata: %s\n\n", eventName, data); writeErr != nil {
			return false
		}
		c.Writer.Flush()
		return true
	}

	// If payment is already in a terminal state, emit immediately and close.
	if currentTx.Status == dto.PaymentStatusSuccess || currentTx.Status == dto.PaymentStatusFailed {
		evtName := "payment.succeeded"
		if currentTx.Status == dto.PaymentStatusFailed {
			evtName = "payment.failed"
		}
		var paymentCode, refCode string
		if currentTx.PaymentCode != nil {
			paymentCode = *currentTx.PaymentCode
		}
		if currentTx.ReferenceCode != nil {
			refCode = *currentTx.ReferenceCode
		}
		_ = writeSSE(evtName, services.PaymentStatusEvent{
			Event:                evtName,
			PaymentTransactionID: currentTx.ID,
			OrderID:              currentTx.OrderID,
			UserID:               currentTx.UserID,
			Status:               currentTx.Status,
			PaymentCode:          paymentCode,
			ReferenceCode:        refCode,
			PaidAmount:           currentTx.PaidAmount,
			PaidAt:               currentTx.PaidAt,
		})
		return
	}

	if h.eventBroker == nil {
		_ = writeSSE("connected", gin.H{"order_id": orderID.String(), "realtime": false})
		return
	}

	eventsCh, cleanup, subErr := h.eventBroker.Subscribe(c.Request.Context(), orderID)
	if subErr != nil {
		_ = writeSSE("error", gin.H{"message": "failed to subscribe to payment events"})
		return
	}
	defer cleanup()

	_ = writeSSE("connected", gin.H{"order_id": orderID.String(), "realtime": true})

	heartbeat := time.NewTicker(20 * time.Second)
	defer heartbeat.Stop()

	for {
		select {
		case <-c.Request.Context().Done():
			return
		case evt, ok := <-eventsCh:
			if !ok {
				return
			}
			if !writeSSE(evt.Event, evt) {
				return
			}
			if evt.Status == dto.PaymentStatusSuccess || evt.Status == dto.PaymentStatusFailed {
				return
			}
		case <-heartbeat.C:
			if _, writeErr := fmt.Fprint(c.Writer, ": keepalive\n\n"); writeErr != nil {
				return
			}
			c.Writer.Flush()
		}
	}
}
