# IoT Sensor Data Platform — TimescaleDB Demo

A Go backend service demonstrating IoT sensor data ingestion and time-series querying using **TimescaleDB** (PostgreSQL extension). Built with **Gin** web framework and structured layered architecture.

## Tech Stack

- **Go 1.24** — HTTP server with Gin framework
- **TimescaleDB** — time-series hypertable, `time_bucket` aggregation
- **PostgreSQL 16** — underlying database
- **pgx** — high-performance PostgreSQL driver with connection pooling
- **Docker + Docker Compose** — containerized deployment
- **Rate Limiting** — tollbooth middleware for API protection
- **Authentication** — JWT-based middleware

## Architecture

```
IoT Device → POST /sensor/insert → Go Service (Gin) → TimescaleDB (hypertable)
                    ↓ (Auth middleware)
                    
             POST /sensor/insert-batch (Batch COPY protocol)
             
Dashboard  ← GET /sensor/aggregated/:device_id ← TimescaleDB (time_bucket query)
```

## API Endpoints

| Method | Endpoint | Auth | Description |
|--------|----------|------|-------------|
| POST | `/sensor/insert` | ✓ Required | Ingest single sensor reading (JWT required) |
| POST | `/sensor/insert-batch` | ✗ | Ingest multiple readings (batch insert via COPY) |
| GET | `/sensor/aggregated/:device_id` | ✗ | Get aggregated readings for a device |

## Key Features

### 1. Layered Architecture
Clean separation of concerns with controllers, services, repositories, and domain models:
- **Controllers** → HTTP request handling (Gin)
- **Services** → Business logic
- **Repositories** → Data access layer
- **Domain** → DTOs and models

### 2. TimescaleDB Hypertable
Regular PostgreSQL table converted to a hypertable — automatically partitioned by time for fast range queries:
```sql
SELECT create_hypertable('sensor_readings', by_range('time'), if_not_exists => TRUE)
```

### 3. time_bucket Aggregation
TimescaleDB's `time_bucket` function groups time-series data into intervals:
```sql
SELECT time_bucket('1 hour', time) AS bucket, AVG(temperature)
FROM sensor_readings
WHERE device_id = $1 AND time >= NOW() - INTERVAL '24 hours'
GROUP BY bucket ORDER BY bucket DESC
```

### 4. Batch Insert with pgx CopyFrom
High-throughput batch inserts using PostgreSQL COPY protocol — much faster than individual INSERTs at scale:
```go
db.Pool.CopyFrom(ctx, []string{"sensor_readings"}, columns, rowSource)
```

### 5. Connection Pooling & Rate Limiting
- **pgxpool** with configurable min/max connections for concurrent device handling
- **tollbooth** rate limiter to prevent API abuse (1000 requests per 60 seconds by default)

## Running Locally

### Prerequisites
- Docker Desktop
- Go 1.24 (for local development without Docker)

### Steps

```bash
# Clone the repo
git clone https://github.com/arifhdyt72/iot-timescaledb-demo
cd iot-timescaledb-demo

# Start TimescaleDB + Go app
docker compose up --build

# App will be available at http://localhost:8088
```

### Test the API

**Ingest a single reading (requires JWT token):**
```bash
curl -X POST http://localhost:8088/sensor/insert \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"device_id": "sensor-001", "temperature": 32.5, "humidity": 65.2}'
```

**Batch ingest (no auth required):**
```bash
curl -X POST http://localhost:8088/sensor/insert-batch \
  -H "Content-Type: application/json" \
  -d '[
    {"device_id": "sensor-001", "temperature": 32.5, "humidity": 65.2},
    {"device_id": "sensor-001", "temperature": 33.1, "humidity": 64.8},
    {"device_id": "sensor-002", "temperature": 28.0, "humidity": 70.0}
  ]'
```

**Get aggregated readings:**
```bash
curl http://localhost:8088/sensor/aggregated/sensor-001
```

## Project Structure

```
.
├── main.go                      # Application entry point
├── config.json                  # Configuration (port, DB credentials, etc)
├── Dockerfile                   # Container image definition
├── docker-compose.yaml          # Multi-container setup (PostgreSQL + App)
├── config/                      # Configuration loading
│   ├── config.go
│   ├── database.go
│   └── logger.go
├── controllers/                 # HTTP request handlers
│   ├── registry.go
│   └── sensor/
│       └── sensor.go
├── services/                    # Business logic
│   ├── registry.go
│   └── sensor/
│       └── sensor.go
├── repositories/                # Data access layer
│   ├── registry.go
│   └── sensor/
│       └── sensor.go
├── domain/                      # Domain models
│   ├── dto/                     # Data Transfer Objects
│   │   └── sensor.go
│   └── models/                  # Database models
│       └── sensor.go
├── routes/                      # API route definitions
│   ├── registry.go
│   └── sensor/
│       └── sensor.go
├── middleware/                  # HTTP middleware (auth, rate limit, etc)
│   └── middleware.go
├── migrations/                  # Database migrations
│   ├── fresh/                   # Initial schema
│   └── update/                  # Schema updates
└── constants/                   # Application constants
    ├── error/
    ├── header.go
```

## Configuration

Edit `config.json` to customize:

```json
{
  "port": 8088,                          // HTTP server port
  "appName": "posgres-service",
  "appEnv": "localhost",
  "database": {
    "host": "host.docker.internal",      // PostgreSQL host
    "port": 5433,
    "name": "iot-timescaledb",           // Database name
    "username": "postgres",
    "password": "password123",
    "maxOpenConnection": 100,
    "maxIdleConnection": 50,
    "maxLifetimeConnection": 600,
    "maxIdleTime": 300
  },
  "rateLimiterMaxRequest": 1000,         // Rate limiting: 1000 requests
  "rateLimiterTimeSecond": 60,           // Per 60 seconds
  "jwtSecretKey": "your-secret-key",     // JWT signing key
  "jwtExpirationTime": 1440              // Token validity in minutes
}
```

## Why TimescaleDB for IoT?

| Scenario | Plain PostgreSQL | TimescaleDB |
|----------|-----------------|-------------|
| Insert 10K readings/sec | Slow at scale | Optimized with hypertable partitioning |
| Query last 24h average | Full table scan risk | Partition pruning — only scans relevant chunks |
| Store 1 year of sensor data | Large single table | Auto-compressed older chunks |
| `time_bucket` aggregation | Manual GROUP BY with date_trunc | Native optimized function |
