package api

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"payment-orchestrator/models"
	"payment-orchestrator/orchestrator"
)

type Server struct {
	orchestrator *orchestrator.Orchestrator
	router       *mux.Router
}

func NewServer(orch *orchestrator.Orchestrator) *Server {
	s := &Server{
		orchestrator: orch,
		router:       mux.NewRouter(),
	}

	s.setupRoutes()
	return s
}

func (s *Server) setupRoutes() {
	// API routes
	api := s.router.PathPrefix("/api/v1").Subrouter()
	
	// Transaction endpoints
	api.HandleFunc("/transactions", s.createTransaction).Methods("POST")
	api.HandleFunc("/transactions", s.listTransactions).Methods("GET")
	api.HandleFunc("/transactions/{id}", s.getTransaction).Methods("GET")
	api.HandleFunc("/transactions/{id}/retries", s.getRetryLogs).Methods("GET")

	// Provider endpoints
	api.HandleFunc("/providers", s.listProviders).Methods("GET")

	// Webhook endpoint
	api.HandleFunc("/webhooks/{provider_id}", s.handleWebhook).Methods("POST")

	// Dashboard endpoints
	api.HandleFunc("/dashboard/stats", s.getDashboardStats).Methods("GET")

	// Health check
	s.router.HandleFunc("/health", s.healthCheck).Methods("GET")

	// Serve static files (UI)
	s.router.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))
}

func (s *Server) createTransaction(w http.ResponseWriter, r *http.Request) {
	var req models.CreateTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	txn, err := s.orchestrator.ProcessPayment(&req)
	if err != nil {
		log.Printf("Payment processing error: %v", err)
		respondJSON(w, http.StatusOK, txn) // Return transaction even on error
		return
	}

	respondJSON(w, http.StatusCreated, txn)
}

func (s *Server) listTransactions(w http.ResponseWriter, r *http.Request) {
	txns, err := s.orchestrator.GetAllTransactions()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve transactions")
		return
	}

	respondJSON(w, http.StatusOK, txns)
}

func (s *Server) getTransaction(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	txn, err := s.orchestrator.GetTransaction(id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Transaction not found")
		return
	}

	respondJSON(w, http.StatusOK, txn)
}

func (s *Server) getRetryLogs(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]

	logs, err := s.orchestrator.GetRetryLogs(id)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve retry logs")
		return
	}

	respondJSON(w, http.StatusOK, logs)
}

func (s *Server) listProviders(w http.ResponseWriter, r *http.Request) {
	providers, err := s.orchestrator.GetProviders()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve providers")
		return
	}

	respondJSON(w, http.StatusOK, providers)
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	providerID := vars["provider_id"]

	var payload map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid webhook payload")
		return
	}

	event := &models.WebhookEvent{
		ProviderID: providerID,
		EventType:  r.Header.Get("X-Event-Type"),
		Payload:    payload,
		Signature:  r.Header.Get("X-Signature"),
		Status:     "pending",
	}

	if err := s.orchestrator.HandleWebhook(event); err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to process webhook")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "processed"})
}

func (s *Server) getDashboardStats(w http.ResponseWriter, r *http.Request) {
	stats, err := s.orchestrator.GetDashboardStats()
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve stats")
		return
	}

	respondJSON(w, http.StatusOK, stats)
}

func (s *Server) healthCheck(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"status":  "healthy",
		"service": "payment-orchestrator",
	})
}

func (s *Server) Start(addr string) error {
	log.Printf("Starting API server on %s", addr)
	return http.ListenAndServe(addr, s.router)
}

// Helper functions
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}
