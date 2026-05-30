# GLOBAL TECHNICAL SYSTEM SPECIFICATION (SPEC-FINAL)

**Document ID:** AIVO-SPEC-2026-FINAL
**Classification:** STRICTLY CONFIDENTIAL / INFRASTRUCTURE MATRIX
**Target Architecture:** Solo-Engineered Cloud Topology & Bare-Metal Nodes
**Status:** LOCKED / VERIFIED COMPLIANT

---

## PART 1: COMPUTATIONAL INFRASTRUCTURE & BACKEND SPEC

Mesin utama dikonsolidasikan sebagai performa tinggi, **single-container resource optimization model** untuk mempermudah pemeliharaan oleh satu orang operator (solo-player operational efficiency).

### 1.1 Backend Runtime Architecture

| Component | Technology | Configuration |
|-----------|------------|---------------|
| **Engine Core** | Go 1.25+ | — |
| **HTTP Web Framework** | Fiber V2 (`github.com/gofiber/fiber/v2`) | Prefetch & Body Cache enabled; Concurrency limit = physical CPU cores; Max Request Body: **2MB** hard-limit |
| **Durable Execution SDK** | DBOS Go SDK (`github.com/dbos-inc/dbos-transact-golang`) v0.15.0 | State tracking linked to Neon transactional layers; Eliminates external job-queues (Redis/RabbitMQ) for financial states |
| **Database Driver** | pgx/v5 Connection Pool (`github.com/jackc/pgx/v5/pgxpool`) | `conn_max_idle_time=15m`, `conn_max_lifetime=1h` |
| **Data Validation** | `go-playground/validator/v10` | Custom EVM/Solana wallet format rules |

### 1.2 Company Legal Profile (Immutable)

| Field | Value |
|-------|-------|
| **Nama Perseroan Perorangan** | AIVO GLOBAL TECHNOLOGY |
| **Nama Pendiri** | REJA PUTRA PERDANA |
| **Alamat** | Kp Cirengit, RT 001, RW 001, Mekargalih, Tarogong Kidul, Kabupaten Garut, Jawa Barat 44151 |
| **NIK / NPWP** | 3205371202870003 |
| **Modal Usaha** | Rp5.000.000 |

---

## PART 2: STORAGE TIER & DATA SCHEMA SPECIFICATION

Penyimpanan dipisahkan secara radikal antara lapisan persistent database (Neon) dan lapisan fast caching / volatile rate-limiting (Upstash).

```
                            +----------------------------------+
                            |     CORE RUNTIME ENGINE (Go)     |
                            +----------------+-----------------+
                                             │
                     ┌───────────────────────┴───────────────────────┐
                     ▼ (Transactional Storage)                       ▼ (Volatile Cache & Anti-Spam)
       [ NEON SERVERLESS POSTGRES ]                     [ UPSTASH SERVERLESS REDIS ]
       - Organizations (multi-tenant)                   - Multi-Tenant Rate Limits (IP/Wallet)
       - Global Ledger Transactions                      - Live Transaction Status Strings
       - Corporate Legal Profile                         - Session Key Tokens (TTL Expiring)
       - Registered Bank Accounts                        - x402 Payment State Tracking
```

### 2.1 Storage Specifications

| Layer | Provider | Details |
|-------|----------|---------|
| **Persistent Database — Source of Truth** | Neon Serverless Postgres | Auto-scaling connection handling, scales to zero on idle; Connection routing strictly over `sslmode=verify-full` |
| **Caching & Rate-Limiting Layer** | Upstash Serverless Redis | Network protocol: **Native Redis over TLS** (`rediss://`); Handles API rate-limits, short-lived session cookies, realtime status syncs |

---

## PART 3: NETWORKING, SUBDOMAINS, & INTER-SERVICE gRPC

Semua subdomain dipetakan ke target infrastruktur spesifik mereka menggunakan pemisahan fungsional (Separation of Concerns).

### 3.1 Subdomain Distribution Matrix

| Subdomain | Tech Stack Deployment | Target Functionality |
|-----------|----------------------|---------------------|
| `aivo.sh` | Next.js (Static Export) | Landing Page & SEO Front |
| `about.aivo.sh` | Next.js (Static Export) | Bank Auditor Compliance Page |
| `docs.aivo.sh` | Markdown / Static HTML | API Specs & Widget SDK Guides |
| `app.aivo.sh` | Next.js + Better-Auth | B2B Dev Dashboard & Widget Config |
| `swap.aivo.sh` | Vite + Preact + Tailwind | B2C Direct Fiat-to-Crypto Swap (Jupiter Auto-Routing) |
| `investor.aivo.sh` | Next.js + Recharts | Whitelisted Financial Stats |
| `admin.aivo.sh` | Next.js + WebAuthn MFA | Internal Ops Sovereign Console |
| `api.aivo.sh` | Go 1.25 + Fiber V2 + DBOS | Core API Engine — REST, x402 V2, Jupiter Routing, Xendit Webhook |

### 3.2 Internal RPC Connection Spec

| Property | Value |
|----------|-------|
| Protocol | gRPC over HTTP/2 |
| Port Target | Private Local VPC Port `:50051` |
| Security | Firewall ingress rules set to **strict drop** on all non-internal cluster subnets |

---

## PART 4: WEB3 NODES & BLOCKCHAIN INTEGRATION SPEC

Infrastruktur penandatanganan dan penyiaran transaksi menuju decentralized ledger menggunakan **Jupiter Auto-Swap Routing Engine** untuk Solana dan native go-ethereum untuk Base L2.

### 4.1 Blockchain Integration Stack

| Network | Client Engine | Integration |
|---------|--------------|-------------|
| **Solana** | Jupiter API v6 (`quote-api.jup.ag/v6`) | Auto-token swap routing via USDC liquidity anchor |
| **Base L2 (EVM)** | `go-ethereum` (geth) | Validation Cloud RPC Nodes |

### 4.2 Hot-Wallet Execution Model

- **Atomic cryptographic execution.** Private keys accessed strictly via secure server-side environment structures injected at container runtime using **encrypted memory bounds**.
- **x402 V2 Protocol:** HTTP 402 Payment Required digunakan sebagai penanda autonomous billing untuk AI agent machine-to-machine interactions.
- **Latency SLO Bound:** Ultra-low-latency bare-metal fiber optic nodes; p95 on-chain broadcast latency **<= 45ms**.

---

## PART 5: OBSERVABILITY & TELEMETRY PROFILE

Sistem menggunakan skema observabilitas tanpa server (serverless observability matrix) untuk menangkap data anomali secara real-time.

### 5.1 Error Trapping System

**Sentry Go SDK** — Automatic capture of:
- Runtime panic states
- Memory leak anomalies
- Critical external banking API connection timeouts

### 5.2 Telemetry & Structured Logs Ingestion

**Axiom Pipeline** — Core engine outputs structured telemetry directly via Go native `log/slog` library format.

**Log Egress Data Format:**

```json
{
  "time": "2026-05-29T12:33:09Z",
  "level": "INFO",
  "provider": "jupiter_api",
  "method": "get_quote",
  "latency_ms": 12,
  "input_mint": "EPjFWdd5AufqSSqeM2qN1xzybap18G0wpgzBFz34UQyp",
  "output_mint": "JUPyiwrYJFskUPiHa7h8R2ySc2FCB9Cak9L6WKfXdKr9"
}
```

---

## PART 6: FINANCIAL MATH & REVENUE MONETIZATION PROFILE

AIVO mengunci formula pemotongan laba platform dinamis secara otomatis di tingkat pemrosesan logika gateway.

### 6.1 Math Engine Constraints

> **Mandatory:** `shopspring/decimal` (Arbitrary-precision fixed-point arithmetic)
>
> Usage of `float32` / `float64` for asset balance modifiers is **strictly prohibited**.

### 6.2 Dynamic Fee Configuration (Three-Tier)

| Route | Subdomain | KYC Status | Fee Rate | Applied To |
|-------|-----------|-----------|----------|-----------|
| **Non-KYC** | `swap.aivo.sh` + Tier Free | UNVERIFIED | **2.0%** | Gross incoming fiat before crypto conversion |
| **KYC Personal** | `app.aivo.sh` | APPROVED + PERSONAL | **1.5%** | Gross incoming fiat before crypto conversion |
| **KYC Corporate** | `app.aivo.sh` | APPROVED + INSTITUTION | **1.0%** | Gross incoming fiat before crypto conversion |

### 6.3 Transaction Limits

| Route | Payment Method | Min | Max |
|-------|---------------|-----|-----|
| Retail Non-KYC | QRIS | Rp 10.000 | Rp 5.000.000 (Xendit QRIS Hard Cap) |
| B2B App | QRIS | Rp 10.000 | Rp 5.000.000 |
| B2B App | Virtual Account | Rp 10.000 | Rp 5.000.000.000 |

---

## PART 7: RUNTIME ENVIRONMENT INJECTION

All runtime secrets are injected exclusively via environment variables at container startup. No hardcoded credentials, no `.env` commits, no runtime secret rotation without container restart.

| Variable | Purpose | Example |
|----------|---------|---------|
| `SENTRY_DSN` | Sentry error tracking | `https://abc@def.ingest.sentry.io/...` |
| `APP_ENV` | Deployment environment | `production`, `staging` |
| `UPSTASH_REDIS_URL` | Redis connection string | `rediss://abc@xyz.upstash.io:6379` |
| `NEON_DATABASE_URL` | Postgres connection string | `postgres://user:pass@xyz.neon.tech/db?sslmode=verify-full` |
| `VALIDATION_CLOUD_API_KEY` | RPC node authentication | `valcloud_live_...` |
| `XENDIT_SECRET_KEY` | Payment webhook signing | `xendit_live_...` |
| `XENDIT_WEBHOOK_SECRET` | Webhook signature verification | `sha256=...` |

---

## PART 8: AUTHORIZED KBLI CODES (5 KBLI Sah)

| KBLI Code | Description |
|-----------|-------------|
| **62014** | Aktivitas Pengembangan Teknologi Blockchain |
| **72102** | Penelitian Dan Pengembangan Teknologi Dan Rekayasa |
| **63122** | Portal Web Dan/Atau Platform Digital Dengan Tujuan Komersial |
| **58200** | Penerbitan Piranti Lunak (Software) |
| **62015** | Aktivitas Pemrograman Berbasis Kecerdasan Artifisial |

---

> **IMMUTABLE ENFORCEMENT DIRECTIVE:** This technical specification sets the absolute architectural constraints of the project workspace. Any software deployment block, infrastructure setup routine, or automated code injection pipeline **MUST** match these exact technologies, limits, ports, and logic packages. Codebase integrity checks will fail automatically upon drift. All configuration states are **LOCKED**.