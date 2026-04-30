package workflow

import (
	"fmt"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
)

type AlertPlan struct {
	Severity     domain.Severity `json:"severity"`
	Channel      string          `json:"channel"`
	StrategyName string          `json:"strategyName"`
	Message      string          `json:"message"`
}

type Strategy interface {
	Build(signal domain.SignalInput) AlertPlan
}

type Selector struct {
	strategies map[domain.ComponentType]Strategy
	fallback   Strategy
}

func NewSelector() *Selector {
	fallback := defaultStrategy{}

	return &Selector{
		fallback: fallback,
		strategies: map[domain.ComponentType]Strategy{
			domain.ComponentRDBMS: criticalDatabaseStrategy{},
			domain.ComponentCache: cacheStrategy{},
			domain.ComponentAPI:   apiStrategy{},
			domain.ComponentMCP:   apiStrategy{},
		},
	}
}

func (s *Selector) Select(componentType domain.ComponentType) Strategy {
	if strategy, ok := s.strategies[componentType]; ok {
		return strategy
	}

	return s.fallback
}

type criticalDatabaseStrategy struct{}

func (criticalDatabaseStrategy) Build(signal domain.SignalInput) AlertPlan {
	return AlertPlan{
		Severity:     domain.SeverityP0,
		Channel:      "pagerduty-primary",
		StrategyName: "critical-database",
		Message:      fmt.Sprintf("P0 database failure on %s: %s", signal.ComponentID, signal.Summary),
	}
}

type cacheStrategy struct{}

func (cacheStrategy) Build(signal domain.SignalInput) AlertPlan {
	return AlertPlan{
		Severity:     domain.SeverityP2,
		Channel:      "slack-cache-ops",
		StrategyName: "cache-degradation",
		Message:      fmt.Sprintf("P2 cache issue on %s: %s", signal.ComponentID, signal.Summary),
	}
}

type apiStrategy struct{}

func (apiStrategy) Build(signal domain.SignalInput) AlertPlan {
	return AlertPlan{
		Severity:     domain.SeverityP1,
		Channel:      "slack-runtime",
		StrategyName: "runtime-service",
		Message:      fmt.Sprintf("P1 runtime incident on %s: %s", signal.ComponentID, signal.Summary),
	}
}

type defaultStrategy struct{}

func (defaultStrategy) Build(signal domain.SignalInput) AlertPlan {
	return AlertPlan{
		Severity:     domain.SeverityP2,
		Channel:      "slack-ops",
		StrategyName: "default-ops",
		Message:      fmt.Sprintf("P2 incident on %s: %s", signal.ComponentID, signal.Summary),
	}
}
