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

	pbEvent "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/event"
	pbInventory "github.com/TranVinhHien/ticket-date/be/common/grpc/pb/inventory"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/cache"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/config"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/database"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/database/migrations"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/handlers"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/repository"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/router"
	"github.com/TranVinhHien/ticket-date/be/order-service/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"google.golang.org/grpc"
)

var testPool *pgxpool.Pool
var testRouter *gin.Engine

type stubInventoryClient struct{}

func (s *stubInventoryClient) DeductStock(ctx context.Context, in *pbInventory.DeductStockRequest, opts ...grpc.CallOption) (*pbInventory.DeductStockResponse, error) {
	return &pbInventory.DeductStockResponse{Success: true}, nil
}

func (s *stubInventoryClient) RestoreStock(ctx context.Context, in *pbInventory.RestoreStockRequest, opts ...grpc.CallOption) (*pbInventory.RestoreStockResponse, error) {
	return &pbInventory.RestoreStockResponse{Success: true}, nil
}

type stubEventClient struct{}

func (s *stubEventClient) GetTicketTypes(ctx context.Context, in *pbEvent.GetTicketTypesRequest, opts ...grpc.CallOption) (*pbEvent.GetTicketTypesResponse, error) {
	items := make([]*pbEvent.TicketTypeDetail, 0, len(in.TicketTypeIds))
	for _, id := range in.TicketTypeIds {
		items = append(items, &pbEvent.TicketTypeDetail{
			Id:       id,
			Name:     "VIP Integration Ticket",
			Sku:      "VIP-INT-01",
			Price:    500000,
			Currency: "VND",
		})
	}
	return &pbEvent.GetTicketTypesResponse{TicketTypes: items}, nil
}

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

	cacheEngine := cache.NewMemoryCache(5*time.Minute, 1*time.Minute)
	orderRepo := repository.NewOrderRepository(testPool)
	orderService := services.NewOrderService(orderRepo, cacheEngine, &stubInventoryClient{}, &stubEventClient{})
	orderHandler := handlers.NewOrderHandler(orderService)

	testRouter = router.SetupRouter(orderHandler)
	exitCode = m.Run()
}
