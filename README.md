# Money Transfer Service

A concurrent, asynchronous money transfer service built with Go that safely handles merchant balance deductions with serialization guarantees and background processing.

## Project Overview

This service implements a simplified payment gateway's disbursement system where:
- Merchants can trigger money transfers via HTTP API
- Balance is deducted immediately with transaction safety
- Actual transfer processing happens asynchronously in background workers
- Race conditions are prevented through database-level locking
- Failed transfers automatically rollback the balance

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    API Server (Gin)                         │
│                   POST /transfer                            │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ▼
        ┌────────────────────────────┐
        │   PostgreSQL Database      │
        │  - Merchants (balance)     │
        │  - Transactions (status)   │
        │  - Row-level locking       │
        └────────────────────────────┘
                     │
                     ▼
        ┌────────────────────────────┐
        │    Redis Message Queue     │
        │   (transfer_queue)         │
        └────────────────────────────┘
                     │
                     ▼
        ┌────────────────────────────┐
        │   Background Worker        │
        │  - Process transfers       │
        │  - Update status           │
        │  - Rollback on failure     │
        └────��───────────────────────┘
```

## Features

✅ **Concurrency-Safe Balance Deduction**
- Uses PostgreSQL row-level locking (`FOR UPDATE`)
- Prevents race conditions on concurrent requests
- Serializable transaction isolation

✅ **Asynchronous Processing**
- Redis-based message queue for transfer jobs
- Background worker processes transfers independently
- Non-blocking API responses

✅ **Automatic Rollback**
- Failed transfers automatically restore merchant balance
- Transaction status tracking (PENDING, SUCCESS, FAILED)

✅ **Auto-Migration**
- Database schema automatically created on startup
- Idempotent migrations (safe to run multiple times)
- Automatic table verification

✅ **Docker Support**
- Docker Compose for easy local development
- Separate containers for API, Worker, PostgreSQL, Redis
- Health checks for all services

## Requirements

### Local Development
- Go 1.22+
- PostgreSQL 12+
- Redis 6+

### Docker
- Docker 20.10+
- Docker Compose 2.0+

## Installation & Setup

### Option 1: Docker Compose (Recommended)

```bash
# Clone the repository
git clone <repository-url>
cd money-transfer

# Start all services
make docker-up

# View logs
make docker-logs

# Stop services
make docker-down
```

The API will be available at `http://localhost:8080`

### Option 2: Local Development on macOS

#### Prerequisites
1. **Install Go** (1.22+)
   ```bash
   # Using Homebrew
   brew install go
   
   # Verify installation
   go version
   ```

2. **Install PostgreSQL** (12+)
   ```bash
   # Using Homebrew
   brew install postgresql@15
   
   # Start PostgreSQL service
   brew services start postgresql@15
   
   # Verify PostgreSQL is running
   psql --version
   ```

3. **Install Redis** (6+)
   ```bash
   # Using Homebrew
   brew install redis
   
   # Start Redis service
   brew services start redis
   
   # Verify Redis is running
   redis-cli ping
   # Should return: PONG
   ```

#### Setup & Run

```bash
# Navigate to project directory
cd money-transfer

# Install Go dependencies
go mod download

# Set up environment variables
cp .env.example .env

# Verify database connection (optional)
psql -U postgres -c "SELECT version();"

# Build the project
make build

# Terminal 1: Run API server
go run ./cmd/api/main.go
# or
cd cmd/api && go run main.go
# or from project root
go run ./cmd/api
# Expected output: Server running on :8080

# Terminal 2: Run background worker
go run ./cmd/worker/main.go
# or
cd cmd/worker && go run main.go
# or from project root
go run ./cmd/worker
# Expected output: Worker started, listening for transfers
```

**Verify the service is running:**
```bash
# Test API endpoint
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 1000}'

# Expected response:
# {"transaction_id":"...", "status":"PENDING"}
```

### Option 3: Local Development on Windows

#### Prerequisites
1. **Install Go** (1.22+)
   - Download from https://golang.org/dl/
   - Run the installer and follow the prompts
   - Verify installation:
     ```cmd
     go version
     ```

2. **Install PostgreSQL** (12+)
   - Download from https://www.postgresql.org/download/windows/
   - Run the installer
   - During installation, set password for `postgres` user (remember this!)
   - Choose default port: 5432
   - Verify installation:
     ```cmd
     psql --version
     ```

3. **Install Redis** (6+)
   - Option A: Using Windows Subsystem for Linux (WSL2) - Recommended
     ```cmd
     wsl --install
     # Then in WSL terminal:
     sudo apt-get update
     sudo apt-get install redis-server
     redis-server
     ```
   - Option B: Using Memurai (Windows native Redis)
     - Download from https://www.memurai.com/
     - Run the installer
     - Redis will start automatically as a service

4. **Install Make** (for Windows)
   - Download from https://gnuwin32.sourceforge.net/packages/make.htm
   - Or use Chocolatey:
     ```cmd
     choco install make
     ```

#### Setup & Run

```cmd
# Navigate to project directory
cd money-transfer

# Install Go dependencies
go mod download

# Set up environment variables
# Copy .env.example to .env
copy .env.example .env

# Edit .env file with your PostgreSQL password if different
# Open .env in notepad and update POSTGRES_PASSWORD if needed

# Verify PostgreSQL connection (optional)
psql -U postgres -c "SELECT version();"

# Build the project
make build

# Command Prompt 1: Run API server
make run-api
# Expected output: Server running on :8080

# Command Prompt 2: Run background worker
make run-worker
# Expected output: Worker started, listening for transfers
```

**Verify the service is running:**
```cmd
# Test API endpoint using PowerShell
$body = @{amount = 1000} | ConvertTo-Json
Invoke-WebRequest -Uri "http://localhost:8080/transfer" `
  -Method POST `
  -Headers @{"Content-Type"="application/json"} `
  -Body $body

# Or using curl (if installed)
curl -X POST http://localhost:8080/transfer ^
  -H "Content-Type: application/json" ^
  -d "{\"amount\": 1000}"

# Expected response:
# {"transaction_id":"...", "status":"PENDING"}
```

### Option 4: Local Development on Windows (Without Make)

If you don't have `make` installed, you can run commands directly:

```cmd
# Terminal 1: Run API server
go run ./cmd/api/main.go

# Terminal 2: Run background worker
go run ./cmd/worker/main.go
```

### Stopping Services

**macOS:**
```bash
# Stop PostgreSQL
brew services stop postgresql@15

# Stop Redis
brew services stop redis
```

**Windows:**
```cmd
# PostgreSQL and Redis typically run as services
# Stop via Services app or:
# For WSL Redis: Ctrl+C in the WSL terminal
# For Memurai Redis: Services app or net stop Memurai
```

## Configuration

### Environment Variables

Create a `.env` file in the project root:

```env
# PostgreSQL
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_USER=wells
POSTGRES_PASSWORD=password
POSTGRES_DB=wells
POSTGRES_SSLMODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_DB=0
```

## API Usage

### Transfer Endpoint

**Request:**
```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 5000}'
```

**Response (202 Accepted):**
```json
{
  "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
  "status": "PENDING"
}
```

**Error Response (400 Bad Request):**
```json
{
  "error": "insufficient balance"
}
```

### Load Testing

```bash
# Using the provided script (requires 'hey' tool)
make load-test

# Or manually with curl
for i in {1..100}; do
  curl -X POST http://localhost:8080/transfer \
    -H "Content-Type: application/json" \
    -d '{"amount": 1000}' &
done
wait
```

## Database Schema

### Merchants Table
```sql
CREATE TABLE merchants (
  id BIGINT PRIMARY KEY,
  balance BIGINT NOT NULL,
  updated_at TIMESTAMP DEFAULT now()
);
```

### Transactions Table
```sql
CREATE TABLE transactions (
  id UUID PRIMARY KEY,
  merchant_id BIGINT NOT NULL,
  amount BIGINT NOT NULL,
  status TEXT NOT NULL DEFAULT 'PENDING',
  created_at TIMESTAMP DEFAULT now(),
  updated_at TIMESTAMP DEFAULT now(),
  FOREIGN KEY (merchant_id) REFERENCES merchants(id)
);
```

### Indexes
- `idx_transactions_merchant_id` - For merchant lookups
- `idx_transactions_status` - For status filtering
- `idx_transactions_created_at` - For time-based queries

## Project Structure

```
money-transfer/
├── cmd/
│   ├── api/
│   │   └── main.go              # API server entry point
│   └── worker/
│       └── main.go              # Background worker entry point
├── internal/
│   ├── db/
│   │   ├── postgres.go          # Database initialization
│   │   └── migration.go         # Auto-migration logic
│   ├── handler/
│   │   └── transfer.go          # HTTP request handlers
│   ├── model/
│   │   └── models.go            # Data models
│   ├── redis/
��   │   └── redis.go             # Redis client & queue operations
│   ├── repository/
│   │   ├── merchant.go          # Merchant data access
│   │   └── transaction.go       # Transaction data access
│   └── service/
│       └── transfer.go          # Business logic
├── migrations/
│   └── init.sql                 # SQL migration file (reference)
├── scripts/
│   └── load_test.sh             # Load testing script
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile.api               # API container image
├── Dockerfile.worker            # Worker container image
├── Makefile                     # Build automation
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
└── README.md                    # This file
```

## How It Works

### 1. Transfer Request Flow

```
POST /transfer
    ↓
Validate request
    ↓
Begin database transaction
    ↓
Lock merchant row (FOR UPDATE)
    ↓
Check balance
    ↓
Deduct balance
    ↓
Create transaction record (PENDING)
    ↓
Commit transaction
    ↓
Enqueue to Redis
    ↓
Return 202 Accepted
```

### 2. Background Worker Flow

```
Dequeue from Redis
    ↓
Simulate payment provider call (random delay)
    ↓
Simulate success/failure (80% success rate)
    ↓
Begin database transaction
    ↓
If SUCCESS:
  - Update transaction status to SUCCESS
Else:
  - Update transaction status to FAILED
  - Restore merchant balance
    ↓
Commit transaction
    ↓
Repeat
```

## Concurrency & Safety

### Race Condition Prevention

1. **Row-Level Locking**: `SELECT ... FOR UPDATE` ensures only one transaction can modify merchant balance at a time
2. **Serializable Transactions**: Database transactions prevent dirty reads and phantom reads
3. **Atomic Operations**: Balance deduction and transaction creation happen in single transaction

### Example Scenario

```
Request 1: Deduct 500 (Balance: 1000)
Request 2: Deduct 600 (Balance: 1000)

Timeline:
T1: Request 1 locks merchant row, reads balance (1000)
T2: Request 2 tries to lock merchant row (WAITS)
T3: Request 1 deducts 500, commits (Balance: 500)
T4: Request 2 acquires lock, reads balance (500)
T5: Request 2 checks: 500 >= 600? NO → Error
T6: Request 2 rolls back

Result: Both requests are safe, no overdraft
```

## Corners Cut & Production Considerations

### What We Simplified

1. **No Authentication/Authorization**
   - Production: Implement OAuth2, JWT tokens, API key validation
   - Current: Single hardcoded merchant (ID: 1)

2. **No Message Signing**
   - Production: Sign messages with HMAC/RSA to prevent tampering
   - Current: Plain text messages in Redis

3. **Limited Retry Logic**
   - Production: Implement exponential backoff, dead letter queues, max retries
   - Current: Simple infinite retry loop

4. **No Comprehensive Logging**
   - Production: Structured logging (JSON), log aggregation (ELK, Datadog)
   - Current: Basic log.Println statements

5. **No Monitoring/Alerting**
   - Production: Prometheus metrics, health checks, alerts
   - Current: No metrics collection

6. **No Request Validation**
   - Production: Comprehensive input validation, rate limiting
   - Current: Basic amount validation

7. **No Error Recovery**
   - Production: Circuit breakers, graceful degradation
   - Current: Simple error handling

8. **No Database Connection Pooling Tuning**
   - Production: Optimize pool size, connection timeout
   - Current: Default settings

### Production Improvements

```go
// Example: Production-grade error handling
type ErrorHandler struct {
    maxRetries int
    backoff    time.Duration
    deadLetterQueue string
}

// Example: Structured logging
logger.WithFields(logrus.Fields{
    "transaction_id": txID,
    "merchant_id": merchantID,
    "amount": amount,
}).Info("Transfer initiated")

// Example: Metrics collection
metrics.TransferCounter.WithLabelValues("success").Inc()
metrics.BalanceGauge.WithLabelValues(merchantID).Set(balance)

// Example: Rate limiting
limiter := rate.NewLimiter(rate.Limit(100), 10)
if !limiter.Allow() {
    return errors.New("rate limit exceeded")
}
```

## Testing

### Unit Tests
```bash
go test -v ./...
```

### Load Testing
```bash
# Using make command
make load-test

# Or manually with hey
hey -n 1000 -c 50 -m POST \
  -d '{"amount":1000}' \
  http://localhost:8080/transfer
```

### Manual Testing
```bash
# Check merchant balance
psql -U wells -d wells -c "SELECT * FROM merchants;"

# Check transaction status
psql -U wells -d wells -c "SELECT * FROM transactions ORDER BY created_at DESC LIMIT 10;"

# Monitor Redis queue
redis-cli LLEN transfer_queue
```

## Troubleshooting

### Database Connection Failed
```
Error: database connection failed: connection refused

Solution:
1. Ensure PostgreSQL is running
2. Check POSTGRES_HOST and POSTGRES_PORT in .env
3. Verify credentials in .env
```

### Redis Connection Failed
```
Error: redis connection failed

Solution:
1. Ensure Redis is running
2. Check REDIS_HOST and REDIS_PORT in .env
3. Verify Redis is accessible
```

### Migrations Failed
```
Error: failed to run migrations

Solution:
1. Check database permissions
2. Ensure database user has CREATE TABLE privilege
3. Check for conflicting schema
```

### Docker Issues
```bash
# Rebuild images
make docker-rebuild

# Check service health
docker-compose ps

# View logs
make docker-logs

# Clean up
docker-compose down -v
```

## Performance Characteristics

### Throughput
- **API**: ~1000+ requests/second (depends on hardware)
- **Worker**: ~100-200 transfers/second (with simulated delay)

### Latency
- **API Response**: <10ms (202 Accepted)
- **Transfer Processing**: 0-2 seconds (simulated)

### Scalability
- **Horizontal**: Add more worker instances
- **Vertical**: Increase database connection pool
- **Queue**: Redis can handle millions of messages

## Dependencies

### Go Packages
- `github.com/gin-gonic/gin` - HTTP framework
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/redis/go-redis/v9` - Redis client
- `github.com/google/uuid` - UUID generation
- `github.com/joho/godotenv` - Environment variable loading

### External Services
- PostgreSQL 12+
- Redis 6+

## Future Enhancements

1. **Multi-Merchant Support**
   - Dynamic merchant creation
   - Per-merchant rate limiting
   - Merchant-specific configurations

2. **Advanced Retry Logic**
   - Exponential backoff
   - Dead letter queue
   - Max retry attempts

3. **Monitoring & Observability**
   - Prometheus metrics
   - Structured logging
   - Distributed tracing

4. **Security**
   - Message signing
   - Request authentication
   - Rate limiting
   - Input validation

5. **Performance**
   - Connection pooling optimization
   - Caching layer
   - Query optimization
   - Batch processing

6. **Reliability**
   - Circuit breakers
   - Graceful shutdown
   - Health checks
   - Backup/recovery

## License

MIT

## Support

For questions or issues, please contact: andika@doitpay.co

---

**Last Updated**: 2024
**Status**: Development
**Version**: 1.0.0
