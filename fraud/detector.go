package fraud

import (
	"log"
	"math"
	"strings"

	"payment-orchestrator/models"
)

// FraudDetector performs basic fraud scoring
type FraudDetector struct {
	// In a real system, this would load ML models
	// For PoC, we use rule-based scoring
}

func NewFraudDetector() *FraudDetector {
	return &FraudDetector{}
}

// ScoreTransaction calculates a fraud risk score (0-1, higher = more risky)
func (f *FraudDetector) ScoreTransaction(txn *models.Transaction) float64 {
	score := 0.0

	// Amount-based rules
	score += f.scoreAmount(txn.Amount)

	// Account-based rules
	score += f.scoreAccounts(txn.FromAccount, txn.ToAccount)

	// Velocity-based rules (would need transaction history in real system)
	score += f.scoreVelocity(txn)

	// Payment method risk
	score += f.scorePaymentMethod(txn.Method)

	// Normalize to 0-1
	finalScore := math.Min(score, 1.0)

	log.Printf("Fraud score for transaction %s: %.3f", txn.ID, finalScore)

	return finalScore
}

func (f *FraudDetector) scoreAmount(amount float64) float64 {
	// High-value transactions are riskier
	switch {
	case amount > 100000:
		return 0.4
	case amount > 50000:
		return 0.3
	case amount > 10000:
		return 0.2
	case amount > 1000:
		return 0.1
	default:
		return 0.05
	}
}

func (f *FraudDetector) scoreAccounts(from, to string) float64 {
	score := 0.0

	// Check for suspicious patterns in account identifiers
	suspiciousKeywords := []string{"test", "temp", "fake", "dummy", "xxx"}

	fromLower := strings.ToLower(from)
	toLower := strings.ToLower(to)

	for _, keyword := range suspiciousKeywords {
		if strings.Contains(fromLower, keyword) || strings.Contains(toLower, keyword) {
			score += 0.2
		}
	}

	// Same account transfer (potential money laundering)
	if from == to {
		score += 0.3
	}

	return score
}

func (f *FraudDetector) scoreVelocity(txn *models.Transaction) float64 {
	// In a real system, we'd check:
	// - Number of transactions from this account in last hour/day
	// - Total volume from this account in last hour/day
	// - Geographic velocity (transactions from different locations)

	// For PoC, return a low baseline score
	return 0.05
}

func (f *FraudDetector) scorePaymentMethod(method models.PaymentMethod) float64 {
	// Different payment methods have different risk profiles
	switch method {
	case models.MethodCrypto:
		return 0.15 // Crypto has higher fraud risk
	case models.MethodCard:
		return 0.10
	case models.MethodACH:
		return 0.05
	case models.MethodWire:
		return 0.05
	case models.MethodStablecoin:
		return 0.12
	default:
		return 0.10
	}
}

// ShouldBlock returns true if the transaction should be blocked
func (f *FraudDetector) ShouldBlock(score float64) bool {
	// Block if score is above threshold
	return score > 0.85
}

// RequiresReview returns true if transaction needs manual review
func (f *FraudDetector) RequiresReview(score float64) bool {
	return score > 0.60 && score <= 0.85
}

// GetRiskLevel returns a human-readable risk level
func (f *FraudDetector) GetRiskLevel(score float64) string {
	switch {
	case score > 0.85:
		return "CRITICAL"
	case score > 0.60:
		return "HIGH"
	case score > 0.30:
		return "MEDIUM"
	case score > 0.10:
		return "LOW"
	default:
		return "MINIMAL"
	}
}
