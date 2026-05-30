# AIVO Gateway — DBOS Worker Architecture Design

**Document ID:** AIVO-DESIGN-DBOS-WORKER-2026
**Created:** 2026-05-30
**Approved:** 2026-05-30
**Classification:** STRICTLY CONFIDENTIAL
**Goal:** Production-grade disbursement engine scaled for MoonPay Southeast Asia vision

---

## Context

AIVO Phase 1 Core Infra sedang dibangun di `aivo-gateway-core`. Arsitektur awal plan adalah embedded DBOS runtime di dalam API process. Setelah analisis DBOS repo, arsitektur dedicated worker process dengan DBOS native queue dipilih untuk production scale MoonPay Southeast Asia.

Arsitektur ini menggantikan design lama di `2026-05-29-phase-1-core-infra.md`.

---

## Architecture Overview

```
Railway
  ┌─────────────────────────────────────────────────────────────┐
  │  Railway auto-scale (CPU/memory, queue depth metric) │
  │                                                             │
  │  ┌──────────────────┐        ┌───────────────────────────┐  │
  │  │ API Service     │        │   Worker Service          │  │
  │  │                  │        │                           │  │
  │  │  Fiber HTTP      │─queue──▶│  dbos.Launch()            │  │
  │  │  (accept req)    │  DBOS  │  MaxWorkflowConcurrency:5│  │
  │  │                  │ queue │  (disbursement)           │  │
  │  │                  │        │                           │  │
  │  │  + REST admin    │        │  + REST admin             │  │
  │  │    (ops API)     │        │    (workflow ops)         │  │
  │  └──────────────────┘        └───────────┬─────────────────┘  │
  │ │                   │
  └──────────────────────────────────────────┼─────────────────┘
 │
 ┌──────────────────────────────────┼──────────────────┐
          ▼                                  ▼ ▼
    ┌───────────────┐              ┌────────────────┐    ┌──────────────┐
    │ Neon Postgres │              │ Upstash Redis  │    │ Xendit API  │
    │ (auto-scale) │              │ (auto-scale)  │    │ (payment)   │
    └───────────────┘              └────────────────┘    └──────────────┘
                                              │
                                  ┌───────────┴───────────┐
                                  ▼                       ▼
                           ┌──────────────┐      ┌──────────────┐
                           │ Jupiter API  │      │ RPC Client  │
                           │ (swap route) │      │ (broadcast) │
                           └──────────────┘      └──────────────┘
```

---

## Decisions — Final

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Workflow trigger | DBOS native queue (`dbos.NewWorkflowQueue`) | Dedup, retry, backpressure built-in. High volume SEA burst support |
| Worker concurrency | 5 per worker instance | Balance Jupiter rate limit + DB conn pool (20 conns ÷ 5 = 4 workers max) |
| Monitoring / ops | Bundled CLI + REST admin API | Dev debugging via CLI + ops dashboard via REST |
| Jupiter token | Phase 1: USDC only | Faster to ship, Circle regulatory clarity, 80%+ SEA demand |

---

## Components

### 1. API Service (`cmd/api`)

**Responsibility:** Accept HTTP requests, validate, create invoices, enqueue workflows.

- Fiber V2 HTTP gateway
- Rate limiting via Upstash Redis (3 req/hour per IP)
- API key auth for B2B endpoints
- Enqueues workflow via `dbos.EnqueueWorkflow()` — **no direct DBOS call coupling**
- REST admin API for ops (queue depth, health)

**Auto-scale:** Railway HPA, 1-10 replicas

**Endpoints:**
- `POST /v1/onramp/initiate` — B2B onramp
- `POST /api/v1/swap/execute` — B2C swap
- `POST /v1/callbacks/xendit` — Xendit webhook
- `GET /health` — liveness probe
- `GET /admin/queue-depth` — queue depth (auto-scale trigger metric)
- `GET /admin/workflows` — list workflows

### 2. Worker Service (`cmd/worker`)

**Responsibility:** Process disbursement workflows durably.

- Calls `dbos.Launch()` — starts DBOS polling goroutine
- `MaxWorkflowConcurrency: 5` per instance
- Reads from DBOS queue, executes `ExecuteCryptoDisbursementWorkflow`
- Connects to Jupiter API for swap routing
- Broadcasts on-chain via Validation Cloud RPC
- REST admin API for ops (cancel, resume, workflow details)

**Auto-scale:** Railway HPA, 1-10 replicas. DBOS uses Postgres row-level locking — multiple workers safely poll same queue, Postgres auto-assigns one workflow per worker.

**Concurrency guarantee:** No double execution. DBOS workflow ID = idempotency key. Postgres row lock prevents race conditions.

### 3. Neon Postgres

**Responsibility:** Shared state and workflow queue.

- DBOS system tables (created by `dbos migrate`)
- `global_topups` table (transaction ledger)
- `global_ledger_transactions` table (Phase 1)
- DBOS workflow checkpoint and queue state
- Row-level locking for worker concurrency

**Auto-scale:** Neon built-in compute auto-scaling, transparent to app.

### 4. Upstash Redis

**Responsibility:** Live transaction status cache, rate limiting.

- `live_tx_status:{tx_id}` — real-time status for API responses
- `ratelimit:ip:{ip}` — anti-spam rate limit counters

**Auto-scale:** Upstash built-in, no configuration needed.

---

## Workflow Trigger Mechanism

API enqueues via DBOS native queue pattern:

```
Xendit webhook callback received
  │
  ▼
API marks transaction PAID in global_topups
  │
  ▼
dbos.EnqueueWorkflow(ctx, queue, txID, wallet, netAmountIdr)
  │
  ▼
DBOS writes to Postgres queue table (durable, transactional)
  │
  ▼
Worker(s) poll Postgres via dbos.Launch()
  │
  ▼
DBOS assigns workflow to one worker (row-level lock)
  │
  ▼
ExecuteCryptoDisbursementWorkflow executes 4 steps:
  Step 1: Mark PAID in global_topups
  Step 2: Get Jupiter quote (USDC/SOL or USDC/Base)
  Step 3: Broadcast on-chain
  Step 4: Mark ON_CHAIN_EMITTED + update Redis live_tx_status
  │
  ▼
Result in Postgres → API reads for status
```

**Why DBOS native queue over direct Postgres write:**
- Deduplication: same workflow ID = skip, not duplicate
- Retry with backoff: failed workflows auto-retry
- Dead letter: max retry exceeded → separate dead letter queue
- Priority: can assign priority to urgent disbursements
- No manual lock management needed

---

## Token Routing — Phase 1

### Phase 1 (MVP): USDC Only

| Token | Source Chain | Target Chain | Jupiter Route |
|-------|-------------|--------------|---------------|
| USDC | Solana | Solana | USDC → SOL (swap for liquidity) |
| USDC | Solana | Base | USDC → USDbC (bridge) |
| USDC | Base | Base | USDbC direct |

**Phase 2 (3-6 months):** + USDT, + SOL, + IDR-pegged stablecoin

---

## Worker Concurrency & Scaling Strategy

```go
dbos.Launch(dbosCtx, dbos.Config{
    MaxWorkflowConcurrency: 5,  // per worker instance
})
```

| Queue Depth | Workers | Concurrency | Total Throughput |
|------------|---------|-------------|-----------------|
| 0-5 | 2 | 3 | 6 concurrent |
| 6-20 | 5 | 5 | 25 concurrent |
| 21+ | 10 | 5 | 50 concurrent |

**Scaling cascade:**
```
Queue depth metric → Railway HPA → scale workers
Jupiter rate limit → capped at 5 × N workers
DB conn pool (20) → max ~4 workers simultaneously active
```

---

## Graceful Shutdown & Scale Down

### Worker Graceful Shutdown

```go
// cmd/worker/main.go
func main() {
    dbosCtx, _ := dbos.NewDBOSContext(ctx, dbos.Config{
        DatabaseURL: os.Getenv("DATABASE_URL"),
        AppName:     "aivo-worker",
    })

    queue := dbos.NewWorkflowQueue(dbosCtx, "disbursement", 5)
    dbos.RegisterQueueConsumer(dbosCtx, queue, ExecuteCryptoDisbursementWorkflow)
    go dbos.Launch(dbosCtx)

    sigCh := make(chan os.Signal, 1)
    signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
    <-sigCh

    slog.Info("worker: graceful shutdown initiating")
    dbos.Shutdown(dbosCtx, 5*time.Minute)
    slog.Info("worker: shutdown complete")
}
```

**Scale Down Flow:**
1. Railway sends SIGTERM to worker pod
2. Worker stops accepting new jobs
3. Worker waits for current workflows to finish (max 5 min)
4. DBOS releases row locks after heartbeat timeout
5. Orphaned workflows auto-requeue
6. Other workers resume from last checkpoint

**No data loss:** All state in Postgres. Crash = resume from checkpoint.

---

## Auto-Scale Triggers

| Layer | Scale Up | Scale Down |
|-------|---------|-----------|
| **API** | CPU > 70% for 2 min | CPU < 30% for 5 min |
| **Worker** | Queue depth > 5 for 1 min | No pending workflows for 10 min |
| **Neon Postgres** | Built-in compute auto-scale | Built-in scale down |
| **Upstash Redis** | Built-in auto-scale | Built-in scale down |

---

## Ops & Monitoring

### Bundled CLI in Worker Container

```dockerfile
RUN go install github.com/dbos-inc/dbos-transact-golang/cmd/dbos@latest
```

```bash
kubectl exec -it worker-pod -- dbos workflow list --status=FAILED
kubectl exec -it worker-pod -- dbos workflow get wf-xxx
kubectl exec -it worker-pod -- dbos workflow cancel wf-xxx
```

### REST Admin API

Both API and Worker expose internal admin routes (no public exposure):

```
GET  /admin/workflows              — list workflows (filterable)
GET  /admin/workflows/:id           — workflow detail + steps
POST /admin/workflows/:id/cancel   — cancel workflow
POST /admin/workflows/:id/resume   — resume failed workflow
GET  /admin/queue-depth           — pending workflow count (auto-scale metric)
GET  /admin/health                — component health
```

**Security:** Admin routes on internal network only. Protected by network policy or VPN.

---

## Deployment

### Railway Services

```bash
railway service create --name api
railway service create --name worker
railway scale --replicas 1-10 --service worker
```

### Environment Variables

| Variable | API | Worker | Notes |
|----------|-----|--------|-------|
| `DATABASE_URL` | ✅ | ✅ | Neon Postgres connection string |
| `UPSTASH_REDIS_URL` | ✅ | ❌ | Redis for rate limit (API only) |
| `XENDIT_SECRET_KEY` | ✅ | ❌ | Invoice creation (API only) |
| `SENTRY_DSN` | ✅ | ✅ | Error monitoring both |
| `JUPITER_RPC_ENDPOINT` | ❌ | ✅ | Swap routing (worker only) |
| `VALIDATION_RPC_URL` | ❌ | ✅ | On-chain broadcast (worker only) |

---

## File Structure

```
aivo-gateway-core/
├── cmd/
│   ├── api/
│   │   └── main.go              # Fiber HTTP server + REST admin
│   └── worker/
│       └── main.go              # dbos.Launch() + REST admin
├── internal/
│   ├── workflow/
│   │   └── disbursement.go      # ExecuteCryptoDisbursementWorkflow
│   ├── service/
│   │   ├── xendit.go            # Invoice generation
│   │   └── jupiter.go           # Jupiter swap routing (USDC only Phase 1)
│   ├── web3/
│   │   ├── x402_gateway.go      # HTTP 402 handler
│   │   └── rpc_client.go        # Validation Cloud RPC
│   ├── cron/
│   │   └── reconciliation.go    # DBOS scheduled 10min sync
│   └── ... (existing)
├── db/
│   └── migrations/
│       └── 000001_init_schema.up.sql
├── Dockerfile.api               # Multi-stage build for API
├── Dockerfile.worker           # Multi-stage build for worker
├── Makefile                    # dev/test/migrate shortcuts
└── railway.toml                # Railway service definitions
```

---

## Security Considerations

1. **Worker isolation:** No public HTTP endpoint, only Postgres + outbound Jupiter/RPC
2. **API key protection:** Xendit keys only in API service, not worker
3. **Workflow idempotency:** DBOS workflow ID prevents double execution
4. **Rate limiting:** 3 req/hour per IP on public endpoints, 429 on breach
5. **Admin routes:** Internal network only, no public exposure

---

## Verification Checklist

After implementation:
- [ ] API starts without `dbos.Launch()`
- [ ] Worker starts with `dbos.Launch()` and polls Postgres
- [ ] `dbos.EnqueueWorkflow()` enqueues from API
- [ ] Worker picks up workflow and executes all 4 steps
- [ ] Redis `live_tx_status:{tx_id}` updated correctly
- [ ] Worker graceful shutdown completes within 5 minutes
- [ ] Railway auto-scale up when queue depth > 5
- [ ] Railway auto-scale down when no pending workflows
- [ ] Worker crash → DBOS re-queues workflow automatically
- [ ] REST admin API returns queue depth
- [ ] All tests pass: `go test -v -race ./...`
- [ ] Coverage ≥ 85%

---

**Spec approved:** 2026-05-30
**Next:** Invoke writing-plans skill for implementation plan