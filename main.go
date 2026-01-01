package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"payment-orchestrator/api"
	"payment-orchestrator/db"
	"payment-orchestrator/models"
	"payment-orchestrator/orchestrator"
)

func main() {
	log.Println("Starting Payment Orchestrator...")

	// Initialize database
	database, err := db.NewDatabase("./payment_orchestrator.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// Seed initial providers
	if err := seedProviders(database); err != nil {
		log.Fatalf("Failed to seed providers: %v", err)
	}

	// Initialize orchestrator
	orch, err := orchestrator.NewOrchestrator(database)
	if err != nil {
		log.Fatalf("Failed to initialize orchestrator: %v", err)
	}

	// Start retry worker
	stopChan := make(chan bool)
	go orch.StartRetryWorker(stopChan)

	// Initialize and start API server
	server := api.NewServer(orch)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Println("Shutting down gracefully...")
		stopChan <- true
		os.Exit(0)
	}()

	// Start server
	log.Println("Payment Orchestrator initialized successfully")
	log.Println("API server: http://localhost:8080")
	log.Println("Dashboard: http://localhost:8080/dashboard.html")
	log.Println("API docs: http://localhost:8080/api-docs.html")

	if err := server.Start(":8080"); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func seedProviders(database *db.Database) error {
	providers := []*models.PaymentProvider{
		{
			ID:             "stripe",
			Name:           "Stripe",
			Methods:        []models.PaymentMethod{models.MethodCard},
			IsActive:       true,
			Priority:       10,
			CostPercent:    2.9,
			FixedCost:      0.30,
			AvgProcessTime: 2,
			SuccessRate:    0.98,
			DailyLimit:     1000000,
			CurrentVolume:  0,
		},
		{
			ID:             "plaid-ach",
			Name:           "Plaid ACH",
			Methods:        []models.PaymentMethod{models.MethodACH},
			IsActive:       true,
			Priority:       8,
			CostPercent:    0.8,
			FixedCost:      0.25,
			AvgProcessTime: 5,
			SuccessRate:    0.95,
			DailyLimit:     500000,
			CurrentVolume:  0,
		},
		{
			ID:             "coinbase-commerce",
			Name:           "Coinbase Commerce",
			Methods:        []models.PaymentMethod{models.MethodCrypto, models.MethodStablecoin},
			IsActive:       true,
			Priority:       6,
			CostPercent:    1.0,
			FixedCost:      0.00,
			AvgProcessTime: 3,
			SuccessRate:    0.92,
			DailyLimit:     2000000,
			CurrentVolume:  0,
		},
		{
			ID:             "swift-direct",
			Name:           "SWIFT Direct",
			Methods:        []models.PaymentMethod{models.MethodWire},
			IsActive:       true,
			Priority:       5,
			CostPercent:    0.5,
			FixedCost:      25.00,
			AvgProcessTime: 8,
			SuccessRate:    0.99,
			DailyLimit:     10000000,
			CurrentVolume:  0,
		},
	}

	for _, provider := range providers {
		if err := database.SaveProvider(provider); err != nil {
			return err
		}
		log.Printf("Seeded provider: %s", provider.Name)
	}

	return nil
}
