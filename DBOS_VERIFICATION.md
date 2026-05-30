# DBOS SDK VERIFICATION REPORT
**Document ID:** AIVO-DBOS-VERIFY-2026
**Date:** 2026-05-29
**Classification:** INFRASTRUCTURE — VERIFIED FACTS
**Status:** ✅ COMPLETE

---

## 1. FINDING: Wrong Module Path in All Documents

Documents listed `github.com/dbos-inc/dbos-sdk-go` — this repo **does not exist** (404 Not Found on GitHub API).

**Correct module path:** `github.com/dbos-inc/dbos-transact-golang`

Verified via:
```bash
curl https://api.github.com/repos/dbos-inc/dbos-sdk-go
# → {"message": "Not Found", "status": 404}

curl https://api.github.com/repos/dbos-inc/dbos-transact-golang
# → 200 OK — repo exists, ID: 997681646
```

---

## 2. VERIFIED MODULE DETAILS

| Field | Value |
|-------|-------|
| **Repo** | `dbos-inc/dbos-transact-golang` |
| **Description** | Database-Backed Durable Golang Workflows |
| **Latest Release** | `v0.15.0` |
| **Go Minimum** | `go 1.25.0` (toolchain `go1.25.10`) |
| **Install** | `go get github.com/dbos-inc/dbos-transact-golang/dbos@v0.15.0` |
| **CLI** | `go install github.com/dbos-inc/dbos-transact-golang/cmd/dbos@latest` |

---

## 3. go.mod EXCERPT (v0.15.0)

```go
module github.com/dbos-inc/dbos-transact-golang

go 1.25.0
toolchain go1.25.10

require (
    github.com/jackc/pgx/v5         v5.9.1
    github.com/google/uuid          v1.6.0
    github.com/robfig/cron/v3       v3.0.1
    github.com/stretchr/testify     v1.11.1
    github.com/docker/docker        v28.5.2+incompatible
)
```

**Note:** `shopspring/decimal` is **NOT** included in DBOS SDK — must be added separately by application.

---

## 4. FILES FIXED

| File | Change |
|------|--------|
| `ARCHITECTURE_MASTER_BLUEPRINT.md` | `dbos-sdk-go/dbos` → `dbos-transact-golang/dbos` |
| `CODING_STANDARDS.md` | `dbos-sdk-go/dbos` → `dbos-transact-golang/dbos` |
| `TEST_SUITE_SPEC.md` | `dbos-sdk-go/dbos` → `dbos-transact-golang/dbos` |
| `TECHNICAL_SYSTEM_SPEC.md` | `dbos-sdk-go/dbos` → `dbos-transact-golang/dbos` |
| Old execution plans | Deleted (referenced wrong module) |

---

## 5. INSTALLED GO VERSION

```bash
$ go version
go version go1.26.2 linux/amd64
```

✅ Exceeds DBOS v0.15.0 requirement of `go 1.25.0`.

---

## 6. NEXT STEPS

1. Initialize actual Go project with `go mod init` using correct module path
2. Run `go get github.com/dbos-inc/dbos-transact-golang/dbos@v0.15.0`
3. Create execution plan for Phase 1 with verified module paths
4. Set up CI to verify import paths match VERSION_LOCK_STANDARD.md

---

*Document generated from live GitHub API verification — 2026-05-29*