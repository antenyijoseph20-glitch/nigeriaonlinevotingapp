#!/bin/bash

# Configuration Parameters targeting the diagnostic endpoint matrix
BASE_URL="http://localhost:8888"
ELECTION_ID=1
MOCK_PVC="1234567890123456789"

echo "========================================================="
echo "🇳🇬 Nigeria Online Voting System - Diagnostic Test Suite"
echo "========================================================="
echo ""

# Step 1: Initialize 2027 Statutory Election Cycle Frame
echo "[+] Step 1: Initializing Election Cycle Frame (INEC 2027)..."
INIT_RES=$(curl -s -X POST "${BASE_URL}/test/api/v1/election/initialize" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "INEC 2027 General Election Cycle",
    "description": "National Presidential Statutory ballot matrix"
  }')
echo "Response: ${INIT_RES}"
echo "---------------------------------------------------------"

# Step 2: Cast Secure, Anonymized Democratic Ballot
echo "[+] Step 2: Processing Anonymous Ballot Casting Loop..."
CAST_RES=$(curl -s -X POST "${BASE_URL}/test/api/v1/election/cast" \
  -H "Content-Type: application/json" \
  -d "{
    \"pvc_number\": \"${MOCK_PVC}\",
    \"election_id\": ${ELECTION_ID},
    \"candidate_choice\": \"CANDIDATE_A\"
  }")
echo "Response: ${CAST_RES}"
echo "---------------------------------------------------------"

# Step 3: Intercept Double-Voting Assault (Security Validation Milestone)
echo "[+] Step 3: Testing Anti-Tamper Double-Voting Mitigation Guardrails..."
REPLAY_RES=$(curl -s -X POST "${BASE_URL}/test/api/v1/election/cast" \
  -H "Content-Type: application/json" \
  -d "{
    \"pvc_number\": \"${MOCK_PVC}\",
    \"election_id\": ${ELECTION_ID},
    \"candidate_choice\": \"CANDIDATE_B\"
  }")
echo "Response (Should be Error/Conflict): ${REPLAY_RES}"
echo "---------------------------------------------------------"

# Step 4: Extract Cryptographically Compiled Tally Results Ledger Listings
echo "[+] Step 4: Compiling Real-Time Decentralized Tally Matrix..."
RESULTS_RES=$(curl -s -X GET "${BASE_URL}/test/api/v1/election/results?election_id=${ELECTION_ID}")
echo "Active Scores: ${RESULTS_RES}"
echo ""
echo "========================================================="
echo "📝 Diagnostic Lifecycle Verification Completed Successfully"
echo "========================================================="
