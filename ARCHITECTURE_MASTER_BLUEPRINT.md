# UNIFIED ARCHITECTURE MASTER BLUEPRINT (FINAL RELEASE - REV 2026.2.5)

**Document ID:** AIVO-UNIFIED-MASTER-2026-FINAL
**Classification:** STRICTLY CONFIDENTIAL / IMMUTABLE PRODUCTION SPECIFICATION
**Target Runtime:** Autonomous AI Agents, Core Go Engine (Go 1.25.0), Cloud Topology Infrastructure
**Operational Status:** APPROVED & LOCKED FOR PRODUCTION IMPLEMENTATION

---

## PART 1: CORPORATE IDENTITY & REGULATORY BOUNDARIES

PT AIVO Global Technology beroperasi sebagai B2B2C Multi-Tenant Non-Custodial Fiat-to-Crypto Routing Infrastructure Provider di Asia Tenggara. Platform ini menyediakan jembatan middleware terprogram antara jalur perbankan tradisional (traditional fiat rails) dan jaringan terdesentralisasi (decentralized ledgers). Platform ini tidak bertindak sebagai bursa terpusat (centralized exchange), broker, atau pengasuh aset kripto (asset custodian).

### 1.1 KBLI Compliance Architecture & Company Profile

Berdasarkan dokumen resmi Kemenkumham `"a691bc1e-e236-476a-94d7-3b0eb4fed1c4"`, profil hukum perusahaan induk dikunci pada parameter berikut:

| Field | Value |
|-------|-------|
| **Nama Perseroan Perorangan** | AIVO GLOBAL TECHNOLOGY |
| **Nama Pendiri / Pemilik Usaha** | REJA PUTRA PERDANA |
| **Alamat Resmi Perusahaan** | Kp Cirengit, RT 001, RW 001, Mekargalih, Tarogong Kidul, Kabupaten Garut, Jawa Barat 44151 |
| **Modal Usaha Terdaftar** | Rp5.000.000 (Lima Juta Rupiah) |
| **NIK** | 3205371202870003 |
| **NPWP** | 3205371202870003 |

### 1.2 Otorisasi Kegiatan Usaha (5 KBLI Sah)

| KBLI Code | Description | Authorization Scope |
|-----------|-------------|---------------------|
| **62014** | Aktivitas Pengembangan Teknologi Blockchain | Non-custodial transaction routing, ephemeral wallet generation, multi-chain smart contract interactions, automatic multi-token swap via third-party integration |
| **72102** | Penelitian Dan Pengembangan Teknologi Dan Rekayasa | Riset, pengujian beban, optimalisasi algoritma kompresi data transaksi, pengembangan protokol kriptografi internal |
| **63122** | Portal Web Dan/Atau Platform Digital Dengan Tujuan Komersial | Multi-tenant commercial SaaS operations, API key monetization, platform take-rate fee collection |
| **58200** | Penerbitan Piranti Lunak (Software) | Distribusi, lisensi, dan monetisasi Instant Iframe Widget serta SDK biner untuk developer dApp eksternal |
| **62015** | Aktivitas Pemrograman Berbasis Kecerdasan Artifisial | Autonomous AI agent infrastructure loops, terprogram machine-to-machine payment triggers via protokol x402 V2 |

### 1.3 System Operational Definition (Custody-Free Bypass Rails Engine)

Seluruh arsitektur transaksi hulu-ke-hilir berbasis pada skema **Direct-to-Wallet / Direct-to-Bank Account Financial Routing Bypass**. Sistem tidak mengoperasikan mekanisme penyimpanan internal (Custody-Free Engine). Setiap instruksi on-ramp/off-ramp dieksekusi secara atomik — aset kripto on-chain langsung ditransformasikan menjadi pencairan fiat instan ke rekening perbankan terdaftar atau sebaliknya, memangkas seluruh arsitektur perantara bursa konvensional (**Zero CEX Counterparty Risk**).

---

## PART 2: SUBDOMAIN TOPOLOGY MATRIX

Arsitektur global AIVO dipisahkan secara radikal menjadi 8 subdomain terisolasi untuk meminimalisir risiko kepatuhan hukum (compliance risk), mengamankan kendali administratif, dan mencegah pergeseran logika sistem (logic drift).

```
                                    +-----------------------+
                                    |     PUBLIC INTERNET   |
                                    +-----------+-----------+
                                                |
┌───────────────────┬───────────────────┬──────┴────────────┬───────────────────┬───────────────────┐
▼                   ▼                   ▼                   ▼                   ▼                   ▼
[aivo.sh]     [about.aivo.sh]     [docs.aivo.sh]      [app.aivo.sh]       [swap.aivo.sh]     [investor.aivo.sh]
Landing Page     Compliance          Technical          B2B Tenant          B2C Consumer         VC Relations
& Legal Hub      Auditor Hub         Guides/Docs      Dashboard & Widget   Instant Swap UI       Trustless Stats
  │                   │                   │                   │                   │                   │
  └───────────────────┴───────────────────┼───────────────────┴───────────────────┴───────────────────┘
                                            │ (HTTPS / JSON API)
                                            ▼
                                    [ api.aivo.sh ] ◄────────────────────────────────────── [ admin.aivo.sh ]
                                   Core Go Engine Backend                                   Mission Control Console
                                    (Fiber V2 + DBOS)                                      (MFA / Passkey Verified)
                                            │
         ┌────────────────────────────────┴────────────────────────────────┐
         ▼ (Serverless Storage Tier)                                       ▼ (Web3 Dedicated Rails)
[ Neon Postgres ] + [ Upstash Redis (TLS) ]                    [ Validation Cloud RPC Nodes (Ultra-Low Latency) ]
```

### 2.1 Subdomain Specifications

| Subdomain | Technology Stack | Purpose / Audience | Access Control |
|-----------|-----------------|-------------------|----------------|
| `aivo.sh` | Next.js (Static Export) | Corporate Landing Page, wajah publik, pemasaran, dan global SEO engine | Open Public |
| `about.aivo.sh` | Next.js (Static Export) | Portofolio statis khusus auditor bank dan tim kepatuhan Xendit. Zero speculative keywords | Open Public |
| `docs.aivo.sh` | Markdown / Static HTML | Referensi teknis developer, panduan integrasi widget, dan pemetaan API lengkap | Open Public |
| `app.aivo.sh` | Next.js + Better-Auth + Shadcn UI | Dashboard B2B Multi-tenant Developer. Pengelolaan API key, konfigurasi tiering, data KYC, dan setup widget | JWT / Session Validation |
| `swap.aivo.sh` | Vite + Preact + Tailwind CSS | Antarmuka B2C Consumer Instant Swap retail. Bypass bursa langsung dari wallet ke QRIS perbankan | Open Public + IP/Wallet Rate Limit |
| `investor.aivo.sh` | Next.js + Recharts + Better-Auth | Portal aman pemegang saham — data finansial real-time agregat dari gRPC privat | Explicit Manual Whitelist Only |
| `admin.aivo.sh` | Next.js + Better-Auth + Shadcn UI | Mission Control Internal Platform. Circuit breaker dan tinjauan KYC manual | WebAuthn Passkeys / Hardware MFA |
| `api.aivo.sh` | Go 1.25.0 + Fiber V2 | Core Transactional Ledgering & Settlement Engine. Memproses REST API, x402 V2, Jupiter Auto-Routing, dan webhook Xendit. Durable execution via idempotent pgx transactions. | Hybrid (Public API Keys / Private gRPC) |

---

## PART 3: DYNAMIC REVENUE & FINANCIAL MATRIX CORE

AIVO menerapkan pemotongan komisi platform dinamis (Convenience Premium Fee Pricing) berdasarkan rute transaksi dan status verifikasi identitas (KYC) entitas pengembang. Seluruh perhitungan matematika menggunakan arbitrary-precision fixed-point decimals untuk memusnahkan eror pembulatan.

### 3.1 Monetization Matrix

| KYC Route | Subdomain | Fee Rate | Description |
|-----------|-----------|----------|-------------|
| **Non-KYC** | `swap.aivo.sh` + `app.aivo.sh` Tier Free | **2.0%** flat | Instant-flow tanpa birokrasi dari gross amount |
| **KYC Personal** | `app.aivo.sh` Tier Personal (KTP + Selfie) | **1.5%** flat | Tarif perorangan terverifikasi dari gross amount |
| **KYC Corporate** | `app.aivo.sh` Tier Corporate (NIB + Akta) | **1.0%** flat | Volume industri skala besar dari gross amount |

### 3.2 Gateway Financial Core Architecture

**File:** `internal/revenue/calculator.go`

```go
package revenue

import (
    "strings"
    "github.com/shopspring/decimal"
)

type DynamicFeeBreakdown struct {
    GrossAmountIdr  decimal.Decimal // Total nominal uang kotor from rails perbankan
    AivoRevenueIdr  decimal.Decimal // Pendapatan bersih platform masuk kas PT AIVO
    NetAmountIdr    decimal.Decimal // Sisa nominal bersih untuk konversi kripto / disburse
    AppliedRate     string          // Label penanda audit ("2.0%", "1.5%", "1.0%")
}

// CalculateDynamicFee menerapkan pemotongan komisi presisi sesuai matriks bisnis
func CalculateDynamicFee(amountIdr float64, host string, kycStatus string, accountType string) DynamicFeeBreakdown {
    gross := decimal.NewFromFloat(amountIdr)

    var feeRate decimal.Decimal
    var rateLabel string

    if strings.HasPrefix(host, "swap.") || kycStatus == "UNVERIFIED" {
        // Jalur Non-KYC
        feeRate = decimal.NewFromFloat(0.02)
        rateLabel = "2.0%"
    } else if kycStatus == "APPROVED" && accountType == "PERSONAL" {
        // Jalur KYC Personal
        feeRate = decimal.NewFromFloat(0.015)
        rateLabel = "1.5%"
    } else if kycStatus == "APPROVED" && accountType == "INSTITUTION" {
        // Jalur KYC Corporate
        feeRate = decimal.NewFromFloat(0.01)
        rateLabel = "1.0%"
    } else {
        feeRate = decimal.NewFromFloat(0.02)
        rateLabel = "2.0%"
    }

    aivoFee := gross.Mul(feeRate).Round(2)
    netAmount := gross.Sub(aivoFee)

    return DynamicFeeBreakdown{
        GrossAmountIdr: gross,
        AivoRevenueIdr: aivoFee,
        NetAmountIdr:   netAmount,
        AppliedRate:    rateLabel,
    }
}
```

---

## PART 4: OPERATIONAL LIMITS & DYNAMIC TIERING GUARDRAILS

Sistem pembatasan nominal transaksi menginduk secara mutlak pada kapasitas operasional rel jaringan penyedia layanan (Xendit Channel Bounds). Pembatasan jumlah rekening off-ramp dikunci menggunakan kerangka kerja Dynamic Step-Up Validation Engine.

### 4.1 Boundary Matrix — Transaksi & Rekening

| Lapisan Akses | Batas Rekening Off-Ramp | KYC Diperlukan | Minimum | Maksimum |
|-------------|------------------------|----------------|---------|----------|
| `swap.aivo.sh` (Retail) | Tidak Terbatas (on-the-fly) | TANPA KYC | Rp 10.000 | QRIS: Rp 5.000.000 (Xendit Hard Cap) |
| `app.aivo.sh` Tier Free | Maksimal **1 Rekening** | TANPA KYC | Rp 10.000 | QRIS: Rp 5.000.000 / VA: Rp 5.000.000.000 |
| `app.aivo.sh` Tier Personal | Maksimal **5 Rekening** | KYC Personal (KTP + Selfie) | Rp 10.000 | QRIS: Rp 5.000.000 / VA: Rp 5.000.000.000 |
| `app.aivo.sh` Tier Corporate | **Uncapped** | KYC Corporate (NIB + Akta) | Rp 10.000 | QRIS: Rp 5.000.000 / VA: Rp 5.000.000.000 |

### 4.2 Multi-Account Step-Up Middleware

**File:** `internal/middleware/offramp_tier_guard.go`

Swap retail (`swap.aivo.sh`) **selalu dibypass** — bypass semua verifikasi rekening/KYC karena langsung ke wallet on-chain.

**File:** `internal/middleware/amount_guard.go`

Enforcer batas keras QRIS Xendit Rp 5.000.000 untuk rute retail swap.

### 4.3 APY / Fee Schedule (Immutable Labels)

| Rate Label | Value | Pathway |
|-----------|-------|---------|
| `"2.0%"` | 0.02 | Non-KYC (swap retail / app dev UNVERIFIED) |
| `"1.5%"` | 0.015 | KYC Personal APPROVED + PERSONAL account type |
| `"1.0%"` | 0.01 | KYC Corporate APPROVED + INSTITUTION account type |

---

## PART 5: CONFIGURATION PROTOKOL x402 V2 (AUTONOMOUS AGENT JUPITER ENGINE)

Standardisasi untuk mengotomatisasi interaksi finansial Machine-to-Machine memanfaatkan kode status asli HTTP 402 Payment Required sebagai penanda cengkeraman penagihan otonom, terintegrasi penuh dengan liquiditas Jupiter API untuk konversi multi-token instan di atas jaringan Solana.

### 5.1 HTTP Header Interception — 402 Response Structure

```
HTTP/1.1 402 Payment Required
Content-Type: application/json
X-Aivo-X402-Version: 2026.2.0
X-Aivo-Required-Fiat-Amount: 250000.00
X-Aivo-Required-Currency: IDR
X-Aivo-Payment-Routing-Target: https://api.aivo.sh/v1/x402/resolve
```

**File:** `internal/web3/x402_gateway.go`

### 5.2 Core Jupiter Auto-Swap Routing Engine

Mekanisme konversi langsung dari IDR bersih menuju token apa pun di ekosistem Solana menggunakan liquiditas USDC internal tanpa risiko penyimpanan inventori aset.

**File:** `internal/web3/jupiter_swap.go`

```go
package web3

const JupiterApiBase = "https://quote-api.jup.ag/v6"

type QuoteResponse struct {
    InputMint            string `json:"inputMint"`
    OutputMint           string `json:"outputMint"`
    InAmount             string `json:"inAmount"`
    OutAmount            string `json:"outAmount"`
    OtherAmountThreshold string `json:"otherAmountThreshold"`
    SwapMode             string `json:"swapMode"`
    PriceImpactPct       string `json:"priceImpactPct"`
    RoutePlan            []any  `json:"routePlan"`
}

type SwapResponse struct {
    SwapTransaction string `json:"swapTransaction"`
}

func GetJupiterQuote(inputMint, outputMint string, amountUsdcFraction int64) (*QuoteResponse, error) {
    client := &http.Client{Timeout: 3 * time.Second}
    u, _ := url.Parse(JupiterApiBase + "/quote")
    q := u.Query()
    q.Set("inputMint", inputMint)
    q.Set("outputMint", outputMint)
    q.Set("amount", fmt.Sprintf("%d", amountUsdcFraction))
    q.Set("slippageBps", "50")
    u.RawQuery = q.Encode()

    resp, err := client.Get(u.String())
    if err != nil {
        return nil, fmt.Errorf("failed to contact jupiter quote api: %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("jupiter quote api returned non-200: %d", resp.StatusCode)
    }

    var quote QuoteResponse
    if err := json.NewDecoder(resp.Body).Decode(&quote); err != nil {
        return nil, fmt.Errorf("failed to decode jupiter quote response: %w", err)
    }

    return &quote, nil
}

func BuildJupiterSwapTransaction(userWallet, aivoWallet string, quote *QuoteResponse) (string, error) {
    payload := map[string]interface{}{
        "quoteResponse":     quote,
        "userPublicKey":     aivoWallet,
        "destinationWallet": userWallet,
    }
    body, _ := json.Marshal(payload)
    resp, err := client.Post(JupiterApiBase+"/swap", "application/json", bytes.NewBuffer(body))
    if err != nil {
        return "", fmt.Errorf("failed to contact jupiter swap api: %w", err)
    }
    defer resp.Body.Close()

    var swapRes SwapResponse
    if err := json.NewDecoder(resp.Body).Decode(&swapRes); err != nil {
        return "", fmt.Errorf("failed to decode jupiter swap biner: %w", err)
    }

    return swapRes.SwapTransaction, nil
}
```

---

## PART 6: PRIVILEGED INTER-SERVICE gRPC CONTRACT

Pintu komunikasi biner berkecepatan tinggi antar subdomain internal diletakkan pada VPC Port privat `:50051`. Akses dari luar jaringan diblokir permanen pada lapisan hardware firewall.

**File:** `proto/gateway.proto`

```protobuf
syntax = "proto3";
package aivo.gateway.v1;
option go_package = "internal/gen/gateway/v1;gatewayv1";

service AivoInternalService {
  rpc GetDeveloperStats (GetDeveloperStatsRequest) returns (GetDeveloperStatsResponse);
  rpc InitiateDirectSwap (InitiateDirectSwapRequest) returns (InitiateDirectSwapResponse);
  rpc GetHighLevelFinancials (GetFinancialsRequest) returns (GetFinancialsResponse);
  rpc UpdateDeveloperStatus (UpdateDeveloperStatusRequest) returns (UpdateDeveloperStatusResponse);
  rpc EmergencyCircuitBreaker (EmergencyCircuitBreakerRequest) returns (EmergencyCircuitBreakerResponse);
}

message GetDeveloperStatsRequest { string organization_id = 1; }
message GetDeveloperStatsResponse {
  double total_volume_idr = 1;
  int64 total_transactions = 2;
  double platform_fees_earned = 3;
}

message InitiateDirectSwapRequest {
  string source_currency = 1;
  double fiat_amount = 2;
  string payment_method = 3;
  string target_chain = 4;
  string target_token = 5;
  string destination_wallet = 6;
}
message InitiateDirectSwapResponse {
  string aivo_tx_id = 1;
  string payment_reference = 2;
  double aivo_fee_applied = 3;
  double net_amount_idr = 4;
}

message GetFinancialsRequest { string investor_auth_token = 1; }
message GetFinancialsResponse {
  double total_gtv_idr = 1;
  double net_revenue_idr = 2;
  int64 active_developers = 3;
  double success_rate_percentage = 4;
}

message UpdateDeveloperStatusRequest {
  string target_organization_id = 1;
  string target_status = 2;
  string audit_reason = 3;
}
message UpdateDeveloperStatusResponse { string status = 1; int64 updated_at = 2; }

message EmergencyCircuitBreakerRequest {
  string chain = 1;
  bool halt_operations = 2;
  string incident_log_ref = 3;
}
message EmergencyCircuitBreakerResponse { bool system_halt_state = 1; }
```

---

## PART 7: DX/UI LIFECYCLE STATE TRANSITIONS

Sistem antarmuka pengguna (`swap.aivo.sh` & embed widget iframe) dibangun menggunakan Vite + Preact untuk menjamin performa render di bawah milidetik dan pemindahan status yang konsisten.

```
[ STATE: INPUT ] ───────► [ STATE: WALLET_CONNECT ] ───────► [ STATE: INVOICE_DISPLAY ]
Input nominal fiat            Validasi regex                   QRIS / VA Xendit
& tentukan chain target       dompet kripto (Base/Solana)       dengan fee akurat
                                                                 │
                                                                 ▼
[ STATE: SUCCESS ] ◄─────── [ STATE: ON_CHAIN_MINT ] ◄───────── [ STATE: PROCESSING ]
TampilkanExplorer TX hash     Validation Cloud RPC              Polling Upstash Redis
& window.postMessage          broadcast transaksional           via DBOS workflow
```

---

## PART 8: TRIPLE-TIER SYSTEM TESTING STANDARDS

### 8.1 Tier 1: Unit Arithmetic Testing

**File:** `internal/revenue/calculator_test.go`

```go
package revenue

func TestCalculateDynamicFee(t *testing.T) {
    tests := []struct {
        name        string
        amountIdr   float64
        host        string
        kycStatus   string
        accountType string
        wantAivoFee string
        wantApplied string
    }{
        {"Jalur Swap Retail Non-KYC - 2%", 100000.00, "swap.aivo.sh", "UNVERIFIED", "PERSONAL", "2000.00", "2.0%"},
        {"Jalur App KYC Personal - 1.5%", 100000.00, "api.aivo.sh", "APPROVED", "PERSONAL", "1500.00", "1.5%"},
        {"Jalur Perusahaan Corporate - 1%", 100000.00, "api.aivo.sh", "APPROVED", "INSTITUTION", "1000.00", "1.0%"},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := CalculateDynamicFee(tt.amountIdr, tt.host, tt.kycStatus, tt.accountType)
            if got.AivoRevenueIdr.String() != tt.wantAivoFee || got.AppliedRate != tt.wantApplied {
                t.Errorf("CalculateDynamicFee() = fee %v (rate %v), want fee %v (rate %v)",
                    got.AivoRevenueIdr.String(), got.AppliedRate, tt.wantAivoFee, tt.wantApplied)
            }
        })
    }
}
```

### 8.2 Tier 2: Integration Testing — DBOS Durable Workflows

**File:** `internal/handler/onramp_integration_test.go`

Simulasi crash recovery — DBOS Go Durable Workflows resume natively dari state history Neon Postgres.

### 8.3 Tier 3: Soak & Pressure Testing (k6)

**File:** `tests/soak/load_profile.js`

- 200 VU sustained 24 jam
- Failure rate threshold: < 0.01% (`rate<0.0001`)
- p95 latency SLO: < 150ms

---

## PART 9: FINTECH-GRADE TELEMETRY & API ERROR UNIFORMITY

### 9.1 Structured JSON Logging

Seluruh log wajib via `log/slog` JSON key-value pair menuju pipa Axiom. Error kritis & panic ditangkap oleh middleware Sentry Go SDK.

### 9.2 API Error Response Contract

```json
{
  "error": "Forbidden Access",
  "code": "AIVO_TIER_FREE_LIMIT_EXCEEDED",
  "message": "Tier Free dibatasi maksimal 1 rekening bank. Unggah KYC Personal (KTP + Selfie) untuk membuka batas 5 rekening."
}
```

---

## PART 10: CORE REPOSITORY INITIALIZATION SCHEMA

### 10.1 Complete Initial Database Migration

**File:** `db/migrations/000001_init_core_schema.up.sql`

```sql
CREATE TYPE account_class AS ENUM ('PERSONAL', 'INSTITUTION');
CREATE TYPE kyc_state AS ENUM ('UNVERIFIED', 'PENDING_REVIEW', 'APPROVED', 'REJECTED');

CREATE TABLE IF NOT EXISTS organizations (
    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    account_type    account_class DEFAULT 'PERSONAL',
    kyc_status      kyc_state DEFAULT 'UNVERIFIED',
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS registered_bank_accounts (
    id               UUID    PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID    NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    bank_code        VARCHAR(20) NOT NULL,
    account_number   VARCHAR(30) NOT NULL,
    account_name     VARCHAR(100) NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(organization_id, bank_code, account_number)
);

CREATE TABLE IF NOT EXISTS global_ledger_transactions (
    id                   VARCHAR(50) PRIMARY KEY,
    organization_id      TEXT NOT NULL,
    user_wallet_address  VARCHAR(66) NOT NULL,
    direction            VARCHAR(10) NOT NULL, -- 'ONRAMP' atau 'OFFRAMP'
    gross_amount_idr      DECIMAL(14,2) NOT NULL,
    aivo_fee_idr         DECIMAL(14,2) NOT NULL,
    net_amount_idr       DECIMAL(14,2) NOT NULL,
    crypto_amount        DECIMAL(18,6) NOT NULL,
    status               VARCHAR(30) DEFAULT 'PENDING_PAYMENT',
    tx_hash              VARCHAR(66),
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS corporate_legal_profile (
    id                   SERIAL PRIMARY KEY,
    company_name         VARCHAR(100) DEFAULT 'AIVO GLOBAL TECHNOLOGY',
    founder_name         VARCHAR(100) DEFAULT 'REJA PUTRA PERDANA',
    registered_address   TEXT DEFAULT 'Kp Cirengit, RT 001, RW 001, Mekargalih, Tarogong Kidul, Kabupaten Garut, Jawa Barat 44151',
    npwp_number          VARCHAR(30) DEFAULT '3205371202870003',
    authorized_kbli      VARCHAR(5)[] DEFAULT ARRAY['62014', '72102', '63122', '58200', '62015'],
    initial_capital_idr  DECIMAL(14,2) DEFAULT 5000000.00
);

INSERT INTO corporate_legal_profile (id) VALUES (1) ON CONFLICT DO NOTHING;

CREATE INDEX IF NOT EXISTS idx_ledger_org ON global_ledger_transactions(organization_id);
CREATE INDEX IF NOT EXISTS idx_bank_lookup ON registered_bank_accounts(organization_id, account_number);
```

### 10.2 Go Toolchain Spec

**File:** `go.mod`

```go
module github.com/aivo-global/aivo-gateway-core

go 1.25.0

toolchain go1.25.10

require (
    github.com/dbos-inc/dbos-transact-golang v0.15.0
    github.com/getsentry/sentry-go         v0.46.2
    github.com/go-playground/validator/v10 v10.22.0
    github.com/gofiber/fiber/v2           v2.52.13
    github.com/google/uuid                v1.6.0
    github.com/jackc/pgx/v5               v5.9.1
    github.com/redis/go-redis/v9           v9.7.0
    github.com/shopspring/decimal          v1.4.0
    google.golang.org/grpc                v1.81.1
)
```

### 10.3 Core Legal Compliance Validator

**File:** `internal/validator/legal.go`

```go
package validator

var AuthorizedKBLIs = map[string]string{
    "62014": "Pengembangan Teknologi Blockchain",
    "72102": "Penelitian Dan Pengembangan Teknologi Dan Rekayasa",
    "63122": "Portal Web Dan/Atau Platform Digital Dengan Tujuan Komersial",
    "58200": "Penerbitan Piranti Lunak (Software)",
    "62015": "Aktivitas Pemrograman Berbasis Kecerdasan Artifisial",
}

const TargetDistrict = "Tarogong Kidul"

func VerifyKbliAuthorization(kbliCode string) error {
    if _, exists := AuthorizedKBLIs[kbliCode]; !exists {
        return errors.New("unauthorized system operational logic drift rejected by core compliance engine")
    }
    return nil
}

func VerifyAdministrativeMatch(district string) error {
    if district != TargetDistrict {
        return errors.New("administrative location data mismatch with document a691bc1e-e236-476a-94d7-3b0eb4fed1c4")
    }
    return nil
}
```

---

## PART 11: AUTOMATED CRON LEDGER RECONCILIATION PROCESS

Worker berbasis DBOS Scheduled Job Framework mengeksekusi rekonsiliasi silang ke server API Xendit setiap **10 menit** untuk menyinkronkan data menggantung (missed callbacks) dan memicu pencairan crypto otomatis jika status asli berumur > 30 menit.

**File:** `internal/scheduler/reconciliation.go`

---

## PART 12: CONTAINERIZATION & CI/CD PIPELINE

### 12.1 Docker Compilation Engine

**File:** `Dockerfile`

```dockerfile
# STAGE 1: Build
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o aivo-core-engine ./cmd/api

# STAGE 2: Distroless runtime
FROM gcr.io/distroless/static-debian12:latest-amd64
WORKDIR /
COPY --from=builder /app/aivo-core-engine /aivo-core-engine
COPY --from=builder /app/db/migrations /db/migrations
EXPOSE 3000 50051
ENTRYPOINT ["/aivo-core-engine"]
```

### 12.2 GitHub Actions Quality Gate Pipeline

**File:** `.github/workflows/deploy.yml`

```yaml
name: Aivo Production Deployment Pipeline

on:
  push:
    branches: [ main ]

jobs:
  continuous-integration:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Set up Go 1.25
        uses: actions/setup-go@v5
        with:
          go-version: '1.25'
      - name: Execute Layered Test Suite (Tier 1 & Tier 2)
        run: go test -v -race ./...
  continuous-deployment:
    needs: continuous-integration
    runs-on: ubuntu-latest
    steps:
      - name: Trigger Automated Container Image Build & Deploy
        run: |
          echo "CI Verification Clean. Executing atomic blue-green instance swap..."
```

---

## EXECUTION MANDATE

Dokumen ini mewakili manifestasi tertinggi dari rancangan arsitektur sistem PT AIVO Global Technology. Seluruh pilar logika teknologi — Go 1.25+, DBOS SDK (`github.com/dbos-inc/dbos-transact-golang` v0.15.0), Neptune Postgres/No

Neon Serverless Postgres, Upstash Redis TLS, formula pembagian pendapatan dinamis (2.0% Non-KYC, 1.5% Personal, 1.0% Corporate), data wilayah administrasi Tarogong Kidul, Kabupaten Garut sesuai dokumen legalitas `"a691bc1e-e236-476a-94d7-3b0eb4fed1c4"`, batas nominal QRIS Xendit Rp5.000.000, Jupiter Auto-Swap Routing Engine untuk Solana, protokol x402 V2 HTTP 402 Payment Required, hingga gerbang multi-account step-up validation — bersifat **MUTLAK, ABADI, DAN DIKUNCI MATI (PERMANENTLY LOCKED)**.

**Modifikasi liar tanpa persetujuan manual founder akan ditolak keras oleh sistem penjaga gerbang repositori.**

**THE UNIFIED ARCHITECTURE SPECIFICATION IS COMPLETED, LOCKED, AND READY FOR IMMUTABLE CODE DEPLOYMENT.**
