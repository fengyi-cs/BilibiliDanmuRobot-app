#!/bin/bash
# smoke.sh - BDR v1 Smoke Test Suite
# Non-interactive API health check and basic endpoint validation

set -e

# Defaults
API_ADDR="${API_ADDR:-http://127.0.0.1:9876}"
API_TOKEN="${API_TOKEN:-}"
VERBOSE="${VERBOSE:-0}"

# Test counters
PASS_COUNT=0
FAIL_COUNT=0

# Colors (optional, for readability)
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# ============================================================================
# Helper Functions
# ============================================================================

usage() {
    cat <<EOF
Usage: $0 [OPTIONS]

OPTIONS:
  --addr ADDR       API base address (default: http://127.0.0.1:9876)
  --token TOKEN     API authentication token (optional)
  --verbose         Enable verbose output
  --help            Show this help message

EXAMPLES:
  $0 --addr http://127.0.0.1:9876 --token test-token
  $0 --addr http://localhost:9876

ENVIRONMENT VARIABLES:
  API_ADDR          Override default API address
  API_TOKEN         Override default token
  VERBOSE           Set to 1 for verbose output

EOF
    exit 0
}

log_info() {
    echo "[INFO] $*"
}

log_pass() {
    echo -e "${GREEN}[PASS]${NC} $*"
    PASS_COUNT=$((PASS_COUNT + 1))
}

log_fail() {
    echo -e "${RED}[FAIL]${NC} $*"
    FAIL_COUNT=$((FAIL_COUNT + 1))
}

log_verbose() {
    if [ "$VERBOSE" = "1" ]; then
        echo "[VERBOSE] $*"
    fi
}

# Perform HTTP request and return HTTP status code + response body
# Usage: http_request_with_code METHOD URL [BODY] [TOKEN]
# Returns: response body on stdout, HTTP code on last line
http_request_with_code() {
    local method="$1"
    local url="$2"
    local body="$3"
    local token="$4"
    
    local curl_args=(-s -w '\n%{http_code}' -X "$method")
    
    # Add auth header if token provided
    if [ -n "$token" ]; then
        curl_args+=(-H "Authorization: Bearer $token")
    fi
    
    # Add content-type and body if provided
    if [ -n "$body" ]; then
        curl_args+=(-H 'Content-Type: application/json' -d "$body")
    fi
    
    # Execute curl without eval
    curl "${curl_args[@]}" "$url" 2>/dev/null
}

# Extract HTTP code from response (last line)
extract_http_code() {
    tail -n1
}

# Extract response body (all but last line)
extract_body() {
    head -n-1
}

# Validate JSON from stdin
# Usage: echo "$json_str" | validate_json
# Returns: 0 if valid JSON, 1 otherwise
validate_json() {
    python3 -c "import json,sys; json.load(sys.stdin)" 2>/dev/null && return 0 || return 1
}

# ============================================================================
# Parse Arguments
# ============================================================================

while [[ $# -gt 0 ]]; do
    case $1 in
        --addr)
            API_ADDR="$2"
            shift 2
            ;;
        --token)
            API_TOKEN="$2"
            shift 2
            ;;
        --verbose)
            VERBOSE=1
            shift
            ;;
        --help)
            usage
            ;;
        *)
            echo "Unknown option: $1"
            usage
            ;;
    esac
done

# ============================================================================
# Test Suite
# ============================================================================

log_info "Starting BDR Smoke Tests"
log_info "API Address: $API_ADDR"
log_info "Token: ${API_TOKEN:-(none)}"
echo ""

# Helper function to test an endpoint
# Usage: test_endpoint TEST_NAME METHOD URL [EXPECTED_CODE]
test_endpoint() {
    local test_name="$1"
    local method="$2"
    local url="$3"
    local expected_code="${4:-200}"
    local use_token="${5:-1}"  # 1 = use token if available, 0 = no token
    
    log_info "$test_name"
    
    local token=""
    if [ "$use_token" = "1" ] && [ -n "$API_TOKEN" ]; then
        token="$API_TOKEN"
    fi
    
    # Make request
    local response
    response=$(http_request_with_code "$method" "$url" "" "$token")
    
    local http_code
    http_code=$(echo "$response" | extract_http_code)
    
    local body
    body=$(echo "$response" | extract_body)
    
    log_verbose "HTTP Code: $http_code"
    log_verbose "Body: $body"
    
    # Check HTTP code
    if [ "$http_code" = "$expected_code" ]; then
        # If 200, also validate JSON
        if [ "$http_code" = "200" ]; then
            if echo "$body" | validate_json; then
                log_pass "$test_name returned $http_code with valid JSON"
            else
                log_fail "$test_name returned $http_code but body is not valid JSON"
            fi
        else
            log_pass "$test_name returned $http_code (expected)"
        fi
    else
        log_fail "$test_name returned $http_code (expected $expected_code)"
    fi
    echo ""
}

# Test 1: Try healthz without token first
log_info "Test 1: GET /api/healthz (attempt without auth)"
response=$(http_request_with_code "GET" "$API_ADDR/api/healthz" "" "")
http_code=$(echo "$response" | extract_http_code)

if [ "$http_code" = "200" ]; then
    body=$(echo "$response" | extract_body)
    if echo "$body" | validate_json; then
        log_pass "GET /api/healthz returned 200 without token"
    else
        log_fail "GET /api/healthz returned 200 but body is not valid JSON"
    fi
elif [ "$http_code" = "401" ]; then
    # Got 401, need token
    if [ -z "$API_TOKEN" ]; then
        log_fail "GET /api/healthz returned 401 (auth required). Provide token with --token or set API_TOKEN env var"
        echo ""
        exit 1
    else
        log_info "Got 401 without token, retrying with token..."
        response=$(http_request_with_code "GET" "$API_ADDR/api/healthz" "" "$API_TOKEN")
        http_code=$(echo "$response" | extract_http_code)
        body=$(echo "$response" | extract_body)
        
        if [ "$http_code" = "200" ]; then
            if echo "$body" | validate_json; then
                log_pass "GET /api/healthz returned 200 with token"
            else
                log_fail "GET /api/healthz returned 200 but body is not valid JSON"
            fi
        else
            log_fail "GET /api/healthz returned $http_code even with token"
        fi
    fi
else
    log_fail "GET /api/healthz returned $http_code (expected 200 or 401)"
fi
echo ""

# Determine if we have auth for remaining tests
HAS_AUTH=0
if [ -n "$API_TOKEN" ]; then
    HAS_AUTH=1
fi

# Test 2: Version Endpoint
if [ "$HAS_AUTH" = "1" ]; then
    test_endpoint "Test 2: GET /api/version" "GET" "$API_ADDR/api/version" "200" "1"
else
    test_endpoint "Test 2: GET /api/version" "GET" "$API_ADDR/api/version" "200" "0"
fi

# Test 3: Instances Endpoint
if [ "$HAS_AUTH" = "1" ]; then
    test_endpoint "Test 3: GET /api/instances" "GET" "$API_ADDR/api/instances" "200" "1"
else
    test_endpoint "Test 3: GET /api/instances" "GET" "$API_ADDR/api/instances" "200" "0"
fi

# Test 4: Instances Index Endpoint
if [ "$HAS_AUTH" = "1" ]; then
    test_endpoint "Test 4: GET /api/instances/index" "GET" "$API_ADDR/api/instances/index" "200" "1"
else
    test_endpoint "Test 4: GET /api/instances/index" "GET" "$API_ADDR/api/instances/index" "200" "0"
fi

# Test 5: Auth Failure (no token)
log_info "Test 5: GET /api/healthz (without auth - should fail)"
response=$(http_request_with_code "GET" "$API_ADDR/api/healthz" "" "")
http_code=$(echo "$response" | extract_http_code)

if [ "$http_code" = "401" ]; then
    log_pass "GET /api/healthz without token returned 401 (expected)"
elif [ "$http_code" = "200" ]; then
    log_pass "GET /api/healthz without token returned 200 (auth not required)"
else
    log_fail "GET /api/healthz without token returned $http_code (expected 200 or 401)"
fi
echo ""

# ============================================================================
# Summary
# ============================================================================

echo "============================================================================"
echo "Test Summary:"
echo "  PASS: $PASS_COUNT"
echo "  FAIL: $FAIL_COUNT"
echo "============================================================================"

if [ $FAIL_COUNT -eq 0 ]; then
    echo -e "${GREEN}All tests passed!${NC}"
    exit 0
else
    echo -e "${RED}Some tests failed.${NC}"
    exit 1
fi
