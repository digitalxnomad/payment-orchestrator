package orchestrator

import (
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"payment-orchestrator/db"
	"payment-orchestrator/fraud"
	"payment-orchestrator/models"
	"payment-orchestrator/providers"
	"payment-orchestrator/retry"
	"payment-orchestrator/routing"
)

// Orchestrator coordinates the payment processing pipeline
type Orchestrator struct {
	db               *db.Database
	router           *routing.Router
	providerRegistry *providers.ProviderRegistry
	retryEngine      *retry.RetryEngine
	fraudDetector    *fraud.FraudDetector
}

func NewOrchestrator(database *db.Database) (*Orchestrator, error) {
	// Initialize provider registry
	providerRegistry := providers.NewProviderRegistry()

	// Load providers from database
	dbProviders, err := database.GetAllProviders()
	if err != nil {
		return nil, fmt.Errorf("failed to load providers: %w", err)
	}

	// Initialize router
	router := routing.NewRouter(dbProviders)

	// Initialize retry engine
	retryEngine := retry.NewRetryEngine(database, providerRegistry)

	// Initialize fraud detector
	fraudDetector := fraud.NewFraudDetector()

	return &Orchestrator{
		db:               database,
		router:           router,
		providerRegistry: providerRegistry,
		retryEngine:      retryEngine,
		fraudDetector:    fraudDetector,
	}, nil
}

// ProcessPayment orchestrates the entire payment flow
func (o *Orchestrator) ProcessPayment(req *models.CreateTransactionRequest) (*models.Transaction, error) {
	log.Printf("Processing payment: $%.2f %s via %s", req.Amount, req.Currency, req.Method)

	// Create transaction record
	txn := &models.Transaction{
		ID:          uuid.New().String(),
		Amount:      req.Amount,
		Currency:    req.Currency,
		Method:      req.Method,
		FromAccount: req.FromAccount,
		ToAccount:   req.ToAccount,
		Description: req.Description,
		Metadata:    req.Metadata,
		Status:      models.StatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		RetryCount:  0,
	}

	// Step 1: Fraud detection
	fraudScore := o.fraudDetector.ScoreTransaction(txn)
	txn.FraudScore = fraudScore

	if o.fraudDetector.ShouldBlock(fraudScore) {
		log.Printf("Transaction %s BLOCKED - fraud score: %.3f (%s)",
			txn.ID, fraudScore, o.fraudDetector.GetRiskLevel(fraudScore))
		txn.Status = models.StatusFailed
		txn.LastError = fmt.Sprintf("Transaction blocked: fraud score %.3f", fraudScore)
		o.db.SaveTransaction(txn)
		return txn, fmt.Errorf("transaction blocked due to high fraud risk")
	}

	if o.fraudDetector.RequiresReview(fraudScore) {
		log.Printf("Transaction %s requires manual review - fraud score: %.3f (%s)",
			txn.ID, fraudScore, o.fraudDetector.GetRiskLevel(fraudScore))
		// In a real system, this would go to a review queue
	}

	// Step 2: Route to best provider
	provider, decision, err := o.router.RoutePayment(req.Amount, req.Method, req.Routing)
	if err != nil {
		txn.Status = models.StatusFailed
		txn.LastError = err.Error()
		o.db.SaveTransaction(txn)
		return txn, fmt.Errorf("routing failed: %w", err)
	}

	txn.ProviderID = provider.ID
	txn.RoutingDecision = decision

	// Save initial transaction
	if err := o.db.SaveTransaction(txn); err != nil {
		return nil, fmt.Errorf("failed to save transaction: %w", err)
	}

	// Step 3: Process payment through provider
	txn.Status = models.StatusProcessing
	txn.UpdatedAt = time.Now()
	o.db.UpdateTransaction(txn)

	log.Printf("Processing transaction %s via %s", txn.ID, provider.GetName())

	// Get the actual provider implementation
	providerImpl, err := o.providerRegistry.Get(provider.ID)
	if err != nil {
		return txn, fmt.Errorf("provider not found: %w", err)
	}

	// Attempt payment processing
	if err := providerImpl.ProcessPayment(txn); err != nil {
		log.Printf("Payment processing failed for %s: %v", txn.ID, err)
		// Step 4: Handle failure with retry logic
		if retryErr := o.retryEngine.ScheduleRetry(txn, err); retryErr != nil {
			log.Printf("Failed to schedule retry: %v", retryErr)
		}
		return txn, fmt.Errorf("payment processing failed: %w", err)
	}

	// Success!
	log.Printf("Transaction %s completed successfully via %s (provider txn: %s)",
		txn.ID, provider.GetName(), txn.ProviderTxnID)

	// Update provider volume
	o.router.UpdateProviderVolume(provider.ID, req.Amount)

	// Save final transaction state
	txn.UpdatedAt = time.Now()
	if err := o.db.UpdateTransaction(txn); err != nil {
		return txn, fmt.Errorf("failed to update transaction: %w", err)
	}

	return txn, nil
}

// GetTransaction retrieves a transaction by ID
func (o *Orchestrator) GetTransaction(id string) (*models.Transaction, error) {
	return o.db.GetTransaction(id)
}

// GetAllTransactions retrieves all transactions
func (o *Orchestrator) GetAllTransactions() ([]*models.Transaction, error) {
	return o.db.GetAllTransactions()
}

// GetRetryLogs retrieves retry logs for a transaction
func (o *Orchestrator) GetRetryLogs(transactionID string) ([]*models.RetryLog, error) {
	return o.db.GetRetryLogs(transactionID)
}

// GetProviders retrieves all configured providers
func (o *Orchestrator) GetProviders() ([]*models.PaymentProvider, error) {
	return o.db.GetAllProviders()
}

// HandleWebhook processes incoming webhooks from providers
func (o *Orchestrator) HandleWebhook(event *models.WebhookEvent) error {
	log.Printf("Received webhook: %s from %s (event: %s)",
		event.ID, event.ProviderID, event.EventType)

	// Save webhook event
	event.ReceivedAt = time.Now()
	event.Status = "processing"
	if err := o.db.SaveWebhookEvent(event); err != nil {
		return fmt.Errorf("failed to save webhook: %w", err)
	}

	// Process webhook based on event type
	// In a real system, this would:
	// 1. Verify webhook signature
	// 2. Update transaction status based on event
	// 3. Trigger reconciliation
	// 4. Send notifications

	log.Printf("Webhook %s processed successfully", event.ID)
	now := time.Now()
	event.ProcessedAt = &now
	event.Status = "processed"

	return nil
}

// StartRetryWorker starts the background retry processor
func (o *Orchestrator) StartRetryWorker(stopChan <-chan bool) {
	o.retryEngine.StartRetryWorker(10*time.Second, stopChan)
}

// GetDashboardStats returns statistics for the dashboard
func (o *Orchestrator) GetDashboardStats() (map[string]interface{}, error) {
	txns, err := o.db.GetAllTransactions()
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total_transactions":     len(txns),
		"completed_transactions": 0,
		"failed_transactions":    0,
		"retrying_transactions":  0,
		"total_volume":           0.0,
		"avg_fraud_score":        0.0,
	}

	totalFraudScore := 0.0
	for _, txn := range txns {
		switch txn.Status {
		case models.StatusCompleted, models.StatusReconciled:
			stats["completed_transactions"] = stats["completed_transactions"].(int) + 1
			stats["total_volume"] = stats["total_volume"].(float64) + txn.Amount
		case models.StatusFailed:
			stats["failed_transactions"] = stats["failed_transactions"].(int) + 1
		case models.StatusRetrying:
			stats["retrying_transactions"] = stats["retrying_transactions"].(int) + 1
		}
		totalFraudScore += txn.FraudScore
	}

	if len(txns) > 0 {
		stats["avg_fraud_score"] = totalFraudScore / float64(len(txns))
	}

	return stats, nil
}
