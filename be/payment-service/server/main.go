package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	grpcClient "github.com/TranVinhHien/ticket-date/be/common/grpc/client"
	pbOrder "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/order"
	commonKafka "github.com/TranVinhHien/ticket-date/be/common/kafka"
	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	_ "github.com/TranVinhHien/ticket-date/be/payment-service/docs"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/cron"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/providers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
)

var confPath = flag.String("config", "", "Path to payment service config yaml file")

// @title Payment Service API
// @version 1.0
// @description Payment Service API for ticket date system.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8084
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
		Service:     "payment-service",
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

	// Initialize repositories
	paymentRepo := repository.NewPaymentRepository(pool)

	// Initialize gRPC client pool for order-service
	var orderClient pbOrder.OrderServiceClient
	if config.App.GRPCClient.OrderHost != "" && config.App.GRPCClient.OrderPort != 0 {
		orderAddr := fmt.Sprintf("%s:%d", config.App.GRPCClient.OrderHost, config.App.GRPCClient.OrderPort)
		orderPool, err := grpcClient.NewClientPool(
			orderAddr,
			4,
			grpcClient.WithTimeout(5*time.Second),
			grpcClient.WithInsecure(),
		)
		if err != nil {
			stdLog.Warn(context.Background(), "Failed to connect to order gRPC server", commonlogger.Fields{"addr": orderAddr, "error": err.Error()})
		} else {
			defer orderPool.Close()
			orderClient = pbOrder.NewOrderServiceClient(orderPool)
		}
	}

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

	// Initialize provider registry (single registration point for all payment providers)
	providerRegistry := providers.NewDefaultRegistry(&config.App)

	// Initialize services
	providerService := services.NewPaymentProviderService(paymentRepo)
	transactionService := services.NewPaymentTransactionService(
		paymentRepo,
		orderClient,
		providerRegistry,
		config.App.SePay.PayCodePrefix,
	)
	eventBroker := services.NewRedisPaymentEventBroker(database.GetRedisClient())
	webhookService := services.NewWebhookService(paymentRepo, providerRegistry, kafkaProducer)
	webhookService.SetEventBroker(eventBroker)

	// Initialize and start cron jobs
	if config.App.Cron.Enabled {
		cronManager, err := cron.NewConfiguredManager(
			config.App.Cron,
			paymentRepo,
			providerRegistry,
			webhookService,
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
	providerHandler := handlers.NewPaymentProviderHandler(providerService)
	transactionHandler := handlers.NewPaymentTransactionHandler(transactionService)
	transactionHandler.SetEventBroker(eventBroker)
	webhookHandler := handlers.NewWebhookHandler(webhookService)

	// Setup Router
	r := router.SetupRouter(providerHandler, transactionHandler, webhookHandler)

	// Start server
	address := fmt.Sprintf(":%d", config.App.HttpServer.Port)
	stdLog.Info(context.Background(), "Payment server starting", commonlogger.Fields{"address": address})
	if err := r.Run(address); err != nil {
		stdLog.Fatal(context.Background(), "SERVER_STOPPED", err, "Server stopped")
	}
}
