# FINTECH-GRADE ERROR & LOGGING STANDARDS

**Document ID:** AIVO-ERR-LOG-2026
**Classification:** STRICTLY TECHNICAL / OBSERVABILITY COMPLIANCE
**Target Matrix:** Go native slog, Sentry Error Trapping, Axiom JSON Streams
**Status:** LOCKED / ZERO-DRIFT IMMUTABLE

---

## PART 1: OBSERVABILITY ARCHITECTURE FLOW

Untuk mendominasi operasional sebagai solo fighter, sistem telemetri AIVO memisahkan urusan pencatatan menjadi dua pipa otomatis:

| Pipeline | Tool | Captures |
|----------|------|----------|
| **Operational Telemetry** | Axiom (Structured JSON via `log/slog`) | Normal flows (Info, Debug, Warn), transaction performance, financial metrics (GTV, Volume Fee) |
| **Exception Aggregation** | Sentry | High-level anomalies (Error, Panic), upstream banking failures (Xendit), RPC timeouts from Validation Cloud |

```
                  [ CORE RUNTIME ENGINE (Go Fiber V2 + DBOS) ]
                                 │
       ┌─────────────────────────┴─────────────────────────┐
       ▼ (Every Transaction Lifecycle State)               ▼ (High-Level Failures & Panics)
 [ Structured JSON via log/slog ]                   [ Sentry Exception Capture ]
       │                                                     │
       ▼ (Stdout Pipe)                                       ▼ (Secure HTTPS over TLS 1.3)
  [ Axiom Ingestion API ]                              [ Sentry Dashboard Alerts ]
```

---

## PART 2: GO NATIVE STRUCTURED LOGGING (`log/slog`)

AIVO melarang penggunaan `log.Println` — menghasilkan teks bebas yang tidak bisa di-query oleh mesin analitik. Seluruh log wajib menggunakan **format Key-Value Pair JSON**.

### 2.1 Konfigurasi Logger Global

**File:** `internal/config/logger.go`

```go
package config

import (
    "log/slog"
    "os"
)

func InitStructuredLogger() {
    handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
        Level: slog.LevelInfo, // Set ke LevelDebug di lingkungan staging jika diperlukan
    })

    logger := slog.New(handler)
    slog.SetDefault(logger)
}
```

### 2.2 Pola Penulisan Log Operasional

#### Log Inisiasi Transaksi — State: `PENDING_INVOICE`

```go
slog.Info("invoice generated successfully via xendit",
    "aivo_tx_id",       "tx_aivo_swap_551029102",
    "subdomain",        "swap.aivo.sh",
    "gross_amount_idr", 250000.00,
    "payment_method",   "QRIS",
    "target_chain",     "solana",
)
```

#### Log Sukses On-Chain — State: `SETTLEMENT_COMPLETE`

```go
slog.Info("crypto payout broadcasted completed",
    "aivo_tx_id",           "tx_aivo_swap_551029102",
    "net_settlement_idr",   245000.00,         // Sudah dikurangi komisi 2%
    "aivo_revenue_earned_idr", 5000.00,
    "emitted_usdc_amount",  15.3125,
    "tx_hash",              "5hZ5gB9...solana_hash",
    "rpc_provider",        "validation_cloud",
)
```

#### Log Rate Limit Trigger

```go
slog.Warn("rate limit exceeded for invoice generation",
    "ip_address",    ip,
    "wallet_address", wallet,
    "retry_after_s", 1840,
)
```

---

## PART 3: SENTRY ERROR TRAPPING & PANIC RECOVERY

Setiap kali error finansial atau kegagalan pihak ketiga terjadi, data wajib dikirim ke Sentry dengan melampirkan konteks metadata transaksi untuk mempercepat debugging.

### 3.1 Pola Intersepsi Error Finansial

**File:** `internal/handler/callback.go`

```go
package handler

import (
    "fmt"

    "github.com/getsentry/sentry-go"
    "log/slog"
)

func ProcessXenditCallback(txID string, status string) error {
    if status != "COMPLETED" {
        err := fmt.Errorf(
            "upstream banking payment failed or expired with status: %s",
            status,
        )

        // 1. Kirim alert instan ke Sentry dengan Error Context Hub
        sentry.WithScope(func(scope *sentry.Scope) {
            scope.SetTag("aivo_tx_id", txID)
            scope.SetTag("failure_origin", "xendit_webhook")
            scope.SetLevel(sentry.LevelError)
            sentry.CaptureException(err)
        })

        // 2. Tulis ke structured log internal untuk histori Axiom
        slog.Error("payment callback anomaly detected",
            "tx_id", txID,
            "status", status,
            "error", err,
        )
        return err
    }
    return nil
}
```

### 3.2 Panic Recovery Middleware (Fiber V2)

```go
package middleware

import (
    "github.com/getsentry/sentry-go"
    "github.com/gofiber/fiber/v2"
    "log/slog"
)

func SentryRecovery() fiber.Handler {
    return func(c *fiber.Ctx) error {
        defer func() {
            if r := recover(); r != nil {
                slog.Error("panic recovered in handler",
                    "path", c.Path(),
                    "panic", r,
                )
                sentry.WithScope(func(scope *sentry.Scope) {
                    scope.SetLevel(sentry.LevelFatal)
                    sentry.CaptureMessage(fmt.Sprintf("panic: %v", r))
                })
                c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
                    "error": "Internal Server Error",
                    "code":  "AIVO_ERR_UNHANDLED_PANIC",
                })
            }
        }()
        return c.Next()
    }
}
```

---

## PART 4: STANDARDIZED API ERROR CODES

AIVO mengunci standarisasi format balasan error finansial menuju klien luar (`app.aivo.sh` widget dan `swap.aivo.sh`). Klien tidak boleh menerima error sistem internal yang telanjang.

### 4.1 Error Response Data Model

**File:** `internal/model/errors.go`

```go
package model

type ApiErrorResponse struct {
    Error   string      `json:"error"`              // Pesan error tingkat tinggi bahasa Inggris ringkas
    Code    string      `json:"code"`               // Kode unik internal AIVO untuk pemetaan SDK klien
    Message string      `json:"message"`            // Pesan human-readable Bahasa Indonesia untuk end-user
    Details interface{} `json:"details,omitempty"`   // Detil field validasi, hanya untuk HTTP 422
}
```

### 4.2 Global Error Response Matrix

| HTTP Status | AIVO Error Code | Trigger Condition | Response Payload |
|-------------|-----------------|-------------------|-----------------|
| **400** | `AIVO_ERR_MALFORMED_JSON` | Body request rusak, string parsing error, atau format JSON tidak utuh | `{"error": "Bad Request", "code": "AIVO_ERR_MALFORMED_JSON", "message": "Payload JSON yang Anda kirimkan cacat atau tidak dapat diproses."}` |
| **401** | `AIVO_ERR_UNAUTHORIZED_KEY` | API Key (`pk_aivo_live_...`) salah, mati, atau tidak terdaftar di Neon | `{"error": "Unauthorized", "code": "AIVO_ERR_UNAUTHORIZED_KEY", "message": "API Key Anda tidak valid atau hak akses dicabut."}` |
| **422** | `AIVO_ERR_VALIDATION_FAILED` | Format alamat wallet tidak mematuhi regex (Base58/Hex) atau nominal di luar parameter | `{"error": "Validation Failed", "code": "AIVO_ERR_VALIDATION_FAILED", "message": "Validasi input gagal.", "details": [{"field": "wallet_address", "tag": "solana_wallet"}]}` |
| **429** | `AIVO_ERR_RATE_LIMIT_EXCEEDED` | IP Address atau wallet menembak request VA/QRIS melebihi 3× per jam | `{"error": "Too Many Requests", "code": "AIVO_ERR_RATE_LIMIT_EXCEEDED", "message": "Batas pembuatan invoice habis. Silakan coba lagi dalam beberapa menit."}` |
| **503** | `AIVO_ERR_CIRCUIT_BREAKER` | Jalur distribusi hot-wallet dimatikan manual via admin console | `{"error": "Service Unavailable", "code": "AIVO_ERR_CIRCUIT_BREAKER", "message": "Jaringan penukaran crypto target Anda sedang ditangguhkan demi alasan keamanan."}` |

### 4.3 Error Response Builder

```go
package model

import "github.com/gofiber/fiber/v2"

func RespondError(c *fiber.Ctx, status int, code, message string, details interface{}) error {
    return c.Status(status).JSON(ApiErrorResponse{
        Error:   http.StatusText(status),
        Code:    code,
        Message: message,
        Details: details,
    })
}
```

---

## PART 5: DRIFT REJECTION LAWS (LOG SPLIT ENFORCEMENT)

> **MANDATORY ENFORCEMENT FOR AGENTS:** Seluruh modul yang memproses keuangan dari hulu ke hilir wajib mematuhi pemisahan visibilitas ini.

| Forbidden Action | Consequence |
|-----------------|-------------|
| Menulis `Xendit Secret API Key` ke `slog.Info` / `slog.Warn` | **Immediate Pipeline Terminate** |
| Menulis `Database Password String` ke `sentry.Capture` | **Immediate Pipeline Terminate** |
| Menulis `Blockchain Private Key` ke log stream | **Immediate Pipeline Terminate** |
| Menulis `os.Getenv("NEON_DATABASE_URL")` value ke log | **Immediate Pipeline Terminate** |
| Menulis token raw ke Axiom JSON stream | **Immediate Pipeline Terminate** |

| Allowed on slog | Allowed on Sentry | Allowed on Both |
|----------------|-------------------|-----------------|
| `aivo_tx_id` | `aivo_tx_id` (tag) | `error` message |
| `gross_amount_idr` | `failure_origin` (tag) | `tx_id` key |
| `payment_method` | `user_id` (tag, if available) | |
| `target_chain` | `panic` value (recovery only) | |
| `tx_hash` (on-chain, public) | | |
| `retry_after_s` | | |

> **Pelanggaran terhadap pembocoran kredensial rahasia pada saluran telemetri akan memicu status penolakan mutlak (Immediate Pipeline Terminate Rules).**

---

**OBSERVABILITY SPECIFICATION SECURED AND PERMANENTLY LOCKED.**