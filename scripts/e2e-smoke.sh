#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8091}"
ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.com}"
ADMIN_PASSWORD="${ADMIN_PASSWORD:-admin123456}"

fail() { echo "FAIL: $*" >&2; exit 1; }

echo "Smoke at $BASE_URL"
curl -sf "$BASE_URL/health" | grep -q '"status":"ok"' || fail health

ADMIN_JSON=$(printf '{"email":"%s","password":"%s"}' "$ADMIN_EMAIL" "$ADMIN_PASSWORD")
ADM=$(curl -sf -X POST "$BASE_URL/api/v1/auth/admin/login" -H "Content-Type: application/json" -d "$ADMIN_JSON") || fail admin login
ATOKEN=$(echo "$ADM" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[[ -n "$ATOKEN" ]] || fail admin token

BOOK='{"title":"Smoke Book","author":"Author","price_cents":1500}'
curl -sf -X POST "$BASE_URL/api/v1/books" -H "Authorization: Bearer $ATOKEN" -H "Content-Type: application/json" -d "$BOOK" | grep -q Smoke || fail create book

EMAIL="client-$(date +%s)@example.com"
REG=$(printf '{"name":"Client","email":"%s","password":"secret123","phone":"11999999999","cep":"01310100","number":"100"}' "$EMAIL")
CLI=$(curl -sf -X POST "$BASE_URL/api/v1/auth/client/register" -H "Content-Type: application/json" -d "$REG") || fail client register
CTOKEN=$(echo "$CLI" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')

curl -sf -X POST "$BASE_URL/api/v1/purchases" -H "Authorization: Bearer $CTOKEN" -H "Content-Type: application/json" -d '{"book_id":1}' | grep -q price_cents || fail purchase
curl -sf -H "Authorization: Bearer $CTOKEN" "$BASE_URL/api/v1/clients/me/purchases" | grep -q book_id || fail history

curl -sf "$BASE_URL/api/v1/address/cep/01310100" | grep -q city || fail cep

echo "Smoke done."