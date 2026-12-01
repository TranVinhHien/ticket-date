package dto

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrProviderNotFound      = errors.New("payment provider not found")
	ErrProviderCodeExists    = errors.New("payment provider code already exists")
	ErrInvalidProviderCode   = errors.New("payment provider code is required")
	ErrInvalidProviderName   = errors.New("payment provider name is required")
	ErrProviderInUse         = errors.New("payment provider is currently in use and cannot be deleted")
)

type CreatePaymentProviderRequest struct {
	Code     string `json:"code" binding:"required,max=50"`
	Name     string `json:"name" binding:"required,max=100"`
	IsActive *bool  `json:"is_active"`
}

type UpdatePaymentProviderRequest struct {
	Code     string `json:"code" binding:"required,max=50"`
	Name     string `json:"name" binding:"required,max=100"`
	IsActive *bool  `json:"is_active" binding:"required"`
}

type PaymentProviderResponse struct {
	ID        uuid.UUID `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
