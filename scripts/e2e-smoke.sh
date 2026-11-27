#!/usr/bin/env bash
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8091}"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

check_json() {
  local url=$1
  local want_substr=$2
  local body
  body=$(curl -sf "$url") || fail "GET $url"
  echo "$body" | grep -q "$want_substr" || fail "GET $url — expected $want_substr, got: $body"
  echo "OK  $url"
}

check_status() {
  local url=$1
  local code
  code=$(curl -sf -o /dev/null -w "%{http_code}" "$url") || fail "GET $url"
  [[ "$code" == "200" ]] || fail "GET $url — HTTP $code"
  echo "OK  $url (HTTP 200)"
}

echo "Smoke E2E at $BASE_URL"
check_json "$BASE_URL/health" '"status":"ok"'

EMAIL="smoke-$(date +%s)@example.com"
REGISTER_BODY=$(printf '{"name":"Smoke User","email":"%s","password":"secret123"}' "$EMAIL")
REG=$(curl -sf -X POST "$BASE_URL/api/v1/auth/register" \
  -H "Content-Type: application/json" \
  -d "$REGISTER_BODY") || fail "register"
echo "$REG" | grep -q '"token"' || fail "register missing token"
TOKEN=$(echo "$REG" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[[ -n "$TOKEN" ]] || fail "could not parse token"

LOGIN_BODY=$(printf '{"email":"%s","password":"secret123"}' "$EMAIL")
LOGIN=$(curl -sf -X POST "$BASE_URL/api/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d "$LOGIN_BODY") || fail "login"
echo "$LOGIN" | grep -q '"token"' || fail "login missing token"

BOOK_BODY='{"title":"Smoke Book","author":"CI Author","publication_year":2026}'
CREATE=$(curl -sf -X POST "$BASE_URL/api/v1/books" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d "$BOOK_BODY") || fail "create book"
echo "$CREATE" | grep -q '"Smoke Book"' || fail "create book body"

check_json "$BASE_URL/api/v1/books" '"Smoke Book"'

swagger_code=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/swagger/index.html" || true)
if [[ "$swagger_code" == "200" ]]; then
  check_status "$BASE_URL/swagger/doc.json"
  check_status "$BASE_URL/swagger/index.html"
else
  echo "SKIP swagger (non-dev, HTTP $swagger_code)"
fi

echo "Smoke E2E done."