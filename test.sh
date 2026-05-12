#!/bin/bash

BASE_URL="http://localhost:8080"
PASS=0
FAIL=0

test_endpoint() {
    local name="$1"
    local method="$2"
    local url="$3"
    local data="$4"
    local expected_code="$5"
    
    if [ -n "$data" ]; then
        response=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" "$url" -H "Content-Type: application/json" -d "$data")
    else
        response=$(curl -s -o /dev/null -w "%{http_code}" -X "$method" "$url")
    fi
    
    if [ "$response" = "$expected_code" ]; then
        echo "✅ $name (HTTP $response)"
        PASS=$((PASS+1))
    else
        echo "❌ $name - Attendu: $expected_code, Reçu: $response"
        FAIL=$((FAIL+1))
    fi
}

echo "=== Tests Framework JPTRACK ==="
echo ""

test_endpoint "Health check"         "GET"  "$BASE_URL/health"                         ""     "200"
test_endpoint "Readiness check"      "GET"  "$BASE_URL/ready"                          ""     "200"
test_endpoint "Metrics"              "GET"  "$BASE_URL/metrics"                        ""     "200"
test_endpoint "Création rapport"     "POST" "$BASE_URL/api/v1/reports"                 '{"vehicle_id":"VEH-12345"}' "201"
test_endpoint "Récupération rapport" "GET"  "$BASE_URL/api/v1/reports/VEH-12345"       ""     "200"
test_endpoint "Véhicule inconnu"     "GET"  "$BASE_URL/api/v1/reports/INCONNU"         ""     "404"
test_endpoint "Validation vide"      "POST" "$BASE_URL/api/v1/reports"                 '{}'   "400"
test_endpoint "JSON invalide"        "POST" "$BASE_URL/api/v1/reports"                 "bad"  "400"

echo ""
echo "=== Résultats : $PASS réussis, $FAIL échoués ==="
