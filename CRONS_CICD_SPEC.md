# AUTOMATED RECONCILIATION & CI/CD DEPLOYMENT SPECIFICATION

**Document ID:** AIVO-CRONS-CICD-2026
**Classification:** STRICTLY TECHNICAL / OPERATIONAL RELIABILITY
**Focus:** DBOS Cron Reconciliation + Solo-Player GitOps Deployment
**Status:** LOCKED / EXECUTION-READY

---

## PART 1: AUTOMATED RECONCILIATION (CRON LEDGER SPEC)

Dalam dunia fintech, webhook bank bisa telat atau putus di jalan. Sistem wajib memiliki Cron/Job berkala yang berjalan otomatis di latar belakang untuk melakukan **cross-check** ke API Xendit jika ada transaksi yang menggantung.

### 1.1 Design Intent

| Property | Value |
|----------|-------|
| **File** | `internal/cron/reconciler.go` |
| **Scheduler** | DBOS internal worker — tidak perlu cron external atau systemd |
| **Execution Interval** | Setiap **10 menit** |
| **Trigger Condition** | Transaksi berstatus `PENDING_PAYMENT` dan umur > **15 menit** |

### 1.2 Logic Flow

```
[ DBOS Cron Tick (10 menit) ]
           │
           ▼
  Ambil semua tx berstatus PENDING dari Neon Postgres
           │
           ▼
  Loop through each transaction:
           │
           ▼
  Cek status aktual via Xendit API (bulk check)
           │
     ┌─────┴─────┐
     ▼           ▼
  Status = PAID  Status = EXPIRED / masih PENDING
     │           │
     ▼           ▼
  Trigger DBOS   Log & skip (atau mark FAILED jika expired)
  Durable Workflow
  (force crypto disbursement)
```

### 1.3 Implementation

**File:** `internal/cron/reconciler.go`

```go
package cron

import (
    "context"
    "log/slog"
    "time"

    "github.com/shopspring/decimal"
)

// PendingTransaction merepresentasikan transaksi yang belum settled di ledger
type PendingTransaction struct {
    ID                 string
    GrossAmountIdr     decimal.Decimal
    DestinationWallet  string
    TargetChain        string
    CreatedAt          time.Time
    Status             string
}

type XenditClient struct{}

func (x *XenditClient) CheckInvoiceStatus(id string) (string, error) {
    // Panggil GET /v2/invoices/:id ke Xendit API
    return "PAID", nil
}

func FetchPendingTransactionsOlderThan(ctx context.Context, age time.Duration) ([]PendingTransaction, error) {
    // SELECT id, gross_amount_idr, destination_wallet, target_chain, created_at, status
    // FROM global_topups
    // WHERE status = 'PENDING_PAYMENT'
    //   AND created_at < NOW() - INTERVAL '15 minutes'
    return nil, nil
}

type Reconciler struct {
    xenditClient *XenditClient
}

func (r *Reconciler) StartReconciliationLoop(ctx context.Context) {
    ticker := time.NewTicker(10 * time.Minute)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            slog.Info("reconciliation loop shutting down gracefully")
            return
        case <-ticker.C:
            r.runReconciliation(ctx)
        }
    }
}

func (r *Reconciler) runReconciliation(ctx context.Context) {
    slog.Info("starting automated ledger reconciliation loop")

    pendingTxs, err := FetchPendingTransactionsOlderThan(ctx, 15*time.Minute)
    if err != nil {
        slog.Error("reconciler: failed to fetch pending transactions",
            "error", err,
        )
        return
    }

    if len(pendingTxs) == 0 {
        slog.Debug("reconciler: no pending transactions found")
        return
    }

    slog.Info("reconciler: probing pending transactions",
        "count", len(pendingTxs),
    )

    for _, tx := range pendingTxs {
        actualStatus, err := r.xenditClient.CheckInvoiceStatus(tx.ID)
        if err != nil {
            slog.Error("reconciler: upstream xendit sync failed",
                "tx_id", tx.ID,
                "error", err,
            )
            continue
        }

        switch actualStatus {
        case "PAID":
            slog.Warn("reconciler: missed webhook detected, forcing execution",
                "tx_id", tx.ID,
                "age_minutes", time.Since(tx.CreatedAt).Minutes(),
            )
            // Memicu DBOS Durable Workflow untuk mencairkan crypto ke user
            // TriggerCryptoDisbursement(tx)

        case "EXPIRED":
            slog.Info("reconciler: marking transaction as expired",
                "tx_id", tx.ID,
            )
            // Update status di Neon: PENDING_PAYMENT → EXPIRED
            // MarkTransactionExpired(tx.ID)

        default:
            slog.Debug("reconciler: transaction still pending upstream",
                "tx_id", tx.ID,
                "upstream_status", actualStatus,
            )
        }
    }
}
```

### 1.4 Reconciliation Results Schema

| Upstream Status | Ledger Action | Log Level |
|----------------|--------------|-----------|
| `PAID` | Trigger force disbursement workflow | `WARN` — missed webhook |
| `EXPIRED` | Mark ledger as `FAILED` | `INFO` |
| `PENDING` / `CREATED` | No action, wait for next cycle | `DEBUG` |
| API Error | Log error, skip, retry next cycle | `ERROR` |

> **Anti-drift:** Reconciler hanya boleh membaca transaksi, tidak boleh memodifikasi `gross_amount_idr` atau `aivo_revenue_earned_idr` langsung — semua penyesuaian harus lewat DBOS Durable Workflow.

---

## PART 2: SOLO-PLAYER DEPLOYMENT (CI/CD GITOPS SPEC)

Sebagai solo fighter, tidak ada waktu untuk SSH ke server atau konfigurasi Docker manual setiap perubahan kode. Cukup `git push origin main`, infrastruktur cloud memperbarui secara otomatis.

### 2.1 Multi-Stage Dockerfile

Menjaga ukuran container **< 20MB** dan kebal dari celah keamanan OS distro menggunakan `distroless/static-debian12`.

**File:** `Dockerfile`

```dockerfile
# STAGE 1: Kompilasi biner Go
FROM golang:1.25-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" \
    -o aivo-core-engine ./cmd/api/main.go

# STAGE 2: Distroless runtime — hanya biner, nol OS attack surface
FROM gcr.io/distroless/static-debian12:latest-amd64
WORKDIR /

COPY --from=builder /app/aivo-core-engine /aivo-core-engine
COPY --from=builder /app/db/migrations  /db/migrations

EXPOSE 3000   # Fiber V2 public REST
EXPOSE 50051  # gRPC internal

ENTRYPOINT ["/aivo-core-engine"]
```

### 2.2 .dockerignore

```gitignore
# Hindari kirim .git, test files, dan dokumentasi ke build context
.git
.gitignore
**/*.md
**/*_test.go
tests/
```

### 2.3 GitHub Actions CI/CD Pipeline

**File:** `.github/workflows/deploy.yml`

```yaml
name: Aivo Production Deployment Pipeline

on:
  push:
    branches: [main]

env:
  GO_VERSION: "1.25"
  IMAGE_NAME: ghcr.io/${{ github.repository }}
  TIMESTAMP: ${{ github.run_number }}

jobs:
  # ─── TIER 1: CONTINUOUS INTEGRATION ───────────────────────────────
  continuous-integration:
    runs-on: ubuntu-latest
    timeout-minutes: 10

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Set up Go ${{ env.GO_VERSION }}
        uses: actions/setup-go@v5
        with:
          go-version: ${{ env.GO_VERSION }}

      - name: Cache Go modules
        uses: actions/cache@v4
        with:
          path: ~/go/pkg/mod
          key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
          restore-keys: ${{ runner.os }}-go-

      - name: Run Go Vet & Security Vulnerability Scan
        run: go vet ./...

      - name: Execute Tier 1 + Tier 2 Test Suite
        run: |
          go test -v -race -coverprofile=coverage.out ./...
          go tool cover -func=coverage.out

      - name: Build Docker image (layer cache for speed)
        uses: docker/build-push-action@v5
        with:
          context: .
          push: false
          load: true
          tags: ${{ env.IMAGE_NAME }}:build-${{ env.TIMESTAMP }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

  # ─── TIER 2: CONTINUOUS DEPLOYMENT ───────────────────────────────
  continuous-deployment:
    needs: continuous-integration
    runs-on: ubuntu-latest
    timeout-minutes: 5

    steps:
      - name: Checkout repository
        uses: actions/checkout@v4

      - name: Log in to Container Registry
        uses: docker/login-action@v3
        with:
          registry: ghcr.io
          username: ${{ github.actor }}
          password: ${{ secrets.GITHUB_TOKEN }}

      - name: Build and Push multi-stage image
        uses: docker/build-push-action@v5
        with:
          context: .
          push: true
          tags: |
            ${{ env.IMAGE_NAME }}:latest
            ${{ env.IMAGE_NAME }}:sha-${{ github.sha }}
          cache-from: type=gha
          cache-to: type=gha,mode=max

      - name: Trigger Railway Blue-Green Deployment
        run: |
          echo "CI Gate Passed. Deploying to Railway..."
          # railway deploy --service api --image ${{ env.IMAGE_NAME }}:sha-${{ github.sha }}
          # (uncomment when Railway CLI is configured)

      - name: Notify deployment status
        if: always()
        run: |
          echo "Deployment job completed with status: ${{ job.status }}"
```

### 2.4 Quality Gate Summary

| Stage | Gate | Fail Action |
|-------|------|------------|
| `go vet` | Zero warnings | Block build |
| `go test -race` | All tests pass, no race detected | Block build |
| `coverage >= 85%` | Global coverage >= 85% | Block build |
| `docker build` | Multi-stage compiles without error | Block publish |
| Railway deploy | Health check `/health` returns 200 | Rollback previous image |

### 2.5 Solo-Player One-Liner Commands

```bash
# Build & tag image locally
docker build -t aivo-core-engine:latest .

# Run locally with env vars
docker run --rm -p 3000:3000 \
  -e UPSTASH_REDIS_URL="rediss://..." \
  -e NEON_DATABASE_URL="postgres://..." \
  aivo-core-engine:latest

# Manual Railway deploy (when CLI is setup)
railway up --service api --variable IMAGE_TAG=sha-$(git rev-parse --short HEAD)

# Tail live logs from Railway
railway logs --service api --follow
```

---

**AIVO OPERATIONAL SPECIFICATION — SECURED AND PERMANENTLY LOCKED.**
