package providers

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"payment-orchestrator/models"
)

// PaymentProvider interface for mock implementations
type Provider interface {
	ProcessPayment(txn *models.Transaction) error
	GetID() string
	GetName() string
	SimulateWebhook(txnID string) *models.WebhookEvent
}

// MockStripeProvider simulates Stripe payment processing
type MockStripeProvider struct {
	ID           string
	SuccessRate  float64
	ProcessDelay time.Duration
}

func NewMockStripeProvider() *MockStripeProvider {
	return &MockStripeProvider{
		ID:           "stripe",
		SuccessRate:  0.98,
		ProcessDelay: 2 * time.Second,
	}
}

func (p *MockStripeProvider) GetID() string {
	return p.ID
}

func (p *MockStripeProvider) GetName() string {
	return "Stripe"
}

func (p *MockStripeProvider) ProcessPayment(txn *models.Transaction) error {
	// Simulate processing delay
	time.Sleep(p.ProcessDelay)

	// Simulate success/failure based on success rate
	if rand.Float64() > p.SuccessRate {
		return fmt.Errorf("stripe: payment declined by issuing bank")
	}

	// Assign provider transaction ID
	txn.ProviderTxnID = fmt.Sprintf("ch_%s", uuid.New().String()[:16])
	txn.Status = models.StatusCompleted
	now := time.Now()
	txn.CompletedAt = &now

	return nil
}

func (p *MockStripeProvider) SimulateWebhook(txnID string) *models.WebhookEvent {
	return &models.WebhookEvent{
		ID:         uuid.New().String(),
		ProviderID: p.ID,
		EventType:  "charge.succeeded",
		Payload: map[string]interface{}{
			"id":              txnID,
			"object":          "charge",
			"amount":          0,
			"status":          "succeeded",
			"payment_method":  "card_****4242",
		},
		Signature:  "t=123456,v1=abc123...",
		ReceivedAt: time.Now(),
		Status:     "pending",
	}
}

// MockACHProvider simulates ACH payment processing
type MockACHProvider struct {
	ID           string
	SuccessRate  float64
	ProcessDelay time.Duration
}

func NewMockACHProvider() *MockACHProvider {
	return &MockACHProvider{
		ID:           "plaid-ach",
		SuccessRate:  0.95,
		ProcessDelay: 5 * time.Second,
	}
}

func (p *MockACHProvider) GetID() string {
	return p.ID
}

func (p *MockACHProvider) GetName() string {
	return "Plaid ACH"
}

func (p *MockACHProvider) ProcessPayment(txn *models.Transaction) error {
	// Simulate longer ACH processing
	time.Sleep(p.ProcessDelay)

	// Simulate success/failure
	if rand.Float64() > p.SuccessRate {
		return fmt.Errorf("ach: insufficient funds in source account")
	}

	txn.ProviderTxnID = fmt.Sprintf("ach_%s", uuid.New().String()[:16])
	txn.Status = models.StatusCompleted
	now := time.Now()
	txn.CompletedAt = &now

	return nil
}

func (p *MockACHProvider) SimulateWebhook(txnID string) *models.WebhookEvent {
	return &models.WebhookEvent{
		ID:         uuid.New().String(),
		ProviderID: p.ID,
		EventType:  "transfer.completed",
		Payload: map[string]interface{}{
			"id":              txnID,
			"type":            "ach_transfer",
			"status":          "completed",
			"account_number":  "****6789",
		},
		Signature:  "sha256=xyz789...",
		ReceivedAt: time.Now(),
		Status:     "pending",
	}
}

// MockCryptoProvider simulates cryptocurrency payment processing
type MockCryptoProvider struct {
	ID           string
	SuccessRate  float64
	ProcessDelay time.Duration
}

func NewMockCryptoProvider() *MockCryptoProvider {
	return &MockCryptoProvider{
		ID:           "coinbase-commerce",
		SuccessRate:  0.92,
		ProcessDelay: 3 * time.Second,
	}
}

func (p *MockCryptoProvider) GetID() string {
	return p.ID
}

func (p *MockCryptoProvider) GetName() string {
	return "Coinbase Commerce"
}

func (p *MockCryptoProvider) ProcessPayment(txn *models.Transaction) error {
	// Simulate blockchain confirmation time
	time.Sleep(p.ProcessDelay)

	// Simulate success/failure
	if rand.Float64() > p.SuccessRate {
		return fmt.Errorf("crypto: transaction timeout - blockchain congestion")
	}

	txn.ProviderTxnID = fmt.Sprintf("0x%s", uuid.New().String()[:32])
	txn.Status = models.StatusCompleted
	now := time.Now()
	txn.CompletedAt = &now

	return nil
}

func (p *MockCryptoProvider) SimulateWebhook(txnID string) *models.WebhookEvent {
	return &models.WebhookEvent{
		ID:         uuid.New().String(),
		ProviderID: p.ID,
		EventType:  "charge.confirmed",
		Payload: map[string]interface{}{
			"id":              txnID,
			"type":            "crypto_payment",
			"status":          "confirmed",
			"currency":        "USDC",
			"confirmations":   6,
		},
		Signature:  "hmac-sha256=abc456...",
		ReceivedAt: time.Now(),
		Status:     "pending",
	}
}

// MockWireProvider simulates wire transfer processing
type MockWireProvider struct {
	ID           string
	SuccessRate  float64
	ProcessDelay time.Duration
}

func NewMockWireProvider() *MockWireProvider {
	return &MockWireProvider{
		ID:           "swift-direct",
		SuccessRate:  0.99,
		ProcessDelay: 8 * time.Second,
	}
}

func (p *MockWireProvider) GetID() string {
	return p.ID
}

func (p *MockWireProvider) GetName() string {
	return "SWIFT Direct"
}

func (p *MockWireProvider) ProcessPayment(txn *models.Transaction) error {
	// Simulate wire processing
	time.Sleep(p.ProcessDelay)

	// Simulate success/failure
	if rand.Float64() > p.SuccessRate {
		return fmt.Errorf("wire: beneficiary bank not reachable")
	}

	txn.ProviderTxnID = fmt.Sprintf("SWIFT%s", uuid.New().String()[:12])
	txn.Status = models.StatusCompleted
	now := time.Now()
	txn.CompletedAt = &now

	return nil
}

func (p *MockWireProvider) SimulateWebhook(txnID string) *models.WebhookEvent {
	return &models.WebhookEvent{
		ID:         uuid.New().String(),
		ProviderID: p.ID,
		EventType:  "wire.settled",
		Payload: map[string]interface{}{
			"id":              txnID,
			"type":            "wire_transfer",
			"status":          "settled",
			"swift_code":      "BOFAUS3N",
		},
		Signature:  "rsa-sha256=def789...",
		ReceivedAt: time.Now(),
		Status:     "pending",
	}
}

// ProviderRegistry manages all payment providers
type ProviderRegistry struct {
	providers map[string]Provider
}

func NewProviderRegistry() *ProviderRegistry {
	registry := &ProviderRegistry{
		providers: make(map[string]Provider),
	}

	// Register mock providers
	registry.Register(NewMockStripeProvider())
	registry.Register(NewMockACHProvider())
	registry.Register(NewMockCryptoProvider())
	registry.Register(NewMockWireProvider())

	return registry
}

func (r *ProviderRegistry) Register(provider Provider) {
	r.providers[provider.GetID()] = provider
}

func (r *ProviderRegistry) Get(providerID string) (Provider, error) {
	provider, ok := r.providers[providerID]
	if !ok {
		return nil, fmt.Errorf("provider not found: %s", providerID)
	}
	return provider, nil
}
