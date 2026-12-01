package handlers

import (
	"errors"
	"net/http"

	"github.com/TranVinhHien/ticket-date/be/common/pagination"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers/dto"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentProviderHandler struct {
	service services.PaymentProviderService
}

func NewPaymentProviderHandler(service services.PaymentProviderService) *PaymentProviderHandler {
	return &PaymentProviderHandler{service: service}
}

// CreateProvider creates a new payment provider.
// @Summary Create payment provider
// @Description Creates a new payment provider configuration.
// @Tags PaymentProvider
// @Accept json
// @Produce json
// @Param request body dto.CreatePaymentProviderRequest true "Create Payment Provider Request"
// @Success 201 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 409 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers [post]
func (h *PaymentProviderHandler) CreateProvider(c *gin.Context) {
	var req dto.CreatePaymentProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	result, err := h.service.Create(c.Request.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrInvalidProviderCode),
			errors.Is(err, dto.ErrInvalidProviderName):
			respondError(c, http.StatusBadRequest, err)
		case errors.Is(err, dto.ErrProviderCodeExists):
			respondError(c, http.StatusConflict, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusCreated, "payment provider created successfully", result)
}

// ListProviders retrieves paginated payment providers.
// @Summary List payment providers
// @Description Retrieves a paginated list of payment providers.
// @Tags PaymentProvider
// @Produce json
// @Param page query int false "Page number (default 1)"
// @Param limit query int false "Page limit (default 10, max 100)"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers [get]
func (h *PaymentProviderHandler) ListProviders(c *gin.Context) {
	var query dto.BaseQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	providers, total, err := h.service.List(c.Request.Context(), query.GetPage(), query.GetLimit())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	meta := pagination.NewPaginationMeta(total, query.GetPage(), query.GetLimit())
	respondPaginated(c, providers, meta)
}

// ListActiveProviders retrieves all active payment providers.
// @Summary List active payment providers
// @Description Retrieves all active payment providers for checkout selection.
// @Tags PaymentProvider
// @Produce json
// @Success 200 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers/active [get]
func (h *PaymentProviderHandler) ListActiveProviders(c *gin.Context) {
	providers, err := h.service.ListActive(c.Request.Context())
	if err != nil {
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	respond(c, http.StatusOK, "active payment providers retrieved successfully", providers)
}

// GetProviderByID retrieves a payment provider by ID.
// @Summary Get payment provider by ID
// @Description Retrieves a payment provider by its UUID.
// @Tags PaymentProvider
// @Produce json
// @Param id path string true "Payment Provider ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers/{id} [get]
func (h *PaymentProviderHandler) GetProviderByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid payment provider id"))
		return
	}

	result, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, dto.ErrProviderNotFound) {
			respondError(c, http.StatusNotFound, err)
			return
		}
		respondError(c, http.StatusInternalServerError, err)
		return
	}

	respond(c, http.StatusOK, "payment provider retrieved successfully", result)
}

// UpdateProvider updates an existing payment provider.
// @Summary Update payment provider
// @Description Updates a payment provider by ID.
// @Tags PaymentProvider
// @Accept json
// @Produce json
// @Param id path string true "Payment Provider ID"
// @Param request body dto.UpdatePaymentProviderRequest true "Update Payment Provider Request"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 409 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers/{id} [put]
func (h *PaymentProviderHandler) UpdateProvider(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid payment provider id"))
		return
	}

	var req dto.UpdatePaymentProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, err)
		return
	}

	result, err := h.service.Update(c.Request.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrProviderNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrInvalidProviderCode),
			errors.Is(err, dto.ErrInvalidProviderName):
			respondError(c, http.StatusBadRequest, err)
		case errors.Is(err, dto.ErrProviderCodeExists):
			respondError(c, http.StatusConflict, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusOK, "payment provider updated successfully", result)
}

// DeleteProvider deletes a payment provider by ID.
// @Summary Delete payment provider
// @Description Deletes a payment provider by its UUID.
// @Tags PaymentProvider
// @Produce json
// @Param id path string true "Payment Provider ID"
// @Success 200 {object} dto.Response
// @Failure 400 {object} dto.Response
// @Failure 404 {object} dto.Response
// @Failure 409 {object} dto.Response
// @Failure 500 {object} dto.Response
// @Router /api/v1/payment-providers/{id} [delete]
func (h *PaymentProviderHandler) DeleteProvider(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		respondError(c, http.StatusBadRequest, errors.New("invalid payment provider id"))
		return
	}

	err = h.service.Delete(c.Request.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, dto.ErrProviderNotFound):
			respondError(c, http.StatusNotFound, err)
		case errors.Is(err, dto.ErrProviderInUse):
			respondError(c, http.StatusConflict, err)
		default:
			respondError(c, http.StatusInternalServerError, err)
		}
		return
	}

	respond(c, http.StatusOK, "payment provider deleted successfully", nil)
}
