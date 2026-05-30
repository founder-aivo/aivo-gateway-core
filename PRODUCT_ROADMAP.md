# STAGE-GATED PRODUCT ROADMAP: PT AIVO GLOBAL TECHNOLOGY

**Document ID:** AIVO-ROADMAP-2026-V1
**Classification:** STRICTLY CONFIDENTIAL / FOUNDER STRATEGY
**Execution Model:** Solo-Engineered / High-Leverage Tech Stack
**Timeline Constraint:** Q3 2026 – Q4 2027

---

## PART 1: ROADMAP EXECUTION FRAMEWORK

Sebagai solo-player, kesuksesan diukur dari **Time-to-Market** tanpa mengorbankan keamanan sistem keuangan. Roadmap ini menggunakan pendekatan **Stage-Gated Validation** — tidak akan membangun fitur di tahap berikutnya sebelum fitur di tahap berjalan divalidasi oleh traksi pasar atau regulatory approval.

```
[ PHASE 1: CORE INFRA ] ──► [ PHASE 2: LAUNCH & RETAIL ] ──► [ PHASE 3: SCALE B2B ] ──► [ PHASE 4: ENTERPRISE ]
   - Go + DBOS Core Monolit     - swap.aivo.sh Live           - app.aivo.sh B2B Dashboard - Cross-Border Rails (PHP)
   - Integration Xendit/Web3    - Fee 2% Flat Activated       - Embedded Widget 15KB JS   - Global Expansion & Institutional
```

| Phase | Name | Key Deliverables |
|-------|------|-----------------|
| **Phase 1** | Core Fintech Rails & Experimental Sandbox | Go + DBOS monolith, Xendit integration, Durable Execution |
| **Phase 2** | Retail Go-to-Market (B2C Swap Capture) | `swap.aivo.sh` public, 2% fee activated, legal entity |
| **Phase 3** | Multi-Tenant B2B Gateway | `app.aivo.sh` developer portal, embeddable widget `<15KB`, 1% fee |
| **Phase 4** | Trustless Transparency & Cross-Border Rails | `investor.aivo.sh`, `admin.aivo.sh`, PHP corridor, institutional readiness |

---

## PART 2: TIMELINE BLOCK PERIODE (Q3 2026 – Q4 2027)

---

### 🚀 PHASE 1: CORE FINTECH RAILS & EXPERIMENTAL SANDBOX

**Timeline:** Q3 2026 (Juli – September 2026)
**Focus:** Membangun "Pipa Penyalur" Monolit Go yang badak, mengintegrasikan Xendit, dan mengunci sistem Durable Execution DBOS.

#### Milestone 1: Arsitektur Data & Repositori Tunggal

- Inisialisasi satu repositori monolit Go 1.25+ menggunakan Fiber V2
- Setup Neon Postgres serverless + skema migrasi awal (`global_topups`)
- Koneksi aman Upstash Redis over TLS untuk rate-limiting anti-spam

#### Milestone 2: Integrasi Rel Pembayaran & Web3 Nodes

- Integrasi SDK Xendit untuk Virtual Account (VA) dan QRIS dinamis — **sandbox environment**
- Koneksi ke Validation Cloud RPC Nodes: Base L2 + Solana
- Implementasi kalkulator keuangan (`shopspring/decimal`) — pisahkan nominal kotor dan bersih

#### Milestone 3: Penguncian Logika DBOS (Durable Workflows)

- Exactly-Once Execution: callback Xendit masuk → verifikasi status → broadcast crypto via RPC → catat hash
- Pemasangan Sentry + Axiom Log-Shipper untuk auto-capture error dan telemetri

#### ✅ Quality Gate Exit Criteria

Lolos Unit Testing global **>= 85% coverage** dan sukses simulasi transfer fiat-to-crypto otomatis dari sandbox Xendit ke wallet Base/Solana lokal **tanpa state loss**.

---

### 🛒 PHASE 2: RETAIL GO-TO-MARKET (B2C SWAP CAPTURE)

**Timeline:** Q4 2026 (Oktober – Desember 2026)
**Focus:** Meluncurkan `swap.aivo.sh` untuk menghasilkan Gross Transaction Volume dan validasi revenue awal.

#### Milestone 1: Antarmuka Publik swap.aivo.sh

- Deploy UI Vite + Preact + Tailwind CSS ke Cloudflare Pages / Vercel
- Wallet Connect via Phantom API + MetaMask / WalletConnect SDK
- Validasi alamat dompet realtime dengan regex ketat (EVM: `0x` + 40 hex; Solana: Base58 32–44 chars)

#### Milestone 2: Aktivasi Mesin Monetisasi 2%

- Alihkan Xendit + RPC Nodes ke **Production / Mainnet**
- Kunci batas keras: maks **Rp 2.000.000 / transaksi** (rute swap publik, kepatuhan AML/CFT, tanpa KYC)
- Aktivasi potong komisi flat **2% otomatis** ke kas PT AIVO

#### Milestone 3: Kepatuhan Hukum & Portofolio Audit

- Deploy halaman statis `aivo.sh` + `about.aivo.sh`
- Pendaftaran izin OSS KBLI **62014**, **62015**, **63122** hingga status operasional aktif

#### ✅ Quality Gate Exit Criteria

`swap.aivo.sh` memproses **1.000 transaksi retail publik** pertama dengan tingkat kegagalan sistem **0%** (zero-dropout) dan total revenue 2% terkumpul mulus.

---

### 🏢 PHASE 3: EXPANSION TO MULTI-TENANT B2B GATEWAY

**Timeline:** Q1 – Q2 2027 (Januari – Juni 2027)
**Focus:** Membuka gerbang developer Web3, dApp, dan Studio Game via `app.aivo.sh` dengan komisi **1%**.

#### Milestone 1: Portal Developer & Manajemen API Key

- Dashboard multi-tenant `app.aivo.sh` via Better-Auth organization management
- Sistem pembuatan, pencabutan, dan enkripsi API Key otomatis (`pk_aivo_live_` & `sk_aivo_live_`)

#### Milestone 2: Rekayasa Widget Super Ringan (<15KB)

- Ekstrak antarmuka swap retail menjadi modul embeddable iframe widget
- Optimasi JS bundle **< 15KB** untuk loading instan di situs game klien
- Protokol komunikasi lintas-domain via `window.postMessage` — lempar event `AIVO_PAYMENT_SUCCESS` ke aplikasi induk

#### Milestone 3: Pembebasan Batas Transaksi Berbasis Limit Xendit

- Aktifkan rute B2B API (`api.aivo.sh`) dengan batas fleksibel: QRIS maks **Rp 5.000.000**, VA hingga **Rp 5.000.000.000**
- Kunci komisi infrastruktur flat **1%** per transaksi widget developer mitra

#### ✅ Quality Gate Exit Criteria

Minimal **5 dApp / Game Web3 eksternal** terintegrasi, aliran dana 1% masuk lancar ke kas AIVO.

---

### 📈 PHASE 4: TRUSTLESS TRANSPARENCY & CROSS-BORDER RAILS

**Timeline:** Q3 – Q4 2027 (Juli – Desember 2027)
**Focus:** Portal investor, command center terisolasi, dan ekspansi jalur fiat ke Filipina (PHP).

#### Milestone 1: Portal Investor & Command Center Admin

- **`investor.aivo.sh`**: Grafik interaktif Recharts terhubung gRPC read-only ke Neon — live GTV + profit visibility
- **`admin.aivo.sh`**: WebAuthn Passkeys / Hardware MFA sebagai pusat Circuit Breaker multi-tenant

#### Milestone 2: Ekspansi Koridor Lintas Negara (Filipina – PHP)

- Buka jalur konversi PHP via infrastruktur Xendit Philippines
- Konversi instan PHP → stablecoin di jaringan Base dan Solana

#### Milestone 3: Audit Skala Besar & Kesiapan Institusi

- Soak & Stress Testing 24 jam non-stop via k6 script otomatis
- Target **99.95% Uptime SLA** terverifikasi

#### ✅ Quality Gate Exit Criteria

Platform bertransformasi menjadi regional gateway multi-currency (**IDR + PHP**) dengan telemetri performa transparan dan real-time auditability oleh pemegang saham.

---

## PART 3: AI AGENT WORKSPACE ENFORCEMENT GUARDRAILS

> **DIREKTIF MUTLAK UNTUK OPERASIONAL GENERASI KODE:**
>
> Roadmap ini bertindak sebagai **pagar pembatas urutan waktu kerja (Time-Gated Constraint Boundaries)**. Seluruh AI Agent yang bekerja di workspace ini **TIDAK DIPERBOLEHKAN** menulis baris kode untuk fitur Phase 3 (seperti logika API Key atau pembuatan widget) sebelum seluruh fungsionalitas inti **Phase 1** (Struktur Go Monolit + DBOS + Hitung komisi dasar) berstatus:
>
> - **Fully Complete**
> - **Lolos uji integrasi lokal**
>
> | Phase | Gate | Blocker |
> |-------|------|---------|
> | Phase 2 | swap.aivo.sh live | Phase 1 must be fully integrated |
> | Phase 3 | B2B widget portal | Phase 2 must have 0% failure rate on 1,000 txns |
> | Phase 4 | Investor portal | Phase 3 must have >= 5 external dApp integrations |

**THE STRATEGIC ROADMAP IS COMMITTED AND LOCKED FOR EXECUTION.**