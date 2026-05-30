# DX/UI USER FLOW SPECIFICATION

**Document ID:** AIVO-DXUI-FLOW-2026
**Classification:** STRICTLY CONFIDENTIAL / INFRASTRUCTURE INTERFACE
**Target Matrix:** Developer Experience (DX) & End-User Experience (UI/UX)
**Status:** LOCKED / ZERO-DRIFT IMMUTABLE

---

## PART 1: OVERVIEW FLOW RELATIONSHIP

Spesifikasi ini mengatur dua gerbang interaksi utama platform AIVO:

| Flow | Gateway | Actors |
|------|---------|--------|
| **Developer Experience (DX)** | `app.aivo.sh` | dApp / Game Web3 developer, self-service integration |
| **User Interface (UI)** | `swap.aivo.sh` & Embed Widget | End-user, fiat-to-crypto instant swap |

```
[ DX FLOW: DEVELOPER ]
  Register ──► Get API Key ──► Configure Widget ──► Copy Embed Code ──┐
                                                                      │ (Pemasangan Widget)
                                                                      ▼
[ UI FLOW: END-USER ]                                        [ dApp Game Klien ]
  Select Token ──► Connect Wallet ──► Pay Fiat (Xendit) ──► Auto-Mint / Transfer Crypto
```

---

## PART 2: DEVELOPER EXPERIENCE (DX) FLOW — app.aivo.sh

Gerbang masuk bagi developer untuk mendapatkan infrastruktur API Gateway AIVO. Seluruh interface menggunakan komponen **Shadcn UI + Tailwind CSS** dengan arsitektur Next.js Server Actions.

```
[ Screen 1: Auth ] ──► [ Screen 2: Org Creation ] ──► [ Screen 3: Dashboard Hub ]
                              │                              │
                              ▼                              ├─► [ Screen 3.A: API Keys ]
                        Better-Auth Multi-Tenant             ├─► [ Screen 3.B: Widget Config ]
                        Setup (Personal / Team)              └─► [ Screen 3.C: Webhook Logs ]
```

### 2.1 Step-by-Step UI Flow

#### Screen 1: Authentication Gateway

| Property | Detail |
|----------|--------|
| **UI Layout** | Minimalist card, dark mode default, centered form |
| **User Action** | Daftar / masuk via Email atau Passkey (WebAuthn) |
| **DX Guardrail** | Proses otentikasi dikelola penuh oleh Better-Auth. Jika user baru, otomatis diarahkan ke Screen 2. |

#### Screen 2: Organization Creation Matrix

| Property | Detail |
|----------|--------|
| **UI Layout** | Form input tunggal dengan tombol primary CTA |
| **User Action** | Memasukkan nama perusahaan / studio (Contoh: "Gemini Web3 Studio") |
| **System Action** | Backend membuat `organization_id` baru di Neon Postgres dan mengunci tenant tersebut dalam sesi user |

#### Screen 3: Dashboard Core Hub

Tiga tab kontrol teknis:

##### Tab 3.A — API Keys Management

| Property | Detail |
|----------|--------|
| **UI Component** | `<Table>` — daftar key aktif, masked string (`sk_aivo_live_***`), tombol "Generate New Secret Key" |
| **User Action** | Klik Generate → modal dialog menampilkan API Key baru (one-time visibility) |
| **DX Standard** | Prefix wajib: `pk_aivo_live_` (Public Key) dan `sk_aivo_live_` (Secret Key) |

##### Tab 3.B — Widget Customizer Console

| Property | Detail |
|----------|--------|
| **UI Layout** | Split-screen — kiri: form kontrol; kanan: Live Preview Iframe |
| **Left Panel Controls** | Hex Color Pickers, default chain selector (Base/Solana), developer fee wallet address input |
| **User Action** | Ubah konfigurasi → klik "Save Config" |
| **System Action** | Data tersimpan ke Neon Postgres; widget state update instan tanpa re-compile |

##### Tab 3.C — Real-time Webhook Monitor

| Property | Detail |
|----------|--------|
| **UI Component** | Log stream dengan indikator status warna — `GET/POST`, `200 OK` hijau, `500 Error` merah |
| **System Action** | Menampilkan riwayat callback Xendit yang diteruskan AIVO ke server developer secara real-time via WebSockets / polling |

---

## PART 3: USER INTERFACE (UI) FLOW — swap.aivo.sh & EMBED WIDGET

Antarmuka penukaran uang untuk pembeli retail. Dibuat menggunakan **Vite + Preact** untuk ukuran bundel JS super kecil (`<15KB`) dan waktu muat sub-millisecond di dalam iframe klien.

```
[ Step 1: INPUT ] ──► [ Step 2: WALLET_CONNECT ] ──► [ Step 3: INVOICE_DISPLAY ]
         │                      │                            │
         ▼                      ▼                            ▼
  Input Nominal Fiat     Inject Address via            Generate VA/QRIS Data
  & Select Crypto Target Phantom / Metamask              via Xendit Rails
                                                                  │
                                                                  ▼
[ Final: SUCCESS ] ◄── [ Step 5: ON_CHAIN_MINT ] ◄── [ Step 4: PAY_LISTENING ]
         │                      ▲                            ▲
         ▼                      │                            │
  Display Tx Hash       Validation Cloud RPC          Real-time Polling
                          Broadcast Complete          via Upstash Redis Cache
```

### 3.1 Step-by-Step UI Flow

#### Step 1: Selection & Input Interface — State: `INPUT`

| Property | Detail |
|----------|--------|
| **UI Component** | Layout satu kartu menyerupai interface DEX (Uniswap / Jupiter) |
| **Input Field Atas** | Nominal Fiat (Rupiah). Dropdown pilihan negara: Indonesia 🇮🇩, Filipina 🇵🇭 |
| **Input Field Bawah** | Estimasi Crypto diterima (readonly, auto-calculated). Dropdown jaringan: Base Network (USDC) atau Solana Network (USDC) |
| **User Action** | Memasukkan angka nominal (Contoh: Rp 250.000) |
| **System Action** | Frontend mendeteksi subdomain host — `swap.aivo.sh` → 2.0% fee; embedded widget → 1.0% fee. Kalkulasi estimasi crypto via `shopspring/decimal` di backend. |

#### Step 2: Wallet Destination Binding — State: `WALLET_CONNECT`

| Property | Detail |
|----------|--------|
| **UI Component** | Tombol dinamis "Connect Wallet" atau kolom input manual |
| **User Action** | Klik tombol atau tempelkan alamat wallet non-custodial |
| **Validation Layer** | Frontend menjalankan regex validator secara instan |
| **EVM (Base)** | String wajib `0x` + 40 karakter hex (panjang total 42) |
| **Solana** | String wajib Base58, panjang 32–44 karakter |
| **Error State** | Tombol eksekusi `disabled` + label peringatan merah: "Format Alamat Wallet Tidak Valid!" |

#### Step 3: Invoice Generation Interface — State: `INVOICE_DISPLAY`

| Property | Detail |
|----------|--------|
| **UI Component** | Card berubah menjadi Invoice Drawer / Slide-over modal |
| **Countdown Timer** | 15 menit batas waktu |
| **QRIS Path** | Jika nominal <= Rp 5.000.000 dan user memilih QRIS → tampilkan gambar QRIS kode statis |
| **VA Path** | Jika nominal > Rp 5.000.000 atau bank transfer → tampilkan nomor Virtual Account (BCA/Mandiri/BNI) + tombol "Salin Nomor" |
| **User Action** | User membuka m-banking (M-BCA, Livin, dll) dan melakukan pembayaran / pemindaian |

#### Step 4: Live Processing Listeners — State: `PROCESSING`

| Property | Detail |
|----------|--------|
| **UI Component** | Animasi loading spinner halus + teks: "Menunggu Verifikasi Pembayaran Bank..." |
| **System Action** | Frontend polling setiap **3 detik** ke Upstash Redis: `GET live_tx_status:[tx_id]` |
| **State Transition** | Setelah user bayar → webhook Xendit memicu DBOS Durable Workflow → backend update key di Upstash Redis → UI: teks berubah menjadi "Pembayaran Diterima! Mengirim USDC ke Wallet Anda..." |

#### Step 5: Success Confirmation Interface — State: `SUCCESS`

| Property | Detail |
|----------|--------|
| **UI Component** | Animasi tanda centang hijau besar |
| **Display Fields** | Rincian akhir: "Berhasil Dikirim: 15.50 USDC" |
| **Secondary Action** | Tombol "Lihat Bukti Transaksi (Basescan / Solscan)" → tautan eksternal hash blockchain valid |
| **Tx Hash Display** | Hash transaksi on-chain final |

### 3.2 Widget Communication Directive (`postMessage`)

Jika transaksi berjalan di dalam iframe widget dApp partner, frontend widget **wajib** menembakkan event sukses ke aplikasi induk:

```typescript
window.parent.postMessage(
  {
    source: "aivo-embedded-gateway",
    event: "AIVO_PAYMENT_SUCCESS",
    payload: {
      idr_gross: 250000,
      crypto_emitted: 15.5,
      tx_hash: "0xabc123...",
    },
  },
  "*"
);
```

| Field | Type | Description |
|-------|------|-------------|
| `source` | `string` | Fixed: `"aivo-embedded-gateway"` |
| `event` | `string` | Fixed: `"AIVO_PAYMENT_SUCCESS"` |
| `payload.idr_gross` | `number` | Nominal fiat kotor (IDR) |
| `payload.crypto_emitted` | `number` | Jumlah crypto yang dikirim |
| `payload.tx_hash` | `string` | Hash transaksi on-chain |

---

## PART 4: STATE TRANSITION MATRIX

| Current State | Trigger | Next State | Validation Gate |
|---------------|---------|------------|-----------------|
| `INPUT` | User enters nominal + selects token | `WALLET_CONNECT` | Nominal >= Rp 10.000, token selected |
| `WALLET_CONNECT` | Valid wallet address confirmed | `INVOICE_DISPLAY` | EVM: `0x` + 40 hex chars; Solana: Base58 32–44 chars |
| `INVOICE_DISPLAY` | Payment initiated | `PROCESSING` | Invoice generated via Xendit |
| `PROCESSING` | Xendit webhook confirms payment | `ON_CHAIN_MINT` | DBOS workflow triggered, Redis key updated |
| `ON_CHAIN_MINT` | RPC broadcast confirmed | `SUCCESS` | Tx hash received from Validation Cloud |
| `SUCCESS` | User dismisses or navigates away | — | Terminal state |

---

## PART 5: ANTI-DRIFT COMPLIANCE RULES

> **MANDATORY ENFORCEMENT FOR DEVELOPING AGENTS:** Seluruh hirarki pemindahan status layar (*State Transition Matrix*) dari `INPUT` menuju `SUCCESS` wajib dijaga secara sekuensial.

| Prohibited Action | Risk |
|-------------------|------|
| Memotong validasi alamat wallet di Step 2 | Dana dikirim ke alamat hantu (*lost funds vector*) |
| Meniadakan state polling di Step 4 | User tidak mendapat konfirmasi pembayaran |
| Bypass state `PROCESSING` langsung ke `SUCCESS` | UI tidak merefleksikan status ledger yang akurat |
| Mengirim `postMessage` sebelum `SUCCESS` state | Aplikasi induk dApp partner menerima data palsu |

**All interface flows are locked. Zero drift approved.**