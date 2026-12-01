//go:build integration

package integration

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/payment-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
)

var testPool *pgxpool.Pool
var testRouter *gin.Engine

func applyDBConfigFromDSN(dsn string) error {
	u, err := url.Parse(dsn)
	if err != nil {
		return err
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port == 0 {
		port = 5432
	}
	password, _ := u.User.Password()
	sslMode := u.Query().Get("sslmode")
	if sslMode == "" {
		sslMode = "disable"
	}
	config.App.CockroachDB.Host = u.Hostname()
	config.App.CockroachDB.Port = port
	config.App.CockroachDB.User = u.User.Username()
	config.App.CockroachDB.Password = password
	config.App.CockroachDB.DBName = strings.TrimPrefix(u.Path, "/")
	config.App.CockroachDB.SSLMode = sslMode
	return nil
}

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)

	var dsn string
	var container testcontainers.Container
	var err error

	if envDSN := os.Getenv("TEST_DB_DSN"); envDSN != "" {
		dsn = envDSN
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		pgContainer, err := tcpostgres.Run(ctx, "postgres:16-alpine",
			tcpostgres.WithDatabase("ticket"),
			tcpostgres.WithUsername("test"),
			tcpostgres.WithPassword("test"),
			tcpostgres.BasicWaitStrategies(),
		)
		if err != nil {
			fmt.Fprintf(os.Stderr, "start postgres container: %v\n", err)
			os.Exit(1)
		}
		container = pgContainer

		dsn, err = pgContainer.ConnectionString(ctx, "sslmode=disable")
		if err != nil {
			fmt.Fprintf(os.Stderr, "postgres connection string: %v\n", err)
			os.Exit(1)
		}
	}

	exitCode := 1
	defer func() {
		database.Close()
		if container != nil {
			if err := testcontainers.TerminateContainer(container); err != nil {
				fmt.Fprintf(os.Stderr, "terminate postgres container: %v\n", err)
			}
		}
		os.Exit(exitCode)
	}()

	if err = applyDBConfigFromDSN(dsn); err != nil {
		fmt.Fprintf(os.Stderr, "parse postgres dsn: %v\n", err)
		return
	}

	database.Connect()
	testPool = database.GetPool()

	if err = database.Migrate(testPool, migrations.FS, "."); err != nil {
		fmt.Fprintf(os.Stderr, "migrate postgres: %v\n", err)
		return
	}

	if err = seedTestData(context.Background(), testPool); err != nil {
		fmt.Fprintf(os.Stderr, "seed postgres: %v\n", err)
		return
	}

	config.App.Token.Secret = "integration-secret"

	paymentRepo := repository.NewPaymentRepository(testPool)
	providerService := services.NewPaymentProviderService(paymentRepo)
	transactionService := services.NewPaymentTransactionService(paymentRepo)

	providerHandler := handlers.NewPaymentProviderHandler(providerService)
	transactionHandler := handlers.NewPaymentTransactionHandler(transactionService)

	testRouter = router.SetupRouter(providerHandler, transactionHandler)
	exitCode = m.Run()
}
