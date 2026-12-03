package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcClient "github.com/TranVinhHien/ticket-date/be/common/grpc/client"
	"github.com/TranVinhHien/ticket-date/be/common/grpc/interceptor"
	pbEvent "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/event"
	pbInventory "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/inventory"
	pbOrder "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/order"
	commonKafka "github.com/TranVinhHien/ticket-date/be/common/kafka"
	"github.com/TranVinhHien/ticket-date/be/common/kafka/events"
	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	_ "github.com/TranVinhHien/ticket-date/be/order-service/docs"
	"google.golang.org/grpc"
	"google.golang.org/grpc/keepalive"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/cache"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/consumers"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/cron"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/services"
)

var confPath = flag.String("config", "", "Path to order service config yaml file")

// @title Order Service API
// @version 1.0
// @description Order Service API for ticket date system.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api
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
		Service:     "order-service",
		Environment: env,
		Version:     "v1.0.0",
		Level:       conf.HttpServer.LogLevel,
		Pretty:      env == "development",
		Async:       true,
	})
	defer logging.Close()

	// Connect to database (pgxpool)
	database.Connect()
	defer database.Close()

	// Connect to Redis
	database.ConnectRedis()
	defer database.CloseRedis()

	pool := database.GetPool()
	err = database.Migrate(pool, migrations.FS, ".")
	if err != nil {
		stdLog.Fatal(context.Background(), "DB_MIGRATE_ERROR", err, "Failed to migrate database")
	}
	stdLog.Info(context.Background(), "Database migrated successfully")

	// Initialize cache (uses Redis by default, fallback to in-memory if Redis client is not available)
	var cacheEngine cache.Cache
	if rdb := database.GetRedisClient(); rdb != nil {
		cacheEngine = cache.NewRedisCache(rdb, 5*time.Minute)
	} else {
		cacheEngine = cache.NewMemoryCache(5*time.Minute, 1*time.Minute)
	}

	// Initialize repositories
	orderRepo := repository.NewOrderRepository(pool)

	// Initialize gRPC client pool for inventory service
	var inventoryClient pbInventory.InventoryServiceClient
	if config.App.GRPCClient.InventoryHost != "" && config.App.GRPCClient.InventoryPort != 0 {
		inventoryAddr := fmt.Sprintf("%s:%d", config.App.GRPCClient.InventoryHost, config.App.GRPCClient.InventoryPort)
		invPoolSize := config.App.GRPCClient.InventoryPoolSize
		if invPoolSize <= 0 {
			invPoolSize = 16
		}
		pool, err := grpcClient.NewClientPool(
			inventoryAddr,
			invPoolSize,
			grpcClient.WithTimeout(5*time.Second),
			grpcClient.WithInsecure(),
		)
		if err != nil {
			stdLog.Warn(context.Background(), "Failed to connect to inventory gRPC server", commonlogger.Fields{"addr": inventoryAddr, "error": err.Error()})
		} else {
			defer pool.Close()
			inventoryClient = pbInventory.NewInventoryServiceClient(pool)
		}
	}

	// Initialize gRPC client pool for event service
	var eventClient pbEvent.EventServiceClient
	if config.App.GRPCClient.EventHost != "" && config.App.GRPCClient.EventPort != 0 {
		eventAddr := fmt.Sprintf("%s:%d", config.App.GRPCClient.EventHost, config.App.GRPCClient.EventPort)
		evPoolSize := config.App.GRPCClient.EventPoolSize
		if evPoolSize <= 0 {
			evPoolSize = 16
		}
		eventPool, err := grpcClient.NewClientPool(
			eventAddr,
			evPoolSize,
			grpcClient.WithTimeout(5*time.Second),
			grpcClient.WithInsecure(),
		)
		if err != nil {
			stdLog.Warn(context.Background(), "Failed to connect to event gRPC server", commonlogger.Fields{"addr": eventAddr, "error": err.Error()})
		} else {
			defer eventPool.Close()
			eventClient = pbEvent.NewEventServiceClient(eventPool)
		}
	}

	// Initialize services
	orderService := services.NewOrderService(orderRepo, cacheEngine, inventoryClient, eventClient)

	// Initialize Kafka producer if brokers are configured
	var kafkaProducer commonKafka.Producer
	if len(config.App.Kafka.Brokers) > 0 {
		zlog := *stdLog.Zerolog()
		kafkaProducer, err = commonKafka.NewProducer(commonKafka.ProducerConfig{
			Brokers:            config.App.Kafka.Brokers,
			ClientID:           config.App.Kafka.ClientID,
			Compression:        config.App.Kafka.Compression,
			BatchMaxBytes:      config.App.Kafka.BatchMaxBytes,
			LingerMs:           config.App.Kafka.LingerMs,
			MaxBufferedRecords: config.App.Kafka.MaxBufferedRecords,
			AllowAutoTopic:     config.App.Kafka.AllowAutoTopic,
		}, zlog)
		if err != nil {
			stdLog.Warn(context.Background(), "Failed to initialize Kafka producer", commonlogger.Fields{"error": err.Error()})
		} else {
			defer func() {
				closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				_ = kafkaProducer.Close(closeCtx)
			}()
		}
	}

	// Initialize and start Kafka consumer for inventory events
	if len(config.App.Kafka.Brokers) > 0 && config.App.Kafka.GroupID != "" {
		zlog := *stdLog.Zerolog()
		kafkaConsumer, err := commonKafka.NewConsumer(commonKafka.ConsumerConfig{
			Brokers:      config.App.Kafka.Brokers,
			ClientID:     config.App.Kafka.ClientID,
			GroupID:      config.App.Kafka.GroupID,
			Topics:       []string{events.EventInventoryReserved, events.EventInventoryReservationFailed, events.TopicPaymentEvents},
			MaxRetries:   config.App.Kafka.MaxRetries,
			RetryBackoff: config.App.Kafka.RetryBackoff,
			DLQEnabled:   config.App.Kafka.DLQEnabled,
			DLQSuffix:    config.App.Kafka.DLQSuffix,
		}, zlog)
		if err != nil {
			stdLog.Warn(context.Background(), "Failed to initialize Kafka consumer", commonlogger.Fields{"error": err.Error()})
		} else {
			consumers.RegisterInventoryEventHandlers(kafkaConsumer, orderService)
			consumers.RegisterPaymentEventHandlers(kafkaConsumer, orderService)
			consumerCtx, cancelConsumer := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer cancelConsumer()
			if err := kafkaConsumer.Start(consumerCtx); err != nil {
				stdLog.Warn(context.Background(), "Failed to start Kafka consumer", commonlogger.Fields{"error": err.Error()})
			} else {
				defer func() {
					stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					_ = kafkaConsumer.Stop(stopCtx)
				}()
			}
		}
	}

	// Initialize and start cron jobs
	if config.App.Cron.Enabled {
		cronManager, err := cron.NewConfiguredManager(
			config.App.Cron,
			orderRepo,
			kafkaProducer,
		)
		if err != nil {
			stdLog.Fatal(context.Background(), "CRON_INIT_ERROR", err, "Failed to initialize cron manager")
		}
		cronCtx, cancelCron := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer cancelCron()
		cronManager.Start(cronCtx)
		defer cronManager.Stop()
	}

	// Initialize handlers
	orderHandler := handlers.NewOrderHandler(orderService)

	// Start gRPC Server
	if config.App.HttpServer.GRPCPort > 0 {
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
			pbOrder.RegisterOrderServiceServer(grpcServer, handlers.NewOrderGRPCHandler(orderService))

			go func() {
				stdLog.Info(context.Background(), "Order gRPC server starting", commonlogger.Fields{"address": grpcAddr})
				if err := grpcServer.Serve(lis); err != nil {
					stdLog.Error(context.Background(), "GRPC_SERVER_STOPPED", err, "Order gRPC server stopped")
				}
			}()
			defer grpcServer.GracefulStop()
		}
	}

	// Setup Router
	r := router.SetupRouter(orderHandler)

	// Start server
	address := fmt.Sprintf(":%d", config.App.HttpServer.Port)
	stdLog.Info(context.Background(), "Order server starting", commonlogger.Fields{"address": address})
	if err := r.Run(address); err != nil {
		stdLog.Fatal(context.Background(), "SERVER_STOPPED", err, "Server stopped")
	}
}
