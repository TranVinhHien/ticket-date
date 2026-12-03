package logging

import (
	"context"
	"sync"

	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
)

var (
	mu       sync.RWMutex
	defaultL = commonlogger.New(commonlogger.Config{Service: "inventory-service"})
)

// Init initializes the shared standardized logger for inventory-service.
func Init(cfg commonlogger.Config) *commonlogger.Logger {
	if cfg.Service == "" {
		cfg.Service = "inventory-service"
	}
	l := commonlogger.New(cfg)
	mu.Lock()
	defaultL = l
	mu.Unlock()
	return l
}

// L returns the initialized common logger instance.
func L() *commonlogger.Logger {
	mu.RLock()
	l := defaultL
	mu.RUnlock()
	return l
}

// Close flushes buffered async logs.
func Close() {
	if l := L(); l != nil {
		_ = l.Close()
	}
}

// Error logs a service-layer error using the standardized ERROR schema.
func Error(ctx context.Context, location string, err error) {
	if err == nil {
		return
	}
	L().Error(ctx, "SERVICE_ERROR", err, location)
}
