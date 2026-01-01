# 🎬 Payment Orchestrator - Demo Guide

## Quick Demo (5 minutes)

This guide walks you through a complete demonstration of the Payment Orchestrator system.

### Step 1: Start the Application

```bash
cd payment-orchestrator
go run main.go
```

You should see:
```
Starting Payment Orchestrator...
Seeded provider: Stripe
Seeded provider: Plaid ACH
Seeded provider: Coinbase Commerce
Seeded provider: SWIFT Direct
Payment Orchestrator initialized successfully
API server: http://localhost:8080
Dashboard: http://localhost:8080/dashboard.html
```

### Step 2: Open the Dashboard

Visit: http://localhost:8080/dashboard.html

You'll see:
- ✅ Real-time statistics (transactions, success rate, volume)
- 📊 Payment form for creating transactions
- 📋 Transaction history table
- 🏦 Payment provider status

### Step 3: Demo Scenarios

Try these scenarios to see the routing intelligence:

#### Scenario A: Low-Cost Payment
1. Amount: `$100.00`
2. Method: `ACH Transfer`
3. Optimize: `Lowest Cost`
4. Click "Process Payment"

**Expected Result:**
- Routes to Plaid ACH (0.8% + $0.25 = $1.05 total cost)
- Routing decision shows cost comparison
- Transaction completes in ~5 seconds

#### Scenario B: Fast Payment
1. Amount: `$250.00`
2. Method: `Credit Card`
3. Optimize: `Fastest Speed`
4. Click "Process Payment"

**Expected Result:**
- Routes to Stripe (fastest at 2 seconds)
- Higher cost (2.9% + $0.30 = $7.55) but faster
- Transaction completes in ~2 seconds

#### Scenario C: High-Value Transfer
1. Amount: `$75,000.00`
2. Method: `Wire Transfer`
3. Optimize: `Highest Reliability`
4. Click "Process Payment"

**Expected Result:**
- Routes to SWIFT Direct (99% success rate)
- Cost: 0.5% + $25 = $400 total
- Transaction completes in ~8 seconds

#### Scenario D: Crypto Payment
1. Amount: `$5,000.00`
2. Method: `Cryptocurrency`
3. Optimize: `Lowest Cost`
4. From: `wallet_0xabc123`
5. To: `wallet_0xdef456`

**Expected Result:**
- Routes to Coinbase Commerce (1% = $50)
- Transaction completes in ~3 seconds
- Shows blockchain simulation

#### Scenario E: Fraud Detection
1. Amount: `$200,000.00`
2. Method: `Cryptocurrency`
3. From: `test_temp_account`
4. To: `fake_dummy_account`

**Expected Result:**
- ⚠️ High fraud score (>60%)
- May be blocked automatically
- Dashboard shows fraud risk level

### Step 4: Watch Auto-Retry in Action

The system has a ~5-8% failure rate built into mock providers. When a payment fails:

1. Watch the transaction status change to "RETRYING"
2. Retry counter increments
3. System automatically retries after delays:
   - Attempt 1: 5 seconds
   - Attempt 2: 10 seconds
   - Attempt 3: 20 seconds
   - Attempt 4: 40 seconds
   - Attempt 5: 80 seconds

Monitor retry logs by clicking transaction ID (or via API).

### Step 5: Explore the API

Run the test script:
```bash
./test_api.sh
```

This demonstrates:
- Creating transactions via API
- Different routing strategies
- Fraud detection
- Fetching transaction details
- Provider statistics

### Step 6: Monitor Provider Performance

Check the "Payment Providers" section on the dashboard to see:
- **Cost structure** for each provider
- **Processing time** averages
- **Success rates**
- **Daily volume limits**
- **Active/Inactive status**

### Step 7: Review API Documentation

Visit: http://localhost:8080/api-docs.html

Learn how to:
- Integrate the API into your application
- Handle webhooks
- Configure routing criteria
- Process different payment methods

## Key Features to Notice

### 🎯 Smart Routing

Watch how the system selects different providers based on:
- Payment amount (affects cost optimization)
- Payment method (only compatible providers)
- Optimization criteria (cost vs speed vs reliability)
- Provider availability and limits

**Example Routing Decision:**
```
Selected Stripe (priority: 10) - Lowest cost: $3.20 (2.9% + $0.30 fixed). 
Fastest processing: 2s avg. Considered 4 providers.
```

### 🛡️ Fraud Detection

Notice the fraud score on each transaction:
- Green (0-30%): Low risk
- Yellow (30-60%): Medium risk
- Red (60-100%): High risk / blocked

**Factors that increase fraud score:**
- Very high amounts (>$100k)
- Test/temp/fake account names
- Crypto payments
- Same sender/recipient

### 🔄 Auto-Retry Logic

When a transaction fails:
1. Status changes to "RETRYING"
2. Retry counter increments
3. Next retry time calculated with exponential backoff
4. System automatically retries in background
5. After 5 attempts, marks as "FAILED"

### 📊 Real-Time Dashboard

The dashboard auto-refreshes every 5 seconds showing:
- Live transaction count
- Success/failure rates
- Total processed volume
- Individual transaction details
- Provider health status

## Advanced Usage

### Testing Different Scenarios

```bash
# Cost-sensitive small payment
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 50,
    "currency": "USD",
    "method": "ACH",
    "from_account": "acct_001",
    "to_account": "acct_002",
    "routing": {"optimize_for": "COST"}
  }'

# Time-sensitive payment
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 1000,
    "currency": "USD",
    "method": "CARD",
    "from_account": "acct_001",
    "to_account": "acct_002",
    "routing": {"optimize_for": "SPEED", "max_time": 5}
  }'

# High-reliability requirement
curl -X POST http://localhost:8080/api/v1/transactions \
  -H "Content-Type: application/json" \
  -d '{
    "amount": 100000,
    "currency": "USD",
    "method": "WIRE",
    "from_account": "acct_001",
    "to_account": "acct_002",
    "routing": {"optimize_for": "RELIABILITY", "min_reliability": 0.98}
  }'
```

### Simulating Provider Failures

The mock providers have built-in failure rates:
- Stripe: 2% failure rate
- Plaid ACH: 5% failure rate
- Coinbase: 8% failure rate
- SWIFT: 1% failure rate

Process 10-20 transactions to see some fail and auto-retry.

### Monitoring Retry Status

```bash
# Get transaction details
curl http://localhost:8080/api/v1/transactions/{transaction_id}

# Get retry logs
curl http://localhost:8080/api/v1/transactions/{transaction_id}/retries
```

## What Makes This Impressive

### For Technical Reviewers

1. **Clean Architecture**
   - Separation of concerns (routing, fraud, retry)
   - Interface-based design for providers
   - Database abstraction layer

2. **Production-Ready Patterns**
   - Exponential backoff with jitter
   - Graceful shutdown handling
   - Proper error handling and logging

3. **Real-World Logic**
   - Multi-factor routing decisions
   - Provider load balancing
   - Daily limit enforcement

### For Business Stakeholders

1. **Cost Savings**
   - Automatically selects cheapest provider
   - Example: $100 payment via ACH ($1.05) vs Card ($3.20) = 67% savings

2. **Improved Reliability**
   - Auto-retry failed transactions
   - Route around provider outages
   - 99%+ ultimate success rate

3. **Risk Management**
   - Real-time fraud detection
   - Configurable risk thresholds
   - Audit trail of all decisions

4. **Developer Experience**
   - Single API for multiple providers
   - No webhook spaghetti
   - Built-in observability

## Next Steps

### Extend the PoC

1. **Add Real Providers**
   - Integrate Stripe API
   - Connect Plaid for ACH
   - Add Coinbase Commerce

2. **Enhance Features**
   - Circuit breaker pattern
   - Rate limiting
   - Reconciliation engine
   - 3D Secure support

3. **Scale Infrastructure**
   - Add PostgreSQL
   - Implement message queue
   - Add Redis caching
   - Deploy to cloud (AWS/GCP)

4. **Security & Compliance**
   - Add authentication
   - Implement webhook verification
   - Add encryption
   - PCI DSS compliance

### Business Model

Use this PoC to demonstrate:
- **For SMBs:** "Reduce payment costs by 40% with intelligent routing"
- **For Platforms:** "Process $10M+/month through a single API"
- **For Marketplaces:** "Automatic retry saves 15% of failed transactions"
- **For SaaS:** "Stop building payment logic - we handle everything"

## Troubleshooting

### Application won't start
```bash
# Check Go version
go version  # Should be 1.21+

# Download dependencies
go mod download
```

### Port already in use
```bash
# Kill process on port 8080
lsof -ti:8080 | xargs kill -9

# Or change port in main.go
```

### Database errors
```bash
# Delete and recreate database
rm payment_orchestrator.db
go run main.go
```

## Resources

- **GitHub Issues:** For bugs and feature requests
- **API Documentation:** http://localhost:8080/api-docs.html
- **Dashboard:** http://localhost:8080/dashboard.html
- **README:** Complete technical documentation

---

**🎉 Congratulations!** You now understand how a modern payment orchestration system works.

**Ready to build something amazing?** This PoC is your starting point!
