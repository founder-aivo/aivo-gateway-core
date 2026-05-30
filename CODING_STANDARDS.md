# IMMUTABLE CODING & ARCHITECTURE STANDARDS

**Document ID:** AIVO-CODE-STD-2026
**Classification:** STRICTLY TECHNICAL / PRODUCTION ENFORCEMENT
**Target Runtimes:** Go ≥ 1.25.0, TypeScript 5.x, Node ≥ 20 LTS
**Status:** LOCKED / ZERO-DRIFT IMMUTABLE

---

## PART 1: GLOBAL CODE PRINCIPLES

Seluruh kode yang ditulis untuk ekosistem PT AIVO GLOBAL TECHNOLOGY wajib mematuhi tiga pilar utama:

| # | Pilar | Enforcement |
|---|-------|-------------|
| **1** | **Zero Allocations in Hot Paths** | Gunakan alokasi memori efisien pada endpoint traffic tinggi (`/v1/onramp/initiate`). Hindari `reflect` dan pembuatan objek baru di dalam loop. |
| **2** | **Defensive Financial Engineering** | Semua kalkulasi uang wajib menggunakan tipe `arbitrary-precision fixed-point decimals`. Dilarang menggunakan `float32` atau `float64`. |
| **3** | **Fail-Fast & Explicit Errors** | Jangan pernah menelan eror (`_ = err`). Setiap kegagalan fungsi harus divalidasi eksplisit, dicatat dalam log struktural, dan diteruskan ke upstream caller dengan kode konteks yang jelas. |

---

## PART 2: GO (BACKEND ENGINE) CODING STANDARDS

### 2.1 Project Directory Structure

Struktur folder dikunci keras untuk mencegah pergeseran dependensi dan mempermudah pemeliharaan solo-player:

```
.
├── cmd/
│   └── api/
│       └── main.go               # Satu-satunya entrypoint eksekusi runtime server
├── db/
│   └── migrations/               # Berkas migrasi SQL murni (golang-migrate)
├── internal/                      # Kode privat, tidak bisa di-import proyek eksternal
│   ├── config/                   # Manajemen Environment Variables & Konstanta Limit
│   ├── handler/                  # Lapisan HTTP Router Handlers (Go Fiber V2)
│   ├── middleware/               # Otentikasi API Key & Anti-Spam Rate Limiter
│   ├── model/                    # Struktur data database & payload JSON
│   ├── revenue/                  # Logika kalkulator komisi (1% dan 2%)
│   ├── validator/                # Regex dompet kripto (Base58 & EVM Hex)
│   └── web3/                     # Client RPC Validation Cloud (Base L2 & Solana)
├── proto/                        # File definisi biner (.proto)
└── go.mod                        # File dependensi Go
```

### 2.2 Aturan Penulisan Kode Go (Idiomatic Rules)

#### Error Handling

```go
// GOOD — Wajib gunakan pola eksplisit dan deskriptif
result, err := repository.FetchActiveInvoice(ctx, txID)
if err != nil {
    slog.Error("failed to retrieve transaction record",
        "tx_id", txID,
        "error", err,
    )
    return nil, fmt.Errorf("database query failure for tx %s: %w", txID, err)
}

// BAD — Menelan error tanpa logging
result, _ := repository.FetchActiveInvoice(ctx, txID)
```

#### Context Propagation

Setiap fungsi yang melakukan interaksi I/O (Database, Redis, RPC Call) **wajib** menerima `context.Context` sebagai argumen pertama:

```go
func (s *Server) BroadcastTransaction(ctx context.Context, txPayload []byte) (string, error)
```

#### Financial Data Types

Gunakan **`shopspring/decimal`** — hanya itu yang diperbolehkan untuk operasi keuangan:

```go
// GOOD — Arbitrary-precision fixed-point
grossAmount := decimal.NewFromFloat(req.AmountIdr)
takeRate := decimal.NewFromFloat(0.02)
aivoRevenue := grossAmount.Mul(takeRate).Round(2)

// BAD — float64/float32 untuk uang
aivoRevenue := grossAmount * 0.02  // STRICTLY PROHIBITED
```

### 2.3 Import Dependencies (Approved Only)

| Package | Purpose | Import Path |
|---------|---------|-------------|
| HTTP Framework | Fiber V2 | `github.com/gofiber/fiber/v2` |
| Durable Execution | DBOS SDK | `github.com/dbos-inc/dbos-transact-golang/dbos` |
| DB Driver | pgx/v5 pool | `github.com/jackc/pgx/v5/pgxpool` |
| Decimal Math | Arbitrary-precision | `github.com/shopspring/decimal` |
| Validation | go-playground/validator | `github.com/go-playground/validator/v10` |
| Observability | Sentry | `github.com/getsentry/sentry-go` |
| Redis | go-redis/v9 | `github.com/redis/go-redis/v9` |
| gRPC | google.golang.org/grpc | (proto generation) |
| x402 | x402 org SDK | `github.com/x402-foundation/x402/go` |

---

## PART 3: TYPESCRIPT / REACT (FRONTEND REQUISITES)

Berlaku untuk semua aplikasi web: `swap.aivo.sh`, `app.aivo.sh`, `investor.aivo.sh`, `admin.aivo.sh`.

### 3.1 Aturan Ketat Penulisan TypeScript

| Rule | Enforcement |
|------|-------------|
| **No `any`** | Dilarang menggunakan `any`. Gunakan `unknown` + type-guarding. |
| **Strict Null Checks** | Selalu handle `undefined` / `null` saat berinteraksi dengan payload API atau respons wallet browser. |
| **Immutability** | Gunakan `readonly` untuk state parameter yang tidak boleh diubah setelah inisialisasi. |
| **No unused variables** | Semua variabel yang dideklarasikan wajib digunakan. |

```typescript
// GOOD — Contract interface dengan readonly & discriminated union
export interface OnrampInvoice {
  readonly transactionId: string;
  readonly status: "PENDING_PAYMENT" | "PAID" | "FAILED";
  readonly grossAmountIdr: string;
  readonly paymentDetails: {
    readonly qrString?: string;
    readonly vaNumber?: string;
    readonly bankCode: string;
  };
}

// GOOD — Type-guard untuk unknown payload dari API
function isOnrampInvoice(raw: unknown): raw is OnrampInvoice {
  if (typeof raw !== "object" || raw === null) return false;
  const obj = raw as Record<string, unknown>;
  return (
    typeof obj.transactionId === "string" &&
    typeof obj.grossAmountIdr === "string" &&
    ["PENDING_PAYMENT", "PAID", "FAILED"].includes(obj.status as string)
  );
}

// BAD — any is Blocklisted
const invoice: any = response.data;
```

### 3.2 State Management & UI Synchronization

| Rule | Enforcement |
|------|-------------|
| **Global State** | Zustand sebagai mesin state global tunggal pada `swap.aivo.sh` |
| **Pure Components** | Seluruh operasi logika DOM wajib dibungkus di dalam Pure Components — pisahkan kalkulasi data dari penayangan visual |

### 3.3 Stack & Framework Constraints

| Application | Framework | Styling | Auth | State |
|-------------|-----------|---------|------|-------|
| `swap.aivo.sh` | Vite + Preact | Tailwind CSS | Wallet-only | Zustand |
| `app.aivo.sh` | Next.js 15 | Tailwind + Shadcn UI | Better-Auth | TanStack Query v5 |
| `investor.aivo.sh` | Next.js 15 | Tailwind + Shadcn UI | Better-Auth | TanStack Query v5 |
| `admin.aivo.sh` | Next.js 15 | Tailwind + Shadcn UI | WebAuthn Passkeys | TanStack Query v5 |

---

## PART 4: SECURITY & FINTECH HARD GUARDRAILS

### 4.1 Secrets & Configuration Management

| Rule | Enforcement |
|------|-------------|
| **No hardcoded credentials** | Dilarang menaruh kunci rahasia / token / password langsung di kode (`secret = "..."`). |
| **Environment variables only** | Semua parameter sensitif wajib ditarik dari `os.Getenv()` (Go) atau `process.env` (Node). |
| **.gitignore** | File `.env` wajib masuk daftar `.gitignore`. |

### 4.2 SQL Injection Prevention

Dilarang melakukan **string concatenation** untuk query SQL. Wajib gunakan **Parameterized Queries / Prepared Statements** via pgx/v5:

```go
// BAD — EXPLOIT VECTOR (SQL Injection)
query := fmt.Sprintf(
    "SELECT * FROM developer_api_keys WHERE id = '%s'",
    inputID,
)

// GOOD — IMMUTABLE TO SQL INJECTION
query := "SELECT id, organization_id, status FROM developer_api_keys WHERE id = $1"
row := pool.QueryRow(ctx, query, inputID)
```

### 4.3 Database Migration Compliance

| Rule | Enforcement |
|------|-------------|
| **No manual GUI edits** | Struktur tabel di Neon Postgres **tidak boleh** diubah manual via DBeaver/Navicat di lingkungan produksi |
| **Migrations only** | Setiap perubahan skema wajib melalui berkas migrasi `.sql` berpasangan: `000XXX_name.up.sql` + `000XXX_name.down.sql` di `db/migrations/` |
| **CI/CD execution** | Migrasi dieksekusi secara otomatis oleh pipeline CI/CD, bukan secara manual |

### 4.4 Anti-Drift Blocker Matrix

| Violation | Severity | Action |
|-----------|----------|--------|
| `float32` / `float64` untuk kalkulasi keuangan | **CRITICAL** | Tolak merge, blok CI |
| SQL query tanpa parameter binding | **CRITICAL** | Tolak merge, blok CI |
| Tipe `any` di TypeScript | **HIGH** | Tolak merge |
| Menelan error tanpa logging (`_ = err`) | **HIGH** | Tolak merge |
| Hardcoded credentials di source code | **CRITICAL** | Tolak merge, blok CI |
| Perubahan skema DB tanpa migration file | **CRITICAL** | Tolak merge |
| Penggunaan `any` di Zustand store | **MEDIUM** | Tolak merge |
| Context-less I/O function signature | **MEDIUM** | Tolak merge |

---

> **MANDATORY ENFORCEMENT:** Standar penulisan kode di atas bersifat **mengikat (LOCKED)**. AI Agent yang bertugas melakukan generasi fungsi atau review di dalam workspace ini wajib membatalkan dan menolak modifikasi yang melanggar matriks di atas. Standar kode resmi dikunci untuk proses produksi!
