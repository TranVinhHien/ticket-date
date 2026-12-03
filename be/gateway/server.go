package gateway

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/TranVinhHien/ticket-date/be/gateway/config"
	"github.com/TranVinhHien/ticket-date/be/gateway/middlewares"
	"github.com/TranVinhHien/ticket-date/be/gateway/permissions"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
)

// Server encapsulates the Gateway engine, configuration, and routing logic.
type Server struct {
	cfg           *config.Config
	logger        *zerolog.Logger
	engine        *gin.Engine
	permEvaluator *permissions.Evaluator
}

// NewServer initializes the Gin engine, registers middleware, and configures routes.
func NewServer(
	cfg *config.Config,
	logger *zerolog.Logger,
	permEvaluator *permissions.Evaluator,
) *Server {
	if cfg.HttpServer.Mode != "" {
		gin.SetMode(cfg.HttpServer.Mode)
	}

	engine := gin.New()
	engine.RedirectTrailingSlash = false
	engine.RedirectFixedPath = false

	engine.Use(gin.Recovery())
	engine.Use(middlewares.RequestID())
	if logger != nil {
		engine.Use(middlewares.Logger(logger))
	}

	// CORS middleware
	engine.Use(corsMiddleware(cfg))

	s := &Server{
		cfg:           cfg,
		logger:        logger,
		engine:        engine,
		permEvaluator: permEvaluator,
	}

	s.setupRoutes()
	return s
}

func corsMiddleware(cfg *config.Config) gin.HandlerFunc {
	allowOrigins := "*"
	if len(cfg.HttpServer.AllowOrigins) > 0 && cfg.HttpServer.AllowOrigins[0] != "" {
		allowOrigins = strings.Join(cfg.HttpServer.AllowOrigins, ", ")
	}

	allowMethods := "GET, POST, PUT, PATCH, DELETE, OPTIONS"
	if len(cfg.HttpServer.AllowMethods) > 0 {
		allowMethods = strings.Join(cfg.HttpServer.AllowMethods, ", ")
	}

	allowHeaders := "Origin, Content-Type, Accept, Authorization, X-Request-ID, X-User-ID, X-User-Email, X-User-Roles, Idempotency-Key"
	if len(cfg.HttpServer.AllowHeaders) > 0 {
		allowHeaders = strings.Join(cfg.HttpServer.AllowHeaders, ", ")
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			c.Writer.Header().Set("Access-Control-Allow-Origin", origin)
			c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		} else {
			c.Writer.Header().Set("Access-Control-Allow-Origin", allowOrigins)
		}
		c.Writer.Header().Set("Access-Control-Allow-Methods", allowMethods)
		c.Writer.Header().Set("Access-Control-Allow-Headers", allowHeaders)
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

func (s *Server) setupRoutes() {
	// Gateway health check endpoint
	s.engine.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": s.cfg.App.Name,
			"version": s.cfg.App.Version,
			"status":  "OK",
			"time":    time.Now().Format(time.RFC3339),
		})
	})

	// Stateless Auth & Permission middleware
	authMiddleware := middlewares.AuthMiddleware(s.cfg.Token.Secret, s.permEvaluator, s.logger)

	for _, route := range s.cfg.Gateway.Routes {
		target := route.Target
		prefix := strings.TrimRight(route.Prefix, "/")
		if target == "" || prefix == "" {
			continue
		}

		handler, err := NewReverseProxyHandler(target, s.logger)
		if err != nil {
			if s.logger != nil {
				s.logger.Error().
					Err(err).
					Str("prefix", prefix).
					Str("target", target).
					Msg("[Gateway] Failed to create proxy handler")
			}
			continue
		}

		var rateLimitMiddleware gin.HandlerFunc
		var rateWindow time.Duration
		if route.RateLimit > 0 {
			rateWindow, err = middlewares.ParseRateWindow(route.RateWindow)
			if err != nil {
				if s.logger != nil {
					s.logger.Warn().
						Err(err).
						Str("prefix", prefix).
						Msg("[Gateway] Invalid rate_window, falling back to 1m")
				}
				rateWindow = middlewares.DefaultRateWindow
			}
			rateLimitMiddleware = middlewares.NewRateLimiter(route.RateLimit, rateWindow, s.logger).Middleware()
		}

		if s.logger != nil {
			authStatus := "public"
			if route.AuthRequired {
				authStatus = "protected (token & role permissions)"
			}
			logEvent := s.logger.Info().
				Str("prefix", prefix+"/*").
				Str("target", target).
				Str("auth", authStatus)
			if route.RateLimit > 0 {
				logEvent = logEvent.
					Int("rate_limit", route.RateLimit).
					Dur("rate_window", rateWindow)
			}
			logEvent.Msg("[Gateway] Route configured")
		}

		proxyFunc := handler.Handle()

		var handlers []gin.HandlerFunc
		if route.AuthRequired {
			handlers = append(handlers, authMiddleware)
		}
		if rateLimitMiddleware != nil {
			handlers = append(handlers, rateLimitMiddleware)
		}
		handlers = append(handlers, proxyFunc)

		s.engine.Any(prefix, handlers...)
		s.engine.Any(prefix+"/*any", handlers...)
	}

	// 404 handler for unmatched routes
	s.engine.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"code":    "404",
			"message": fmt.Sprintf("Gateway: route not found for %s %s", c.Request.Method, c.Request.URL.Path),
			"meta":    nil,
			"data":    nil,
		})
	})
}

// Engine returns the underlying Gin engine.
func (s *Server) Engine() *gin.Engine {
	return s.engine
}

// Run starts the gateway HTTP server.
func (s *Server) Run() error {
	addr := fmt.Sprintf("%s:%d", s.cfg.HttpServer.Host, s.cfg.HttpServer.Port)
	if s.logger != nil {
		s.logger.Info().
			Str("service", s.cfg.App.Name).
			Str("address", addr).
			Msg("[Gateway] Service is listening")
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           s.engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return srv.ListenAndServe()
}
