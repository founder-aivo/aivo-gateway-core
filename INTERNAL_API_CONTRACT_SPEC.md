# GOOGLE-GRADE INTERNAL API CONTRACT SPECIFICATION

**Document ID:** AIVO-API-CONTRACT-2026-REV0
**Classification:** STRICTLY CONFIDENTIAL / TECHNICAL ROUTING SPECIFICATION
**Layer:** Application Transport & Protocol Boundaries
**Status:** LOCKED / ZERO-DRIFT IMMUTABLE

---

## PART 1: THE CORE GATEWAY ROUTING SCHEME

Seluruh lalu lintas data publik (`api.aivo.sh`) dan internal (`:50051`) wajib mematuhi aturan skema serialisasi data di bawah ini.

| Transport Layer | Protocol | Use Case |
|----------------|----------|----------|
| **Public REST** | Fiber V2 — `api.aivo.sh` | Routes publicly exposed to the internet: webhook callbacks, partner dApp integrations |
| **Internal gRPC** | HTTP/2 via native gRPC — port `:50051` | Inter-subdomain platform communication between frontends and the execution core |

> **Enforcement:** Public access to port `:50051` is rejected at the VPC hardware firewall layer. All cross-service calls from `app.aivo.sh`, `investor.aivo.sh`, and `admin.aivo.sh` MUST use gRPC over HTTP/2 exclusively.

---

## PART 2: CONTRACT DEFINITIONS (PROTOCOL BUFFERS — IDL)

File `.proto` ini adalah **satu-satunya sumber kebenaran (Single Source of Truth)** komunikasi biner internal platform.

**Location:** `proto/gateway.proto`

```protobuf
syntax = "proto3";

package aivo.gateway.v1;
option go_package = "internal/gen/gateway/v1;gatewayv1";

// Layanan Tunggal Komunikasi Inti Jaringan Privat AIVO
service AivoInternalService {
  // Developer Platform Hub (`app.aivo.sh`)
  rpc GetDeveloperStats (GetDeveloperStatsRequest) returns (GetDeveloperStatsResponse);

  // Consumer Swap Hub (`swap.aivo.sh`)
  rpc InitiateDirectSwap (InitiateDirectSwapRequest) returns (InitiateDirectSwapResponse);

  // Investor Relations Hub (`investor.aivo.sh`)
  rpc GetHighLevelFinancials (GetFinancialsRequest) returns (GetFinancialsResponse);

  // Administrative Mission Control (`admin.aivo.sh`)
  rpc UpdateDeveloperStatus (UpdateDeveloperStatusRequest) returns (UpdateDeveloperStatusResponse);
  rpc EmergencyCircuitBreaker (EmergencyCircuitBreakerRequest) returns (EmergencyCircuitBreakerResponse);
}

// ---- DEVELOPER MESSAGES ----

message GetDeveloperStatsRequest {
  string organization_id = 1;
}

message GetDeveloperStatsResponse {
  double total_volume_idr = 1;
  int64 total_transactions = 2;
  double platform_fees_earned = 3;
}

// ---- SWAP MESSAGES ----

message InitiateDirectSwapRequest {
  string source_currency = 1;        // IDR, PHP
  double fiat_amount = 2;             // Nominal Kotor (Gross)
  string payment_method = 3;          // QRIS, BCA, MANDIRI, BRI
  string target_chain = 4;            // base, solana, polygon
  string target_token = 5;            // USDC, USDT
  string destination_wallet = 6;      // Alamat dompet tujuan non-custodial
}

message InitiateDirectSwapResponse {
  string aivo_tx_id = 1;
  string payment_reference = 2;       // Data string invoice Xendit (QRIS URL / No VA)
  double aivo_fee_applied = 3;        // Nilai nominal potongan fee 2%
  double net_amount_idr = 4;           // Nilai bersih untuk konversi kripto
  int64 expiry_timestamp = 5;          // Batas waktu pembayaran invoice Unix Timestamp
}

// ---- INVESTOR MESSAGES ----

message GetFinancialsRequest {
  string investor_auth_token = 1;
}

message GetFinancialsResponse {
  double total_gtv_idr = 1;               // Akumulasi Volume Kotor Seluruh Sistem
  double net_revenue_idr = 2;             // Akumulasi Pendapatan Bersih PT AIVO (1% + 2%)
  int64 active_developers = 3;            // Jumlah badan usaha / tenant terdaftar
  double success_rate_percentage = 4;      // Metrik keandalan transaksi (Target >= 99.95%)
}

// ---- ADMIN MESSAGES ----

message UpdateDeveloperStatusRequest {
  string target_organization_id = 1;
  string target_status = 2;              // ACTIVE, SUSPENDED, DEACTIVATED
  string audit_reason = 3;
}

message UpdateDeveloperStatusResponse {
  string status = 1;
  int64 updated_at = 2;
}

message EmergencyCircuitBreakerRequest {
  string chain = 1;                       // base, solana, all
  bool halt_operations = 2;
  string incident_log_ref = 3;
}

message EmergencyCircuitBreakerResponse {
  bool system_halt_state = 1;
}
```

---

## PART 3: PUBLIC REST/JSON EXTERNAL CONTRACT DATA SCHEMAS

Seluruh endpoint publik yang menghadap ke luar di bawah kendali Fiber V2 wajib menerima, meniru, dan mengirim payload dengan spesifikasi JSON terstruktur berikut.

### 3.1 B2B Onramp Initiation

**Endpoint:** `POST https://api.aivo.sh/v1/onramp/initiate`
**Auth:** Public API Key (header `X-Aivo-API-Key: pk_aivo_live_...`)
**Use by:** Widget `app.aivo.sh` milik dApp developer eksternal

**Request Payload:**

```json
{
  "amount_idr": 1500000.00,
  "payment_method": "QRIS",
  "wallet_address": "0x8929651512161511171911131214151617181920",
  "chain": "base",
  "token": "USDC"
}
```

**Response Success — HTTP 200 OK:**

```json
{
  "status": "INVOICE_GENERATED",
  "transaction_id": "tx_aivo_b2b_991029102",
  "payment_details": {
    "method": "QRIS",
    "qr_string": "00020101021226680014ID1234567890123...",
    "invoice_url": "https://checkout.xendit.co/v/991029102",
    "expiry_at": 1779993600
  },
  "pricing": {
    "gross_amount_idr": "1500000.00",
    "aivo_infrastructure_fee_idr": "150000.00",
    "net_settlement_idr": "1350000.00",
    "estimated_crypto_payout": "84.375000"
  }
}
```

---

### 3.2 B2C Instant Consumer Swap

**Endpoint:** `POST https://swap.aivo.sh/api/v1/swap/execute`
**Use by:** Single-page application (SPA) di rute swap publik

**Request Payload:**

```json
{
  "fiat_amount": 100000.00,
  "payment_method": "BCA",
  "destination_wallet": "HN7cABviFrJePZg63CBi1jFaJGgg6XW151761561",
  "target_chain": "solana",
  "target_token": "USDC"
}
```

**Response Success — HTTP 200 OK:**

```json
{
  "status": "INVOICE_GENERATED",
  "swap_id": "tx_aivo_swap_551029102",
  "payment_details": {
    "method": "VIRTUAL_ACCOUNT",
    "bank": "BCA",
    "va_number": "9901289291029102",
    "expiry_at": 1779993600
  },
  "pricing": {
    "gross_amount_idr": "100000.00",
    "aivo_platform_fee_idr": "2000.00",
    "net_settlement_idr": "98000.00",
    "estimated_crypto_payout": "6.125000"
  }
}
```

---

### 3.3 Xendit Webhook Interception Receiver

**Endpoint:** `POST https://api.aivo.sh/v1/callbacks/xendit`
**Use by:** Server Xendit callback setelah pembeli sukses membayar via m-banking

**Incoming Payload (from Xendit):**

```json
{
  "id": "fqr_12151617181920",
  "external_id": "tx_aivo_b2b_991029102",
  "amount": 1500000.00,
  "status": "COMPLETED",
  "payment_method": "QRIS",
  "created_at": "2026-05-29T12:30:00.000Z",
  "paid_at": "2026-05-29T12:32:00.000Z"
}
```

**Required Response — HTTP 200 OK** (mengunci penghentian siklus retries Xendit):

```json
{
  "received": true,
  "event": "CALLBACK_PROCESSED_BY_AIVO_ENGINE",
  "durable_workflow_id": "wf_dbos_991029102_active"
}
```

---

## PART 4: SYSTEM STACK ERROR UNIFORMITY CONTRACT

Jika ada kegagalan autentikasi, salah penulisan skema dompet blockchain, atau nominal dana melampaui aturan Xendit, server **WAJIB** menolak eksekusi dengan status kode HTTP yang tepat serta balasan JSON seragam.

### 4.1 Validation Failed — HTTP 400 / 422

```json
{
  "error": "Validation Failed",
  "code": "AIVO_ERR_STRUCT_VALIDATION",
  "details": [
    {
      "field": "wallet_address",
      "tag": "evm_wallet",
      "rejected_value": "0xInvalidWalletAddressFormat"
    }
  ]
}
```

### 4.2 Rate Limit Exceeded — HTTP 429

```json
{
  "error": "Too Many Requests",
  "code": "AIVO_ERR_RATE_LIMIT_EXCEEDED",
  "message": "Anda telah mencapai ambang batas maksimal 3 pembuatan invoice per jam untuk mencegah eksploitasi sistem.",
  "retry_after_seconds": 1840
}
```

### 4.3 Circuit Breaker Active — HTTP 503

```json
{
  "error": "Service Temporarily Unavailable",
  "code": "AIVO_ERR_CIRCUIT_BREAKER_ACTIVE",
  "message": "Sistem klaster distribusi menuju jaringan rantai blok pilihan Anda sedang ditangguhkan untuk pemeliharaan keamanan darurat."
}
```

---

## PART 5: API KEY & AUTHENTICATION SCHEME

| Auth Method | Header | Scope | Endpoints |
|-------------|--------|-------|-----------|
| Public API Key (B2B) | `X-Aivo-API-Key: pk_aivo_live_...` | Onramp init, webhook delivery | `POST /v1/onramp/initiate` |
| Session JWT | `Authorization: Bearer <jwt>` | Developer dashboard, widget config | `app.aivo.sh` internal routes |
| Investor Token | `X-Investor-Token: inv_aivo_...` | Read-only financials | `investor.aivo.sh` via gRPC |
| WebAuthn Passkey | — | Circuit breaker, admin overrides | `admin.aivo.sh` via gRPC |
| Xendit Signature | `X-Xendit-Signature: sha256=...` | Webhook verification | `POST /v1/callbacks/xendit` |

---

## PART 6: VERSIONING & DEPRECATION POLICY

| Rule | Description |
|------|-------------|
| URL Versioning | All public endpoints are versioned: `/v1/`, `/v2/` (future). Breaking changes bump the version prefix. |
| Field Tolerance | Servers MUST accept unknown fields in incoming JSON payloads (forward compatibility). Clients MUST ignore unknown fields in responses. |
| Deprecation Window | Deprecated fields are announced 6 months in advance with `X-Aivo-Deprecated` header and a `sunset_date` in the response body. |
| gRPC Versioning | Proto files are versioned via directory structure: `proto/gateway/v1/`, `proto/gateway/v2/` (future). No breaking field number reuse. |

---

**DIKRESI FINAL:** Dokumen Spesifikasi Kontrak Data API ini adalah status mati (LOCKED). AI Agent, kompiler TypeScript Next.js, dan validator struktur kode Go dilarang meretas, memodifikasi tipe data string/number, atau memotong penulisan variabel respons demi kelangsungan pipeline integrasi yang mulus. Kontrak data siap dijalankan secara penuh!