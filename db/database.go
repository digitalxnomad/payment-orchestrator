package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"payment-orchestrator/models"
)

type Database struct {
	conn *sql.DB
}

func NewDatabase(dbPath string) (*Database, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db := &Database{conn: conn}
	if err := db.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return db, nil
}

func (db *Database) createTables() error {
	schemas := []string{
		`CREATE TABLE IF NOT EXISTS transactions (
			id TEXT PRIMARY KEY,
			amount REAL NOT NULL,
			currency TEXT NOT NULL,
			method TEXT NOT NULL,
			status TEXT NOT NULL,
			provider_id TEXT NOT NULL,
			provider_txn_id TEXT,
			from_account TEXT NOT NULL,
			to_account TEXT NOT NULL,
			description TEXT,
			metadata TEXT,
			created_at TIMESTAMP NOT NULL,
			updated_at TIMESTAMP NOT NULL,
			completed_at TIMESTAMP,
			retry_count INTEGER DEFAULT 0,
			last_error TEXT,
			fraud_score REAL DEFAULT 0,
			routing_decision TEXT
		)`,
		`CREATE TABLE IF NOT EXISTS providers (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			methods TEXT NOT NULL,
			is_active BOOLEAN NOT NULL,
			priority INTEGER NOT NULL,
			cost_percent REAL NOT NULL,
			fixed_cost REAL NOT NULL,
			avg_process_time INTEGER NOT NULL,
			success_rate REAL NOT NULL,
			daily_limit REAL NOT NULL,
			current_volume REAL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS retry_logs (
			id TEXT PRIMARY KEY,
			transaction_id TEXT NOT NULL,
			attempt_number INTEGER NOT NULL,
			provider_id TEXT NOT NULL,
			error TEXT NOT NULL,
			next_retry_at TIMESTAMP NOT NULL,
			created_at TIMESTAMP NOT NULL,
			FOREIGN KEY (transaction_id) REFERENCES transactions(id)
		)`,
		`CREATE TABLE IF NOT EXISTS webhook_events (
			id TEXT PRIMARY KEY,
			provider_id TEXT NOT NULL,
			event_type TEXT NOT NULL,
			payload TEXT NOT NULL,
			signature TEXT NOT NULL,
			received_at TIMESTAMP NOT NULL,
			processed_at TIMESTAMP,
			status TEXT NOT NULL
		)`,
	}

	for _, schema := range schemas {
		if _, err := db.conn.Exec(schema); err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
	}

	return nil
}

func (db *Database) SaveTransaction(txn *models.Transaction) error {
	metadataJSON, _ := json.Marshal(txn.Metadata)
	
	query := `INSERT INTO transactions 
		(id, amount, currency, method, status, provider_id, provider_txn_id, 
		from_account, to_account, description, metadata, created_at, updated_at, 
		completed_at, retry_count, last_error, fraud_score, routing_decision)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query,
		txn.ID, txn.Amount, txn.Currency, txn.Method, txn.Status, txn.ProviderID,
		txn.ProviderTxnID, txn.FromAccount, txn.ToAccount, txn.Description,
		string(metadataJSON), txn.CreatedAt, txn.UpdatedAt, txn.CompletedAt,
		txn.RetryCount, txn.LastError, txn.FraudScore, txn.RoutingDecision)

	return err
}

func (db *Database) UpdateTransaction(txn *models.Transaction) error {
	metadataJSON, _ := json.Marshal(txn.Metadata)
	
	query := `UPDATE transactions SET 
		status = ?, provider_txn_id = ?, updated_at = ?, completed_at = ?,
		retry_count = ?, last_error = ?, fraud_score = ?
		WHERE id = ?`

	_, err := db.conn.Exec(query,
		txn.Status, txn.ProviderTxnID, txn.UpdatedAt, txn.CompletedAt,
		txn.RetryCount, txn.LastError, txn.FraudScore, txn.ID)

	return err
}

func (db *Database) GetTransaction(id string) (*models.Transaction, error) {
	query := `SELECT id, amount, currency, method, status, provider_id, provider_txn_id,
		from_account, to_account, description, metadata, created_at, updated_at, 
		completed_at, retry_count, last_error, fraud_score, routing_decision
		FROM transactions WHERE id = ?`

	var txn models.Transaction
	var metadataJSON string
	var completedAt sql.NullTime

	err := db.conn.QueryRow(query, id).Scan(
		&txn.ID, &txn.Amount, &txn.Currency, &txn.Method, &txn.Status, &txn.ProviderID,
		&txn.ProviderTxnID, &txn.FromAccount, &txn.ToAccount, &txn.Description,
		&metadataJSON, &txn.CreatedAt, &txn.UpdatedAt, &completedAt,
		&txn.RetryCount, &txn.LastError, &txn.FraudScore, &txn.RoutingDecision)

	if err != nil {
		return nil, err
	}

	if completedAt.Valid {
		txn.CompletedAt = &completedAt.Time
	}

	json.Unmarshal([]byte(metadataJSON), &txn.Metadata)

	return &txn, nil
}

func (db *Database) GetAllTransactions() ([]*models.Transaction, error) {
	query := `SELECT id, amount, currency, method, status, provider_id, provider_txn_id,
		from_account, to_account, description, metadata, created_at, updated_at, 
		completed_at, retry_count, last_error, fraud_score, routing_decision
		FROM transactions ORDER BY created_at DESC`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		var txn models.Transaction
		var metadataJSON string
		var completedAt sql.NullTime

		err := rows.Scan(
			&txn.ID, &txn.Amount, &txn.Currency, &txn.Method, &txn.Status, &txn.ProviderID,
			&txn.ProviderTxnID, &txn.FromAccount, &txn.ToAccount, &txn.Description,
			&metadataJSON, &txn.CreatedAt, &txn.UpdatedAt, &completedAt,
			&txn.RetryCount, &txn.LastError, &txn.FraudScore, &txn.RoutingDecision)

		if err != nil {
			log.Printf("Error scanning transaction: %v", err)
			continue
		}

		if completedAt.Valid {
			txn.CompletedAt = &completedAt.Time
		}

		json.Unmarshal([]byte(metadataJSON), &txn.Metadata)
		transactions = append(transactions, &txn)
	}

	return transactions, nil
}

func (db *Database) SaveProvider(provider *models.PaymentProvider) error {
	methodsJSON, _ := json.Marshal(provider.Methods)
	
	query := `INSERT OR REPLACE INTO providers 
		(id, name, methods, is_active, priority, cost_percent, fixed_cost, 
		avg_process_time, success_rate, daily_limit, current_volume)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query,
		provider.ID, provider.Name, string(methodsJSON), provider.IsActive,
		provider.Priority, provider.CostPercent, provider.FixedCost,
		provider.AvgProcessTime, provider.SuccessRate, provider.DailyLimit,
		provider.CurrentVolume)

	return err
}

func (db *Database) GetProvider(id string) (*models.PaymentProvider, error) {
	query := `SELECT id, name, methods, is_active, priority, cost_percent, fixed_cost,
		avg_process_time, success_rate, daily_limit, current_volume
		FROM providers WHERE id = ?`

	var provider models.PaymentProvider
	var methodsJSON string

	err := db.conn.QueryRow(query, id).Scan(
		&provider.ID, &provider.Name, &methodsJSON, &provider.IsActive,
		&provider.Priority, &provider.CostPercent, &provider.FixedCost,
		&provider.AvgProcessTime, &provider.SuccessRate, &provider.DailyLimit,
		&provider.CurrentVolume)

	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(methodsJSON), &provider.Methods)

	return &provider, nil
}

func (db *Database) GetAllProviders() ([]*models.PaymentProvider, error) {
	query := `SELECT id, name, methods, is_active, priority, cost_percent, fixed_cost,
		avg_process_time, success_rate, daily_limit, current_volume
		FROM providers ORDER BY priority`

	rows, err := db.conn.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var providers []*models.PaymentProvider
	for rows.Next() {
		var provider models.PaymentProvider
		var methodsJSON string

		err := rows.Scan(
			&provider.ID, &provider.Name, &methodsJSON, &provider.IsActive,
			&provider.Priority, &provider.CostPercent, &provider.FixedCost,
			&provider.AvgProcessTime, &provider.SuccessRate, &provider.DailyLimit,
			&provider.CurrentVolume)

		if err != nil {
			continue
		}

		json.Unmarshal([]byte(methodsJSON), &provider.Methods)
		providers = append(providers, &provider)
	}

	return providers, nil
}

func (db *Database) SaveRetryLog(log *models.RetryLog) error {
	query := `INSERT INTO retry_logs 
		(id, transaction_id, attempt_number, provider_id, error, next_retry_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query,
		log.ID, log.TransactionID, log.AttemptNumber, log.ProviderID,
		log.Error, log.NextRetryAt, log.CreatedAt)

	return err
}

func (db *Database) GetRetryLogs(transactionID string) ([]*models.RetryLog, error) {
	query := `SELECT id, transaction_id, attempt_number, provider_id, error, next_retry_at, created_at
		FROM retry_logs WHERE transaction_id = ? ORDER BY created_at`

	rows, err := db.conn.Query(query, transactionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []*models.RetryLog
	for rows.Next() {
		var log models.RetryLog
		err := rows.Scan(
			&log.ID, &log.TransactionID, &log.AttemptNumber, &log.ProviderID,
			&log.Error, &log.NextRetryAt, &log.CreatedAt)

		if err != nil {
			continue
		}

		logs = append(logs, &log)
	}

	return logs, nil
}

func (db *Database) SaveWebhookEvent(event *models.WebhookEvent) error {
	payloadJSON, _ := json.Marshal(event.Payload)
	
	query := `INSERT INTO webhook_events 
		(id, provider_id, event_type, payload, signature, received_at, processed_at, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := db.conn.Exec(query,
		event.ID, event.ProviderID, event.EventType, string(payloadJSON),
		event.Signature, event.ReceivedAt, event.ProcessedAt, event.Status)

	return err
}

func (db *Database) Close() error {
	return db.conn.Close()
}
