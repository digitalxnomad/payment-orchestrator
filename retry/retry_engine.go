package retry

import (
	"fmt"
	"log"
	"math"
	"time"

	"github.com/google/uuid"
	"payment-orchestrator/db"
	"payment-orchestrator/models"
	"payment-orchestrator/providers"
)

const (
	MaxRetryAttempts = 5
	BaseRetryDelay   = 5 * time.Second
	MaxRetryDelay    = 5 * time.Minute
)

type RetryEngine struct {
	db               *db.Database
	providerRegistry *providers.ProviderRegistry
}

func NewRetryEngine(database *db.Database, registry *providers.ProviderRegistry) *RetryEngine {
	return &RetryEngine{
		db:               database,
		providerRegistry: registry,
	}
}

// ScheduleRetry creates a retry log entry with exponential backoff
func (e *RetryEngine) ScheduleRetry(txn *models.Transaction, err error) error {
	if txn.RetryCount >= MaxRetryAttempts {
		log.Printf("Transaction %s has reached max retry attempts (%d)", txn.ID, MaxRetryAttempts)
		txn.Status = models.StatusFailed
		txn.UpdatedAt = time.Now()
		return e.db.UpdateTransaction(txn)
	}

	// Calculate next retry time with exponential backoff
	nextRetry := e.calculateNextRetry(txn.RetryCount)

	// Create retry log
	retryLog := &models.RetryLog{
		ID:            uuid.New().String(),
		TransactionID: txn.ID,
		AttemptNumber: txn.RetryCount + 1,
		ProviderID:    txn.ProviderID,
		Error:         err.Error(),
		NextRetryAt:   nextRetry,
		CreatedAt:     time.Now(),
	}

	if err := e.db.SaveRetryLog(retryLog); err != nil {
		return fmt.Errorf("failed to save retry log: %w", err)
	}

	// Update transaction status
	txn.Status = models.StatusRetrying
	txn.RetryCount++
	txn.LastError = err.Error()
	txn.UpdatedAt = time.Now()

	if err := e.db.UpdateTransaction(txn); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	log.Printf("Scheduled retry %d/%d for transaction %s at %s (reason: %s)",
		txn.RetryCount, MaxRetryAttempts, txn.ID, nextRetry.Format(time.RFC3339), err.Error())

	return nil
}

// ProcessRetry attempts to reprocess a failed transaction
func (e *RetryEngine) ProcessRetry(txn *models.Transaction) error {
	log.Printf("Processing retry attempt %d for transaction %s", txn.RetryCount, txn.ID)

	// Get the provider
	provider, err := e.providerRegistry.Get(txn.ProviderID)
	if err != nil {
		return fmt.Errorf("provider not found: %w", err)
	}

	// Update status to processing
	txn.Status = models.StatusProcessing
	txn.UpdatedAt = time.Now()
	e.db.UpdateTransaction(txn)

	// Attempt to process the payment
	if err := provider.ProcessPayment(txn); err != nil {
		log.Printf("Retry attempt %d failed for transaction %s: %v", txn.RetryCount, txn.ID, err)
		return e.ScheduleRetry(txn, err)
	}

	// Success!
	log.Printf("Retry successful for transaction %s after %d attempts", txn.ID, txn.RetryCount)
	txn.UpdatedAt = time.Now()
	return e.db.UpdateTransaction(txn)
}

// ProcessPendingRetries processes all transactions that are due for retry
func (e *RetryEngine) ProcessPendingRetries() error {
	// Get all retrying transactions
	allTxns, err := e.db.GetAllTransactions()
	if err != nil {
		return fmt.Errorf("failed to get transactions: %w", err)
	}

	processed := 0
	for _, txn := range allTxns {
		if txn.Status != models.StatusRetrying {
			continue
		}

		// Get the retry logs to check if it's time to retry
		retryLogs, err := e.db.GetRetryLogs(txn.ID)
		if err != nil || len(retryLogs) == 0 {
			continue
		}

		// Get the most recent retry log
		lastRetry := retryLogs[len(retryLogs)-1]

		// Check if it's time to retry
		if time.Now().After(lastRetry.NextRetryAt) {
			if err := e.ProcessRetry(txn); err != nil {
				log.Printf("Failed to process retry for %s: %v", txn.ID, err)
			}
			processed++
		}
	}

	if processed > 0 {
		log.Printf("Processed %d pending retries", processed)
	}

	return nil
}

// calculateNextRetry calculates the next retry time using exponential backoff
func (e *RetryEngine) calculateNextRetry(attempt int) time.Time {
	// Exponential backoff: base * 2^attempt
	delay := float64(BaseRetryDelay) * math.Pow(2, float64(attempt))

	// Cap at maximum delay
	if delay > float64(MaxRetryDelay) {
		delay = float64(MaxRetryDelay)
	}

	// Add jitter (±20%) to prevent thundering herd
	jitter := delay * 0.2 * (2*float64(time.Now().UnixNano()%100)/100.0 - 1)
	finalDelay := time.Duration(delay + jitter)

	return time.Now().Add(finalDelay)
}

// StartRetryWorker starts a background worker that processes retries
func (e *RetryEngine) StartRetryWorker(interval time.Duration, stopChan <-chan bool) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Starting retry worker (checking every %v)", interval)

	for {
		select {
		case <-ticker.C:
			if err := e.ProcessPendingRetries(); err != nil {
				log.Printf("Error processing retries: %v", err)
			}
		case <-stopChan:
			log.Println("Stopping retry worker")
			return
		}
	}
}
