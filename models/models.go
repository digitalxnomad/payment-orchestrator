package models

import (
	"time"
)

// PaymentMethod represents different payment rails
type PaymentMethod string

const (
	MethodCard        PaymentMethod = "CARD"
	MethodACH         PaymentMethod = "ACH"
	MethodWire        PaymentMethod = "WIRE"
	MethodCrypto      PaymentMethod = "CRYPTO"
	MethodStablecoin  PaymentMethod = "STABLECOIN"
)

// TransactionStatus represents the current state of a transaction
type TransactionStatus string

const (
	StatusPending     TransactionStatus = "PENDING"
	StatusProcessing  TransactionStatus = "PROCESSING"
	StatusCompleted   TransactionStatus = "COMPLETED"
	StatusFailed      TransactionStatus = "FAILED"
	StatusRetrying    TransactionStatus = "RETRYING"
	StatusReconciled  TransactionStatus = "RECONCILED"
)

// Transaction represents a payment transaction
type Transaction struct {
	ID              string            `json:"id"`
	Amount          float64           `json:"amount"`
	Currency        string            `json:"currency"`
	Method          PaymentMethod     `json:"method"`
	Status          TransactionStatus `json:"status"`
	ProviderID      string            `json:"provider_id"`
	ProviderTxnID   string            `json:"provider_txn_id,omitempty"`
	FromAccount     string            `json:"from_account"`
	ToAccount       string            `json:"to_account"`
	Description     string            `json:"description,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
	CompletedAt     *time.Time        `json:"completed_at,omitempty"`
	RetryCount      int               `json:"retry_count"`
	LastError       string            `json:"last_error,omitempty"`
	FraudScore      float64           `json:"fraud_score,omitempty"`
	RoutingDecision string            `json:"routing_decision,omitempty"`
}

// PaymentProvider represents a payment service provider
type PaymentProvider struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Methods         []PaymentMethod `json:"methods"`
	IsActive        bool          `json:"is_active"`
	Priority        int           `json:"priority"`
	CostPercent     float64       `json:"cost_percent"`     // Transaction fee %
	FixedCost       float64       `json:"fixed_cost"`       // Fixed fee per transaction
	AvgProcessTime  int           `json:"avg_process_time"` // In seconds
	SuccessRate     float64       `json:"success_rate"`     // 0-1
	DailyLimit      float64       `json:"daily_limit"`
	CurrentVolume   float64       `json:"current_volume"`
}

// RetryLog tracks retry attempts for failed transactions
type RetryLog struct {
	ID            string    `json:"id"`
	TransactionID string    `json:"transaction_id"`
	AttemptNumber int       `json:"attempt_number"`
	ProviderID    string    `json:"provider_id"`
	Error         string    `json:"error"`
	NextRetryAt   time.Time `json:"next_retry_at"`
	CreatedAt     time.Time `json:"created_at"`
}

// WebhookEvent represents an incoming webhook from a provider
type WebhookEvent struct {
	ID           string                 `json:"id"`
	ProviderID   string                 `json:"provider_id"`
	EventType    string                 `json:"event_type"`
	Payload      map[string]interface{} `json:"payload"`
	Signature    string                 `json:"signature"`
	ReceivedAt   time.Time              `json:"received_at"`
	ProcessedAt  *time.Time             `json:"processed_at,omitempty"`
	Status       string                 `json:"status"`
}

// RoutingCriteria defines how to select a provider
type RoutingCriteria struct {
	OptimizeFor string  // "COST", "SPEED", "RELIABILITY"
	MaxCost     float64 // Maximum acceptable cost
	MaxTime     int     // Maximum acceptable time in seconds
	MinReliability float64 // Minimum success rate
}

// CreateTransactionRequest is the API request to create a new transaction
type CreateTransactionRequest struct {
	Amount      float64           `json:"amount"`
	Currency    string            `json:"currency"`
	Method      PaymentMethod     `json:"method,omitempty"`
	FromAccount string            `json:"from_account"`
	ToAccount   string            `json:"to_account"`
	Description string            `json:"description,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	Routing     *RoutingCriteria  `json:"routing,omitempty"`
}
