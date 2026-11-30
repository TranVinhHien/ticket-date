# Ticket-Date Microservices

A ticket booking backend built with Go microservices, PostgreSQL, Redis, Apache Kafka, gRPC, and an API Gateway.

## Architecture Overview

The backend consists of **5 core services**:

| Service | Directory | HTTP Port | gRPC Port | Dependencies |
| :--- | :--- | :---: | :---: | :--- |
| **Gateway** | `be/gateway` | `8000` | - | All backend HTTP services, `permissions.json` |
| **User Service** | `be/user-service` | `8080` | - | PostgreSQL (`user`), AWS S3 |
| **Event Service** | `be/event-service` | `8081` | `50051` | PostgreSQL (`ticket`), Redis |
| **Inventory Service** | `be/inventory-service` | `8082` | `50052` | PostgreSQL (`inventory`), Redis, Kafka, AWS S3 |
| **Order Service** | `be/order-service` | `8083` | `50053` | PostgreSQL (`order`), Redis, Kafka, Event & Inventory gRPC, AWS S3 |

### Gateway Routing (`:8000`)

- `/api/v1/auth` → `user-service:8080` (public)
- `/api/v1/users`, `/api/v1/upload` → `user-service:8080` (auth required)
- `/api/v1/organizers`, `/api/v1/venues`, `/api/v1/events` → `event-service:8081` (public)
- `/api/v1/inventories` → `inventory-service:8082` (public)
- `/api/v1/orders` → `order-service:8083` (auth required)

---

## Prerequisites

- **Docker** and **Docker Compose** (v2+)
- **Go 1.26+** and **Make** (only required if building/running services locally outside Docker)
- **PostgreSQL client (`psql`)** or GUI tool (optional, for creating databases)

---

## 1. Resource & Infrastructure Setup

The system requires **PostgreSQL 16**, **Redis 7**, and **Apache Kafka 3.9+** (KRaft mode).

### Option A: Bundled Infrastructure via Docker Compose (Recommended)

`docker-compose.yml` includes an `infra` profile for PostgreSQL, Redis, and Kafka:

```bash
docker compose --profile infra up -d postgres redis kafka
```

Wait until all three containers are healthy:

```bash
docker compose --profile infra ps
```

### Option B: Standalone Docker Containers

If you prefer running infrastructure containers manually (see `init-source.txt`), create a network and start each container:

```bash
docker network create ticket_network

# PostgreSQL 16
docker run -d \
  --name ticket_postgres \
  --restart unless-stopped \
  --network ticket_network \
  -p 5432:5432 \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=ticket \
  -e PGDATA=/var/lib/postgresql/data/pgdata \
  -v "$(pwd)/be/data/postgres:/var/lib/postgresql/data" \
  postgres:16-alpine

# Redis 7
docker run -d \
  --name ticket_redis \
  --restart unless-stopped \
  --network ticket_network \
  -p 6379:6379 \
  -v "$(pwd)/be/data/redis:/data" \
  redis:7-alpine redis-server --appendonly yes

# Apache Kafka (KRaft)
docker run -d --name ticket-date-kafka -p 9092:9092 \
  -e KAFKA_NODE_ID=1 \
  -e KAFKA_PROCESS_ROLES=broker,controller \
  -e KAFKA_LISTENERS=PLAINTEXT://:9092,CONTROLLER://:9093 \
  -e KAFKA_ADVERTISED_LISTENERS=PLAINTEXT://localhost:9092 \
  -e KAFKA_CONTROLLER_LISTENER_NAMES=CONTROLLER \
  -e KAFKA_LISTENER_SECURITY_PROTOCOL_MAP=CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT \
  -e KAFKA_CONTROLLER_QUORUM_VOTERS=1@localhost:9093 \
  -e KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR=1 \
  -e KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR=1 \
  -e KAFKA_TRANSACTION_STATE_LOG_MIN_ISR=1 \
  -e KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS=0 \
  -e KAFKA_AUTO_CREATE_TOPICS_ENABLE=true \
  apache/kafka:3.9.0
```

### Create Required PostgreSQL Databases

Each backend service uses its own PostgreSQL database:
- `user-service` → `user`
- `event-service` → `ticket` (created automatically by `POSTGRES_DB=ticket`)
- `inventory-service` → `inventory`
- `order-service` → `order`

Create the remaining databases (`user`, `inventory`, `order`) before starting the services:

```bash
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE \"user\";"
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE inventory;"
docker exec -it ticket-postgres psql -U postgres -c "CREATE DATABASE \"order\";"
```

> **Note:** Each service automatically runs its embedded SQL migrations (`internal/database/migrations/*.sql`) on startup, so you do not need to run migrations manually.

---

## 2. Service Configuration (`./env`)

Configuration files for the 5 services live in `./env/`:

- `./env/gateway.development.yaml`
- `./env/user.development.yaml`
- `./env/event.development.yaml`
- `./env/inventory.development.yaml`
- `./env/order.development.yaml`

Reference templates are also available in `be/gateway/gateway.example.yaml` and `be/<service>/app.example.yaml`.

### Key Settings to Check Before Running

1. **Database, Redis, Kafka, and gRPC Hosts**:
   - **If using Docker Compose `--profile infra`**: set `cockroach_db.host` to `postgres`, `redis.host` to `redis`, `kafka.brokers` to `["kafka:9092"]`, and in `order.development.yaml` set `grpc_client.event_host` to `event-service` and `grpc_client.inventory_host` to `inventory-service`.
   - **If running services locally with Go**: set those hosts to `localhost` (or your host/WSL IP).
   - **If using external infrastructure from Docker**: use `host.docker.internal` or your reachable host IP.
2. **JWT Secret (`token.secret`)**:
   - Ensure `token.secret` is identical across `gateway.development.yaml` and the other 4 service configs.
3. **AWS S3 (`aws.*`)** *(optional for local testing unless using file upload)*:
   - Update `region`, `access_key_id`, `secret_access_key`, and `bucket_name` in `user.development.yaml`, `inventory.development.yaml`, and `order.development.yaml`.

---

## 3. Running the 5 Services

### Method 1: Docker Compose (Recommended)

#### Build and run everything (infra + all 5 services)

```bash
docker compose --profile infra up -d --build
```

#### Build and run only the 5 app services (using external infra)

```bash
docker compose up -d --build
```

#### Useful Docker Compose Commands

```bash
# Check status and health checks
docker compose ps

# View logs for all services or a specific service
docker compose logs -f
docker compose logs -f gateway order-service

# Rebuild and restart a single service after code changes
docker compose up -d --build gateway

# Reload configuration after editing ./env/*.development.yaml
docker compose restart gateway

# Stop all services (and infrastructure)
docker compose --profile infra down

# Stop and remove persisted volumes (resets DB, Redis, Kafka data)
docker compose --profile infra down -v
```

---

### Method 2: Running Locally with Go & Makefile

Make sure PostgreSQL, Redis, and Kafka are running and your config files point to `localhost` (or the appropriate host).

Each service resolves its configuration in this order:
1. `-config <path>` CLI flag
2. `CONFIG_FILE` (or `CONFIG_PATH` / `APP_CONFIG`) environment variable
3. `app.<APP_ENV>.yaml` (defaults to `app.development.yaml`) in the service directory

#### Using `be/Makefile`

From the `be/` directory, run each service in its own terminal:

```bash
cd be

# Terminal 1 - User Service (:8080)
CONFIG_FILE=../env/user.development.yaml make run-user

# Terminal 2 - Event Service (:8081 HTTP, :50051 gRPC)
CONFIG_FILE=../env/event.development.yaml make run-event

# Terminal 3 - Inventory Service (:8082 HTTP, :50052 gRPC)
CONFIG_FILE=../env/inventory.development.yaml make run-inventory

# Terminal 4 - Order Service (:8083 HTTP, :50053 gRPC)
CONFIG_FILE=../env/order.development.yaml make run-order

# Terminal 5 - API Gateway (:8000)
CONFIG_FILE=../env/gateway.development.yaml make run-gateway
```

> **Tip:** Start `event-service` and `inventory-service` before `order-service`, and start all 4 backend services before `gateway`.

#### Using `go run` Directly

```bash
cd be/user-service && go run server/main.go -config ../../env/user.development.yaml
cd be/event-service && go run server/main.go -config ../../env/event.development.yaml
cd be/inventory-service && go run server/main.go -config ../../env/inventory.development.yaml
cd be/order-service && go run server/main.go -config ../../env/order.development.yaml
cd be/gateway && go run server/main.go -config ../../env/gateway.development.yaml
```

#### Building Docker Images via `be/Makefile`

```bash
cd be

# Build all 5 service images
make build-all

# Build a single service image
make build-gateway
make build SERVICE=order-service

# Remove local service images
make clean-images
```

---

## 4. Verifying the Services

Once running, check the health endpoints:

```bash
curl http://localhost:8000/health   # gateway
curl http://localhost:8080/health   # user-service
curl http://localhost:8081/health   # event-service
curl http://localhost:8082/health   # inventory-service
curl http://localhost:8083/health   # order-service
```

All 5 endpoints should return HTTP `200 OK`.
