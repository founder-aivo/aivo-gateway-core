#!/usr/bin/env bash
# Smoke test for AIVO Gateway API (local or staging).
# Usage: ./scripts/smoke_api.sh [BASE_URL] [API_KEY]
set -euo pipefail

BASE_URL="${1:-http://127.0.0.1:3000}"
API_KEY="${2:-pk_aivo_test_devlocal00000000000001}"

echo "==> Smoke test against ${BASE_URL}"

curl -sf "${BASE_URL}/health" | head -c 200
echo ""
echo "  OK /health"

curl -sf "${BASE_URL}/ready" | head -c 200
echo ""
echo "  OK /ready"

# Auth: list bank accounts (empty list is fine)
HTTP=$(curl -s -o /tmp/aivo_smoke_accounts.json -w "%{http_code}" \
  -H "X-API-Key: ${API_KEY}" \
  "${BASE_URL}/v1/offramp/accounts")
if [[ "${HTTP}" != "200" ]]; then
  echo "  FAIL GET /v1/offramp/accounts HTTP ${HTTP}"
  cat /tmp/aivo_smoke_accounts.json
  exit 1
fi
echo "  OK GET /v1/offramp/accounts (HTTP ${HTTP})"

# Transaction status with bogus id → expect 404
HTTP=$(curl -s -o /tmp/aivo_smoke_tx.json -w "%{http_code}" \
  -H "X-API-Key: ${API_KEY}" \
  "${BASE_URL}/v1/transactions/tx_aivo_smoke_missing/status")
if [[ "${HTTP}" != "404" ]]; then
  echo "  WARN GET transaction status HTTP ${HTTP} (expected 404)"
else
  echo "  OK GET /v1/transactions/:id/status (404 for missing tx)"
fi

# x402 payment-required
HTTP=$(curl -s -o /dev/null -w "%{http_code}" \
  "${BASE_URL}/v1/x402/payment-required?amount_idr=50000")
if [[ "${HTTP}" != "200" && "${HTTP}" != "402" ]]; then
  echo "  WARN GET x402/payment-required HTTP ${HTTP}"
else
  echo "  OK GET /v1/x402/payment-required (HTTP ${HTTP})"
fi

echo "==> Smoke test passed"
