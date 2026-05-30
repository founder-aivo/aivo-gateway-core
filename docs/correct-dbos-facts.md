---
name: dbos-sdk-verification-may2026
description: DBOS Go SDK confirmed `dbos-transact-golang` v0.15.0, Go 1.25 min
metadata:
  type: reference
---

# DBOS SDK Verifikasi — Mei 2026

## Faktenya
- **Module path**: `github.com/dbos-inc/dbos-transact-golang`
- **Subpackage import**: `github.com/dbos-inc/dbos-transact-golang/dbos`
- **Latest stable**: v0.15.0 (per Mei 2026)
- **Minimum Go version required**: Go **1.25.0** (`go 1.25.0` di go.mod, toolchain `go1.25.10`)
- **pgx/v5**: v5.9.1 (locked)

## ⚠️Jangan Pakai(LEGACY/TIDAK ADA)
- `github.com/dbos-inc/dbos-sdk-go` → **NOT FOUND**, tidak ada di GitHub

## Sumber
- Repo: https://github.com/dbos-inc/dbos-transact-golang
- Docs: https://docs.dbos.dev/golang/programming-guide
- Install: `go get github.com/dbos-inc/dbos-transact-golang/dbos`

## Status di Project Ini (per 2026-05-29)
- `go.mod` proyek ini: Go 1.25.0, DBOS SDK BELUM ditambahkan (pending Phase 1 task)
- `main.go`: DBOS init sudah di-comment — akan di-wired saat DB ready di Phase 1

## Neon Postgres Database Credential (disimpan terpisah di aivo-infra-credentials.md)
- DATABASE_URL sudah disimpan di memory (bukan di file ini untuk keamanan)

## Digunakan di dokumen
- ARCHITECTURE_MASTER_BLUEPRINT.md (bener)
- CODING_STANDARDS.md (bener, `dbos-transact-golang/dbos`)
- TEST_SUITE_SPEC.md (bener)
- INTERNAL_API_CONTRACT_SPEC.md (hanya nama field log)
- VERSION_LOCK_STANDARD.md (bener) — **sudah menggunakan v0.15.0**
