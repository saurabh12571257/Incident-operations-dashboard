package repository

import (
	"context"
	"time"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/workflow"
)

type HealthStore interface {
	Ping(ctx context.Context) error
}

type WorkItemStore interface {
	HealthStore
	RunMigrations(ctx context.Context, path string) error
	FindActiveByComponent(ctx context.Context, componentID string) (*domain.WorkItem, error)
	EnsureActiveWorkItem(ctx context.Context, signal domain.SignalInput, alert workflow.AlertPlan) (*domain.WorkItem, bool, error)
	IncrementSignal(ctx context.Context, workItemID string, observedAt time.Time, summary string) (*domain.WorkItem, error)
	GetWorkItem(ctx context.Context, workItemID string) (*domain.WorkItem, error)
	ListActiveWorkItems(ctx context.Context) ([]domain.WorkItem, error)
	ListTransitions(ctx context.Context, workItemID string) ([]domain.StateTransition, error)
	GetRCA(ctx context.Context, workItemID string) (*domain.RCA, error)
	UpsertRCA(ctx context.Context, workItemID string, rca domain.RCA) (*domain.RCA, *int, error)
	TransitionStatus(ctx context.Context, workItemID string, next domain.IncidentStatus) (*domain.WorkItem, error)
	AggregateSignal(ctx context.Context, signal domain.SignalInput, severity domain.Severity) error
	ListAggregations(ctx context.Context, since time.Time) ([]domain.AggregationPoint, error)
}

type SignalStore interface {
	HealthStore
	EnsureIndexes(ctx context.Context) error
	SaveSignal(ctx context.Context, signal domain.SignalRecord) error
	ListSignalsByWorkItem(ctx context.Context, workItemID string, limit int64) ([]domain.SignalRecord, error)
}

type DashboardStore interface {
	HealthStore
	UpsertIncident(ctx context.Context, item domain.WorkItem) error
	RemoveIncident(ctx context.Context, workItemID string) error
	ListActiveIncidents(ctx context.Context) ([]domain.WorkItem, error)
}
