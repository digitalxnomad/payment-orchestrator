package routing

import (
	"fmt"
	"log"
	"math"
	"sort"

	"payment-orchestrator/models"
)

type Router struct {
	providers []*models.PaymentProvider
}

func NewRouter(providers []*models.PaymentProvider) *Router {
	return &Router{
		providers: providers,
	}
}

// RoutePayment selects the best provider based on criteria
func (r *Router) RoutePayment(amount float64, method models.PaymentMethod, criteria *models.RoutingCriteria) (*models.PaymentProvider, string, error) {
	if criteria == nil {
		criteria = &models.RoutingCriteria{
			OptimizeFor: "COST",
			MaxCost:     math.MaxFloat64,
			MaxTime:     3600,
			MinReliability: 0.9,
		}
	}

	// Filter providers by method, active status, and limits
	candidates := r.filterProviders(method, amount, criteria)
	if len(candidates) == 0 {
		return nil, "", fmt.Errorf("no suitable providers found for method %s", method)
	}

	// Score and rank providers
	scored := r.scoreProviders(candidates, amount, criteria)
	if len(scored) == 0 {
		return nil, "", fmt.Errorf("no providers meet the criteria")
	}

	// Sort by score (highest first)
	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	best := scored[0]
	decision := r.explainDecision(best, scored, criteria)

	log.Printf("Routing decision: selected %s with score %.2f - %s", 
		best.provider.Name, best.score, decision)

	return best.provider, decision, nil
}

type scoredProvider struct {
	provider *models.PaymentProvider
	score    float64
	cost     float64
	time     int
}

func (r *Router) filterProviders(method models.PaymentMethod, amount float64, criteria *models.RoutingCriteria) []*models.PaymentProvider {
	var candidates []*models.PaymentProvider

	for _, p := range r.providers {
		// Check if active
		if !p.IsActive {
			continue
		}

		// Check if supports method
		if !r.supportsMethod(p, method) {
			continue
		}

		// Check daily limit
		if p.CurrentVolume+amount > p.DailyLimit {
			log.Printf("Provider %s excluded: would exceed daily limit", p.Name)
			continue
		}

		// Check minimum reliability
		if p.SuccessRate < criteria.MinReliability {
			log.Printf("Provider %s excluded: success rate %.2f below minimum %.2f", 
				p.Name, p.SuccessRate, criteria.MinReliability)
			continue
		}

		candidates = append(candidates, p)
	}

	return candidates
}

func (r *Router) supportsMethod(provider *models.PaymentProvider, method models.PaymentMethod) bool {
	for _, m := range provider.Methods {
		if m == method {
			return true
		}
	}
	return false
}

func (r *Router) scoreProviders(candidates []*models.PaymentProvider, amount float64, criteria *models.RoutingCriteria) []scoredProvider {
	var scored []scoredProvider

	for _, p := range candidates {
		cost := r.calculateCost(p, amount)
		time := p.AvgProcessTime

		// Filter by hard constraints
		if cost > criteria.MaxCost {
			log.Printf("Provider %s excluded: cost $%.2f exceeds max $%.2f", p.Name, cost, criteria.MaxCost)
			continue
		}

		if time > criteria.MaxTime {
			log.Printf("Provider %s excluded: time %ds exceeds max %ds", p.Name, time, criteria.MaxTime)
			continue
		}

		score := r.calculateScore(p, amount, cost, time, criteria)

		scored = append(scored, scoredProvider{
			provider: p,
			score:    score,
			cost:     cost,
			time:     time,
		})
	}

	return scored
}

func (r *Router) calculateCost(provider *models.PaymentProvider, amount float64) float64 {
	percentCost := amount * (provider.CostPercent / 100.0)
	return percentCost + provider.FixedCost
}

func (r *Router) calculateScore(provider *models.PaymentProvider, amount float64, cost float64, time int, criteria *models.RoutingCriteria) float64 {
	var score float64

	switch criteria.OptimizeFor {
	case "COST":
		// Lower cost = higher score (invert and normalize)
		costScore := 100.0 / (cost + 1.0)
		timeScore := 100.0 / float64(time+1)
		reliabilityScore := provider.SuccessRate * 100.0

		score = (costScore * 0.6) + (timeScore * 0.2) + (reliabilityScore * 0.2)

	case "SPEED":
		// Lower time = higher score
		costScore := 100.0 / (cost + 1.0)
		timeScore := 3600.0 / float64(time+1)
		reliabilityScore := provider.SuccessRate * 100.0

		score = (timeScore * 0.6) + (reliabilityScore * 0.3) + (costScore * 0.1)

	case "RELIABILITY":
		// Higher success rate = higher score
		reliabilityScore := provider.SuccessRate * 100.0
		timeScore := 100.0 / float64(time+1)
		costScore := 100.0 / (cost + 1.0)

		score = (reliabilityScore * 0.7) + (timeScore * 0.2) + (costScore * 0.1)

	default:
		// Balanced approach
		costScore := 100.0 / (cost + 1.0)
		timeScore := 100.0 / float64(time+1)
		reliabilityScore := provider.SuccessRate * 100.0

		score = (costScore * 0.4) + (timeScore * 0.3) + (reliabilityScore * 0.3)
	}

	// Apply priority bonus
	score += float64(provider.Priority) * 5.0

	return score
}

func (r *Router) explainDecision(best scoredProvider, all []scoredProvider, criteria *models.RoutingCriteria) string {
	reason := fmt.Sprintf("Selected %s (priority: %d) - ", best.provider.Name, best.provider.Priority)

	switch criteria.OptimizeFor {
	case "COST":
		reason += fmt.Sprintf("Lowest cost: $%.2f (%.2f%% + $%.2f fixed). ", 
			best.cost, best.provider.CostPercent, best.provider.FixedCost)
	case "SPEED":
		reason += fmt.Sprintf("Fastest processing: %ds avg. ", best.time)
	case "RELIABILITY":
		reason += fmt.Sprintf("Highest reliability: %.1f%% success rate. ", best.provider.SuccessRate*100)
	default:
		reason += fmt.Sprintf("Best balance: $%.2f cost, %ds time, %.1f%% reliability. ", 
			best.cost, best.time, best.provider.SuccessRate*100)
	}

	if len(all) > 1 {
		reason += fmt.Sprintf("Considered %d providers.", len(all))
	}

	return reason
}

// UpdateProviderVolume updates the current volume for a provider
func (r *Router) UpdateProviderVolume(providerID string, amount float64) {
	for _, p := range r.providers {
		if p.ID == providerID {
			p.CurrentVolume += amount
			break
		}
	}
}

// ResetDailyVolumes resets all provider volumes (call this daily)
func (r *Router) ResetDailyVolumes() {
	for _, p := range r.providers {
		p.CurrentVolume = 0
	}
	log.Println("Reset all provider daily volumes")
}
