package providers

import (
	"fmt"
	"strings"
	"sync"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
)

// Registry stores all registered PaymentProvider adapters keyed by lowercase provider code.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]PaymentProvider
}

// NewRegistry creates an empty provider registry.
func NewRegistry() *Registry {
	return &Registry{
		providers: make(map[string]PaymentProvider),
	}
}

// NewDefaultRegistry is the single place where all payment provider adapters are registered.
// To add a new provider in the future, implement PaymentProvider and register it here.
func NewDefaultRegistry(cfg *config.Config) *Registry {
	reg := NewRegistry()
	if cfg != nil {
		reg.Register(NewSePayProvider(cfg.SePay))
	}
	return reg
}

// Register adds or replaces a provider adapter in the registry.
func (r *Registry) Register(p PaymentProvider) {
	if p == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[strings.ToLower(strings.TrimSpace(p.Code()))] = p
}

// Get retrieves a registered provider adapter by its code.
func (r *Registry) Get(code string) (PaymentProvider, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.providers[strings.ToLower(strings.TrimSpace(code))]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrProviderNotRegistered, code)
	}
	return p, nil
}
