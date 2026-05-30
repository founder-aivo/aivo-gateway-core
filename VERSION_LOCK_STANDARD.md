# IMMUTABLE VERSION LOCK STANDARD

**Document ID:** AIVO-VERSION-LOCK-2026
**Classification:** STRICTLY TECHNICAL / PRODUCTION ENFORCEMENT
**Status:** LOCKED / ZERO-DRIFT IMMUTABLE

---

## PART 1: GO TOOLCHAIN & DEPENDENCY LOCKS

### 1.1 Go Version Constraint

```
go >= 1.25.0
toolchain go1.25.10
```

Go 1.25+ wajib digunakan. Toolchain directive harus match persis. **Tidak ada downgrade** tanpa persetujuan founder.

### 1.2 Core Dependency Locks

| Package | Version | Purpose |
|---------|---------|---------|
| `github.com/gofiber/fiber/v2` | `v2.52.13` | HTTP Web Framework |
| `github.com/jackc/pgx/v5` | `v5.9.1` | PostgreSQL driver & connection pool |
| `github.com/shopspring/decimal` | `v1.4.0` | Arbitrary-precision financial math |
| `github.com/go-playground/validator/v10` | `v10.22.0` | Request validation & custom rules |
| `github.com/getsentry/sentry-go` | `v0.46.2` | Error tracking & panic capture |
| `github.com/redis/go-redis/v9` | `v9.7.0` | Upstash Redis TLS client |
| `github.com/google/uuid` | `v1.6.0` | UUID generation for transactions |
| `google.golang.org/grpc` | (auto-resolved) | gRPC for internal RPC calls |

### 1.3 go.mod Required Format

```go
module github.com/aivo/gateway

go 1.25.0

toolchain go1.25.10

require (
    github.com/dbos-inc/dbos-transact-golang v0.15.0
    github.com/getsentry/sentry-go         v0.46.2
    github.com/go-playground/validator/v10 v10.22.0
    github.com/gofiber/fiber/v2           v2.52.13
    github.com/google/uuid                v1.6.0
    github.com/jackc/pgx/v5              v5.9.1
    github.com/redis/go-redis/v9          v9.7.0
    github.com/shopspring/decimal         v1.4.0
)
```

> **Catatan:** DBOS SDK (`github.com/dbos-inc/dbos-transact-golang` v0.15.0) adalah **core Phase 1** — durable execution untuk exactly-once financial workflow. Module path: `github.com/dbos-inc/dbos-transact-golang` (bukan `dbos-sdk-go`). pgx/v5 locked di `v5.9.1`. x402 SDK ditambahkan di Phase 3 (B2B widget monetization).

---

## PART 2: FRONTEND STACK LOCKS (swap.aivo.sh)

| Package | Version | Purpose |
|---------|---------|---------|
| Node.js | `>= 20 LTS` | Runtime |
| Vite | `>= 5.x` | Build tool & HMR |
| Preact | `>= 10.x` | Lightweight React alternative |
| Tailwind CSS | `>= 3.x` | Utility-first styling |

| Package | Version | Purpose |
|---------|---------|---------|
| Node.js | `>= 20 LTS` | Runtime |
| Vite | `>= 5.x` | Build tool & HMR |
| Preact | `>= 10.x` | Lightweight React alternative |
| Tailwind CSS | `>= 3.x` | Utility-first styling |

---

## PART 3: BLOCKED / PROHIBITED VERSIONS

| Package | Blocked Reason |
|---------|---------------|
| `float32` / `float64` for financials | Rounding errors in money calculations |
| `fmt.Sprintf` for SQL query construction | SQL injection vulnerability |
| `any` in TypeScript | Type safety violation |
| `net/http.DefaultClient` in hot paths | No timeout control, resource leak risk |

---

## PART 4: VERSION UPDATE PROTOCOL

1. **Dependency bump** hanya boleh dilakukan di branch feature terpisah
2. **Integration test wajib run** sebelum merge (`go test -v -race ./...`)
3. **Coverage threshold** tidak boleh turun dari 85%
4. **Changelog wajib update** setiap perubahan versi dependensi

---

> **ENFORCEMENT:** Versi yang tidak tercantum dalam dokumen ini TIDAK diperbolehkan digunakan dalam basis kode produksi PT AIVO Global Technology. Pelanggaran terhadap list ini akan ditolak oleh CI/CD gate pipeline.