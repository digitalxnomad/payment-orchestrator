#!/bin/bash

# Payment Orchestrator API Test Script
# Demonstrates all key features with curl commands

API="http://localhost:8080/api/v1"

echo "🚀 Payment Orchestrator API Test Suite"
echo "========================================"
echo ""

# Check if server is running
echo "1️⃣  Health Check..."
curl -s $API/../health | jq '.'
echo ""
echo ""

# Test 1: Cost-optimized card payment
echo "2️⃣  Test: Cost-Optimized Card Payment ($100)"
echo "Expected: Routes to best cost provider"
curl -s -X POST $API/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100.00,
    "currency": "USD",
    "method": "CARD",
    "from_account": "acct_customer_001",
    "to_account": "acct_merchant_001",
    "description": "Test payment - cost optimized",
    "routing": {
      "optimize_for": "COST"
    }
  }' | jq '.'
echo ""
echo ""

# Test 2: Speed-optimized ACH payment
echo "3️⃣  Test: Speed-Optimized ACH Payment ($500)"
echo "Expected: Routes to fastest ACH provider"
curl -s -X POST $API/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 500.00,
    "currency": "USD",
    "method": "ACH",
    "from_account": "acct_customer_002",
    "to_account": "acct_merchant_002",
    "description": "Test payment - speed optimized",
    "routing": {
      "optimize_for": "SPEED"
    }
  }' | jq '.'
echo ""
echo ""

# Test 3: High-value wire transfer
echo "4️⃣  Test: High-Value Wire Transfer ($50,000)"
echo "Expected: Routes to most reliable provider"
curl -s -X POST $API/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 50000.00,
    "currency": "USD",
    "method": "WIRE",
    "from_account": "acct_customer_003",
    "to_account": "acct_merchant_003",
    "description": "Large wire transfer",
    "routing": {
      "optimize_for": "RELIABILITY"
    }
  }' | jq '.'
echo ""
echo ""

# Test 4: Crypto payment
echo "5️⃣  Test: Cryptocurrency Payment ($1,000)"
echo "Expected: Routes to crypto provider"
curl -s -X POST $API/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 1000.00,
    "currency": "USD",
    "method": "CRYPTO",
    "from_account": "wallet_0xabc123",
    "to_account": "wallet_0xdef456",
    "description": "Crypto payment test",
    "routing": {
      "optimize_for": "COST"
    }
  }' | jq '.'
echo ""
echo ""

# Test 5: Suspicious transaction (high fraud score)
echo "6️⃣  Test: Suspicious Transaction Detection"
echo "Expected: High fraud score or blocked"
curl -s -X POST $API/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 150000.00,
    "currency": "USD",
    "method": "CRYPTO",
    "from_account": "test_temp_account",
    "to_account": "fake_account_123",
    "description": "Suspicious large crypto transfer"
  }' | jq '.'
echo ""
echo ""

# Wait a moment for processing
echo "⏳ Waiting for transactions to process..."
sleep 3
echo ""

# Get all transactions
echo "7️⃣  Fetching All Transactions..."
curl -s $API/transactions | jq '.'
echo ""
echo ""

# Get providers
echo "8️⃣  Payment Providers Status..."
curl -s $API/providers | jq '.'
echo ""
echo ""

# Get dashboard stats
echo "9️⃣  Dashboard Statistics..."
curl -s $API/dashboard/stats | jq '.'
echo ""
echo ""

echo "✅ Test suite completed!"
echo ""
echo "📊 View Dashboard: http://localhost:8080/dashboard.html"
echo "📖 View API Docs: http://localhost:8080/api-docs.html"
