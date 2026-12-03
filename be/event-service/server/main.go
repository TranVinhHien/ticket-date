package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/TranVinhHien/ticket-date/be/common/cache"
	"github.com/TranVinhHien/ticket-date/be/common/grpc/interceptor"
	pbEvent "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/event"
	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/event-service/internal/services"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
)

var confPath = flag.String("config", "", "Path to event service config yaml file")

func main() {
	flag.Parse()
	targetConfig := config.ResolveConfigFile(*confPath)
	conf, err := config.LoadConfig(targetConfig)
	if err != nil {
		logging.L().Fatal(context.Background(), "CONFIG_LOAD_ERROR", err, "Invalid configuration")
	}
	config.App = *conf

	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	stdLog := logging.Init(commonlogger.Config{
		Service:     "event-service",
		Environment: env,
		Version:     "v1.0.0",
		Level:       conf.HttpServer.LogLevel,
		Pretty:      env == "development",
		Async:       true,
	})
	defer logging.Close()

	// Connect to database
	database.Connect()
	defer database.Close()

	// Connect to Redis
	database.ConnectRedis()
	defer database.CloseRedis()

	db := database.GetDB()
	err = database.Migrate(db, migrations.FS, ".")
	if err != nil {
		stdLog.Fatal(context.Background(), "DB_MIGRATE_ERROR", err, "Failed to migrate database")
	}
	stdLog.Info(context.Background(), "Database migrated successfully")

	// Initialize repositories
	organizerRepo := repository.NewOrganizerRepository(db)
	venueRepo := repository.NewVenueRepository(db)
	eventRepo := repository.NewEventRepository(db)

	cacheTTL := config.App.Redis.CacheTTL
	if cacheTTL <= 0 {
		cacheTTL = 5 * time.Minute
	}
	negativeCacheTTL := config.App.Redis.NegativeCacheTTL
	if negativeCacheTTL <= 0 {
		negativeCacheTTL = 1 * time.Minute
	}

	var cacheEngine cache.Cache
	if rdb := database.GetRedisClient(); rdb != nil {
		cacheEngine = cache.NewRedisCache(rdb, cacheTTL)
	} else {
		cacheEngine = cache.NewMemoryCache(cacheTTL, 1*time.Minute)
	}

	// Initialize services
	organizerService := services.NewOrganizerService(organizerRepo)
	venueService := services.NewVenueService(venueRepo, organizerRepo)
	eventService := services.NewEventService(eventRepo, organizerRepo, venueRepo, cacheEngine, cacheTTL, negativeCacheTTL)

	// Initialize handlers
	organizerHandler := handlers.NewOrganizerHandler(organizerService)
	venueHandler := handlers.NewVenueHandler(venueService)
	eventHandler := handlers.NewEventHandler(eventService)

	// Start gRPC Server
	grpcAddr := fmt.Sprintf(":%d", config.App.HttpServer.GRPCPort)
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		stdLog.Warn(context.Background(), "Failed to listen on gRPC port", commonlogger.Fields{"port": config.App.HttpServer.GRPCPort, "error": err.Error()})
	} else {
		grpcServer := grpc.NewServer(
			grpc.MaxConcurrentStreams(2048),
			grpc.InitialWindowSize(1<<20),
			grpc.InitialConnWindowSize(1<<21),
			grpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
				MinTime:             10 * time.Second,
				PermitWithoutStream: true,
			}),
			grpc.KeepaliveParams(keepalive.ServerParameters{
				MaxConnectionIdle:     30 * time.Minute,
				MaxConnectionAge:      2 * time.Hour,
				MaxConnectionAgeGrace: 5 * time.Minute,
				Time:                  2 * time.Minute,
				Timeout:               20 * time.Second,
			}),
			grpc.ChainUnaryInterceptor(interceptor.DefaultServerUnaryInterceptors(stdLog.Zerolog())...),
			grpc.ChainStreamInterceptor(interceptor.DefaultServerStreamInterceptors(stdLog.Zerolog())...),
		)
		pbEvent.RegisterEventServiceServer(grpcServer, handlers.NewEventGRPCHandler(eventService))

		go func() {
			stdLog.Info(context.Background(), "Event gRPC server starting", commonlogger.Fields{"address": grpcAddr})
			if err := grpcServer.Serve(lis); err != nil {
				stdLog.Error(context.Background(), "GRPC_SERVER_STOPPED", err, "Event gRPC server stopped")
			}
		}()
		defer grpcServer.GracefulStop()
	}

	// Setup Router
	r := router.SetupRouter(organizerHandler, venueHandler, eventHandler)

	// Start server
	address := fmt.Sprintf(":%d", config.App.HttpServer.Port)
	stdLog.Info(context.Background(), "Event server starting", commonlogger.Fields{"address": address})
	if err := r.Run(address); err != nil {
		stdLog.Fatal(context.Background(), "SERVER_STOPPED", err, "Server stopped")
	}
}
