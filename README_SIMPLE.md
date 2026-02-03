# Money Transfer Service

Layanan transfer uang yang aman dan concurrent dengan Go. Menangani deduction balance merchant dengan jaminan serialisasi dan background processing.

## 🚀 Quick Start (Pilih Salah Satu)

### Option 1: Docker (Paling Mudah) ⭐

**Prasyarat:**
- Docker Desktop (sudah terinstall)

**Langkah-langkah:**

```bash
# 1. Clone atau masuk ke folder project
cd money-transfer

# 2. Jalankan semua service dengan Docker
docker-compose up -d

# 3. Tunggu ~10 detik sampai semua service siap

# 4. Test API
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 5000}'

# Expected response:
# {"transaction_id":"550e8400-e29b-41d4-a716-446655440000","status":"PENDING"}

# 5. Lihat logs
docker-compose logs -f

# 6. Stop service
docker-compose down
```

**Itu saja! Service sudah running di:**
- API: http://localhost:8080
- PostgreSQL: localhost:5432
- Redis: localhost:6379

---

### Option 2: Localhost macOS

**Prasyarat:**
- Go 1.22+
- PostgreSQL 12+
- Redis 6+

**Instalasi (jika belum ada):**

```bash
# Install Go
brew install go

# Install PostgreSQL
brew install postgresql@15
brew services start postgresql@15

# Install Redis
brew install redis
brew services start redis

# Verify
go version
psql --version
redis-cli ping  # Should return: PONG
```

**Jalankan Service:**

```bash
# 1. Masuk ke folder project
cd money-transfer

# 2. Download dependencies
go mod download

# 3. Setup environment
cp .env.example .env

# 4. Build project
make build

# 5. Terminal 1: Jalankan API Server
make run-api
# Output: API running on :8080

# 6. Terminal 2: Jalankan Background Worker
make run-worker
# Output: Worker started

# 7. Test API (Terminal 3)
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 5000}'
```

**Stop Service:**

```bash
# Stop PostgreSQL
brew services stop postgresql@15

# Stop Redis
brew services stop redis

# Stop API & Worker: Ctrl+C di masing-masing terminal
```

---

### Option 3: Localhost Windows

**Prasyarat:**
- Go 1.22+
- PostgreSQL 12+
- Redis 6+

**Instalasi (jika belum ada):**

```cmd
# 1. Install Go
# Download dari: https://golang.org/dl/
# Jalankan installer dan ikuti langkah-langkah

# 2. Install PostgreSQL
# Download dari: https://www.postgresql.org/download/windows/
# Jalankan installer
# Ingat password untuk user 'postgres'

# 3. Install Redis (pilih salah satu)
# Option A: WSL2 (Recommended)
wsl --install
# Kemudian di WSL terminal:
sudo apt-get update
sudo apt-get install redis-server
redis-server

# Option B: Memurai (Windows native)
# Download dari: https://www.memurai.com/
# Jalankan installer

# 4. Verify
go version
psql --version
redis-cli ping
```

**Jalankan Service:**

```cmd
# 1. Masuk ke folder project
cd money-transfer

# 2. Download dependencies
go mod download

# 3. Setup environment
copy .env.example .env

# 4. Build project
make build

# 5. Command Prompt 1: Jalankan API Server
make run-api
# Output: API running on :8080

# 6. Command Prompt 2: Jalankan Background Worker
make run-worker
# Output: Worker started

# 7. PowerShell/Command Prompt 3: Test API
curl -X POST http://localhost:8080/transfer ^
  -H "Content-Type: application/json" ^
  -d "{\"amount\": 5000}"
```

**Stop Service:**

```cmd
# Stop API & Worker: Ctrl+C di masing-masing terminal
# PostgreSQL & Redis: Berjalan sebagai service (bisa stop via Services app)
```

---

## 📝 Testing API

### Test 1: Transfer Berhasil

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 5000}'

# Response (202 Accepted):
# {
#   "transaction_id": "550e8400-e29b-41d4-a716-446655440000",
#   "status": "PENDING"
# }
```

### Test 2: Amount Invalid (Negatif)

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": -1000}'

# Response (400 Bad Request):
# {
#   "error": "invalid amount: must be greater than 0"
# }
```

### Test 3: Amount Invalid (Nol)

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 0}'

# Response (400 Bad Request):
# {
#   "error": "invalid amount: must be greater than 0"
# }
```

### Test 4: Saldo Tidak Cukup

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{"amount": 999999999}'

# Response (402 Payment Required):
# {
#   "error": "insufficient balance"
# }
```

### Test 5: Request Invalid (Kosong)

```bash
curl -X POST http://localhost:8080/transfer \
  -H "Content-Type: application/json" \
  -d '{}'

# Response (400 Bad Request):
# {
#   "error": "invalid request"
# }
```

---

## 🔍 Monitoring & Debugging

### Cek Status Database

```bash
# macOS/Linux
psql -U wells -d wells -c "SELECT * FROM merchants;"
psql -U wells -d wells -c "SELECT * FROM transactions ORDER BY created_at DESC LIMIT 5;"

# Windows (PowerShell)
psql -U postgres -d wells -c "SELECT * FROM merchants;"
psql -U postgres -d wells -c "SELECT * FROM transactions ORDER BY created_at DESC LIMIT 5;"
```

### Cek Redis Queue

```bash
# Lihat jumlah item di queue
redis-cli LLEN transfer_queue

# Lihat isi queue
redis-cli LRANGE transfer_queue 0 -1
```

### Lihat Logs Docker

```bash
# Semua service
docker-compose logs -f

# Hanya API
docker-compose logs -f api

# Hanya Worker
docker-compose logs -f worker

# Hanya Database
docker-compose logs -f postgres

# Hanya Redis
docker-compose logs -f redis
```

---

## 🐛 Troubleshooting

### Error: "connection refused" (Database)

**Solusi:**
```bash
# macOS
brew services start postgresql@15

# Windows
# Buka Services app dan start PostgreSQL service
```

### Error: "connection refused" (Redis)

**Solusi:**
```bash
# macOS
brew services start redis

# Windows (WSL)
redis-server

# Windows (Memurai)
# Buka Services app dan start Memurai service
```

### Error: "port 8080 already in use"

**Solusi:**
```bash
# Cari process yang menggunakan port 8080
lsof -i :8080  # macOS/Linux

# Kill process
kill -9 <PID>

# Atau ubah port di .env
POSTGRES_PORT=5433  # Ganti port
```

### Docker: "Cannot connect to Docker daemon"

**Solusi:**
```bash
# Pastikan Docker Desktop sudah running
# macOS: Buka Docker Desktop dari Applications
# Windows: Buka Docker Desktop dari Start Menu
```

### Docker: "Port already in use"

**Solusi:**
```bash
# Stop semua container
docker-compose down

# Atau gunakan port berbeda di docker-compose.yml
```

---

## 📊 Arsitektur

```
┌─────────────────────────────────────────────────────────────┐
│                    Client                                   │
│              (curl, Postman, dll)                           │
└─────────��──────────┬────────────────────────────────────────┘
                     │
                     │ POST /transfer
                     │ {"amount": 5000}
                     ▼
        ┌────────────────────────────┐
        │   API Server (Gin)         │
        │   Port: 8080               │
        │   - Validate request       │
        │   - Deduct balance         │
        │   - Create transaction     │
        │   - Enqueue to Redis       │
        └────────────┬───────────────┘
                     │
         ┌───────────┴───────────┐
         │                       │
         ▼                       ▼
    ┌─────────────┐      ┌──────────────┐
    │ PostgreSQL  │      │ Redis Queue  │
    │ Database    │      │ (transfer_   │
    │ - merchants │      │  queue)      │
    │ - trans.    │      └──────┬───────┘
    │   actions   │             │
    └─────────���───┘             │
                                ▼
                    ┌────────────────────────┐
                    │ Background Worker      │
                    │ - Dequeue from Redis   │
                    │ - Process transfer     │
                    │ - Update status        │
                    │ - Rollback if failed   │
                    └────────────────────────┘
```

---

## 📁 Project Structure

```
money-transfer/
├── cmd/
│   ├── api/main.go              # API Server
│   └── worker/main.go           # Background Worker
├── internal/
│   ├── db/                      # Database
│   ├── handler/                 # HTTP Handlers
│   ├── service/                 # Business Logic
│   ├── repository/              # Data Access
│   ├── redis/                   # Redis Client
│   ├── model/                   # Data Models
│   └── dto/                     # Data Transfer Objects
├── docker-compose.yml           # Docker Configuration
├── Dockerfile.api               # API Container
├── Dockerfile.worker            # Worker Container
├── .env.example                 # Environment Template
├── Makefile                     # Build Commands
├── go.mod                       # Go Dependencies
└── README.md                    # This file
```

---

## 🔧 Environment Variables

File `.env`:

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

---

## 📚 Fitur Utama

✅ **Concurrency-Safe**
- Row-level locking di PostgreSQL
- Prevent race conditions
- Serializable transactions

✅ **Asynchronous Processing**
- Redis message queue
- Background worker
- Non-blocking API

✅ **Automatic Rollback**
- Failed transfers restore balance
- Transaction status tracking

✅ **Auto-Migration**
- Database schema otomatis
- Idempotent migrations

---

## 🎯 Contoh Workflow

### 1. Request Transfer
```
Client → POST /transfer {"amount": 5000}
```

### 2. API Processing
```
- Validate amount
- Lock merchant row
- Check balance
- Deduct balance
- Create transaction (PENDING)
- Enqueue to Redis
- Return 202 Accepted
```

### 3. Worker Processing
```
- Dequeue from Redis
- Simulate payment (random delay)
- Simulate success/failure (80% success)
- Update transaction status
- If failed: restore balance
```

---

## 📞 Support

Untuk pertanyaan atau masalah:
1. Cek bagian **Troubleshooting** di atas
2. Lihat logs: `docker-compose logs -f`
3. Cek database: `psql -U wells -d wells -c "SELECT * FROM merchants;"`
4. Cek Redis: `redis-cli LLEN transfer_queue`

---

## 📄 License

MIT

---

**Status**: ✅ Ready to Use
**Version**: 1.0.0
**Last Updated**: 2024
