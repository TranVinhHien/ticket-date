package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	commonlogger "github.com/TranVinhHien/ticket-date/be/common/logger"
	_ "github.com/TranVinhHien/ticket-date/be/user-service/docs"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/logging"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/user-service/internal/services"
)

var confPath = flag.String("config", "", "Path to user service config yaml file")

// @title Plan-Travel API
// @version 1.0
// @description This is a sample server for Plan-Travel.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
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
		Service:     "user-service",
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

	db := database.GetDB()
	err = database.Migrate(db, migrations.FS, ".")
	if err != nil {
		stdLog.Fatal(context.Background(), "DB_MIGRATE_ERROR", err, "Failed to migrate database")
	}
	stdLog.Info(context.Background(), "Database migrated successfully")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo)
	uploadService, err := services.NewUploadService()
	if err != nil {
		stdLog.Fatal(context.Background(), "SERVICE_INIT_ERROR", err, "Failed to initialize UploadService")
	}
	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	uploadHandler := handlers.NewUploadHandler(uploadService)

	// Setup Router
	r := router.SetupRouter(authHandler, authService, uploadHandler)

	// Start server
	port := config.App.HttpServer.Port
	if port == 0 {
		port = 8080
	}
	address := fmt.Sprintf(":%d", port)
	stdLog.Info(context.Background(), "Server starting", commonlogger.Fields{"address": address})
	if err := r.Run(address); err != nil {
		stdLog.Fatal(context.Background(), "SERVER_STOPPED", err, "Server stopped")
	}
}
