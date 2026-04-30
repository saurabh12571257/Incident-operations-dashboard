package ingestion

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/platform"
	"github.com/saurabhdave/incident-management-system/backend/internal/repository"
	"github.com/saurabhdave/incident-management-system/backend/internal/workflow"
)

type Processor struct {
	workItems repository.WorkItemStore
	signals   repository.SignalStore
	dashboard repository.DashboardStore
	debouncer *Debouncer
	alerts    *workflow.Selector
	logger    *log.Logger
}

func NewProcessor(
	workItems repository.WorkItemStore,
	signals repository.SignalStore,
	dashboard repository.DashboardStore,
	debouncer *Debouncer,
	alerts *workflow.Selector,
	logger *log.Logger,
) *Processor {
	return &Processor{
		workItems: workItems,
		signals:   signals,
		dashboard: dashboard,
		debouncer: debouncer,
		alerts:    alerts,
		logger:    logger,
	}
}

func (p *Processor) Process(ctx context.Context, signal domain.SignalInput) error {
	alertPlan := p.alerts.Select(signal.ComponentType).Build(signal)

	item, created, err := p.resolveWorkItem(ctx, signal, alertPlan)
	if err != nil {
		return fmt.Errorf("resolve work item: %w", err)
	}

	record := domain.SignalRecord{
		WorkItemID:    item.ID,
		ComponentID:   signal.ComponentID,
		ComponentType: signal.ComponentType,
		Summary:       signal.Summary,
		Source:        signal.Source,
		ObservedAt:    signal.ObservedAt,
		Payload:       signal.Payload,
		Labels:        signal.Labels,
		Metadata:      signal.Metadata,
		CreatedAt:     time.Now().UTC(),
	}

	if err := platform.WithRetry(ctx, 3, 250*time.Millisecond, func() error {
		return p.signals.SaveSignal(ctx, record)
	}); err != nil {
		return fmt.Errorf("save signal audit record: %w", err)
	}

	if err := platform.WithRetry(ctx, 3, 250*time.Millisecond, func() error {
		return p.workItems.AggregateSignal(ctx, signal, item.Severity)
	}); err != nil {
		return fmt.Errorf("aggregate signal: %w", err)
	}

	if err := platform.WithRetry(ctx, 3, 100*time.Millisecond, func() error {
		return p.dashboard.UpsertIncident(ctx, *item)
	}); err != nil {
		return fmt.Errorf("update dashboard cache: %w", err)
	}

	p.debouncer.Register(*item)

	if created {
		p.logger.Printf(
			"alert dispatched component=%s severity=%s channel=%s strategy=%s message=%q",
			signal.ComponentID,
			alertPlan.Severity,
			alertPlan.Channel,
			alertPlan.StrategyName,
			alertPlan.Message,
		)
	}

	return nil
}

func (p *Processor) resolveWorkItem(ctx context.Context, signal domain.SignalInput, alert workflow.AlertPlan) (*domain.WorkItem, bool, error) {
	if cached, ok := p.debouncer.Lookup(signal.ComponentID); ok {
		item, err := platform.WithRetryValue(ctx, 3, 150*time.Millisecond, func() (*domain.WorkItem, error) {
			return p.workItems.IncrementSignal(ctx, cached.ID, signal.ObservedAt, signal.Summary)
		})
		if err != nil {
			return nil, false, err
		}

		return item, false, nil
	}

	item, created, err := platform.WithRetryValue2(ctx, 3, 200*time.Millisecond, func() (*domain.WorkItem, bool, error) {
		return p.workItems.EnsureActiveWorkItem(ctx, signal, alert)
	})
	if err != nil {
		return nil, false, err
	}

	if created {
		return item, true, nil
	}

	updated, err := platform.WithRetryValue(ctx, 3, 150*time.Millisecond, func() (*domain.WorkItem, error) {
		return p.workItems.IncrementSignal(ctx, item.ID, signal.ObservedAt, signal.Summary)
	})
	if err != nil {
		return nil, false, err
	}

	return updated, false, nil
}
