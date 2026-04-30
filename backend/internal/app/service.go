package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/saurabhdave/incident-management-system/backend/internal/config"
	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/ingestion"
	"github.com/saurabhdave/incident-management-system/backend/internal/metrics"
	"github.com/saurabhdave/incident-management-system/backend/internal/repository"
	"github.com/saurabhdave/incident-management-system/backend/internal/workflow"
)

type HealthReport struct {
	Status       string            `json:"status"`
	Dependencies map[string]string `json:"dependencies"`
	QueueDepth   int               `json:"queueDepth"`
	GeneratedAt  time.Time         `json:"generatedAt"`
}

type Service struct {
	cfg       config.Config
	workItems repository.WorkItemStore
	signals   repository.SignalStore
	dashboard repository.DashboardStore
	processor *ingestion.Processor
	debouncer *ingestion.Debouncer
	metrics   *metrics.Collector
	queue     chan domain.SignalInput
	limiter   *rate.Limiter
	logger    *log.Logger

	cancel context.CancelFunc
	wg     sync.WaitGroup
	once   sync.Once
}

func NewService(
	cfg config.Config,
	workItems repository.WorkItemStore,
	signals repository.SignalStore,
	dashboard repository.DashboardStore,
	logger *log.Logger,
) *Service {
	debouncer := ingestion.NewDebouncer()
	collector := metrics.NewCollector()

	return &Service{
		cfg:       cfg,
		workItems: workItems,
		signals:   signals,
		dashboard: dashboard,
		debouncer: debouncer,
		metrics:   collector,
		queue:     make(chan domain.SignalInput, cfg.IngestionQueueSize),
		limiter:   rate.NewLimiter(rate.Limit(cfg.IngestionRateLimitPerSec), cfg.IngestionRateLimitPerSec*2),
		logger:    logger,
		processor: ingestion.NewProcessor(
			workItems,
			signals,
			dashboard,
			debouncer,
			workflow.NewSelector(),
			logger,
		),
	}
}

func (s *Service) Start(ctx context.Context) error {
	if err := s.warmDashboard(ctx); err != nil {
		return err
	}

	background, cancel := context.WithCancel(context.Background())
	s.cancel = cancel

	for workerID := 0; workerID < s.cfg.IngestionWorkers; workerID++ {
		s.wg.Add(1)
		go func(id int) {
			defer s.wg.Done()

			for signal := range s.queue {
				if err := s.processor.Process(background, signal); err != nil {
					s.metrics.MarkFailed()
					s.logger.Printf("worker=%d failed to process signal component=%s error=%v", id, signal.ComponentID, err)
					continue
				}

				s.metrics.MarkProcessed()
			}
		}(workerID + 1)
	}

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.metrics.Run(background, s.logger, s.QueueDepth)
	}()

	return nil
}

func (s *Service) Shutdown(ctx context.Context) error {
	s.once.Do(func() {
		if s.cancel != nil {
			s.cancel()
		}
		close(s.queue)
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		s.wg.Wait()
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-done:
		return nil
	}
}

func (s *Service) QueueDepth() int {
	return len(s.queue)
}

func (s *Service) EnqueueSignals(signals []domain.SignalInput) (int, int, error) {
	if len(signals) == 0 {
		return 0, 0, fmt.Errorf("%w: at least one signal is required", domain.ErrValidation)
	}

	if !s.limiter.AllowN(time.Now(), len(signals)) {
		return 0, len(signals), domain.ErrRateLimited
	}

	accepted := 0
	for _, signal := range signals {
		select {
		case s.queue <- signal:
			accepted++
		default:
			s.metrics.MarkAccepted(accepted)
			return accepted, len(signals) - accepted, domain.ErrBackpressure
		}
	}

	s.metrics.MarkAccepted(accepted)
	return accepted, 0, nil
}

func (s *Service) GetDashboard(ctx context.Context) (*domain.DashboardSnapshot, error) {
	incidents, err := s.dashboard.ListActiveIncidents(ctx)
	if err != nil {
		return nil, err
	}

	if len(incidents) == 0 {
		if err := s.warmDashboard(ctx); err != nil {
			return nil, err
		}

		incidents, err = s.dashboard.ListActiveIncidents(ctx)
		if err != nil {
			return nil, err
		}
	}

	domain.SortWorkItems(incidents)

	points, err := s.workItems.ListAggregations(ctx, time.Now().UTC().Add(-s.cfg.AggregationWindow))
	if err != nil {
		return nil, err
	}

	snapshot := s.metrics.Snapshot(s.QueueDepth())
	severityCounts := map[domain.Severity]int{
		domain.SeverityP0: 0,
		domain.SeverityP1: 0,
		domain.SeverityP2: 0,
		domain.SeverityP3: 0,
	}

	for _, incident := range incidents {
		severityCounts[incident.Severity]++
	}

	return &domain.DashboardSnapshot{
		Summary: domain.DashboardSummary{
			ActiveIncidents: len(incidents),
			BySeverity:      severityCounts,
			QueueDepth:      snapshot.QueueDepth,
			SignalsPerSec:   snapshot.SignalsPerSec,
			ProcessedPerSec: snapshot.ProcessedPerSec,
			FailedWrites:    snapshot.FailedWrites,
			GeneratedAt:     snapshot.GeneratedAt,
		},
		Incidents:  incidents,
		Timeseries: points,
	}, nil
}

func (s *Service) GetIncidentDetail(ctx context.Context, workItemID string) (*domain.IncidentDetail, error) {
	item, err := s.workItems.GetWorkItem(ctx, workItemID)
	if err != nil {
		return nil, err
	}

	signals, err := s.signals.ListSignalsByWorkItem(ctx, workItemID, 300)
	if err != nil {
		return nil, err
	}

	transitions, err := s.workItems.ListTransitions(ctx, workItemID)
	if err != nil {
		return nil, err
	}

	rca, err := s.workItems.GetRCA(ctx, workItemID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}

	if errors.Is(err, domain.ErrNotFound) {
		rca = nil
	}

	return &domain.IncidentDetail{
		WorkItem:    *item,
		RCA:         rca,
		Signals:     signals,
		Transitions: transitions,
	}, nil
}

func (s *Service) SubmitRCA(ctx context.Context, workItemID string, rca domain.RCA) (*domain.RCA, *domain.WorkItem, error) {
	if err := rca.Normalize(); err != nil {
		return nil, nil, err
	}

	savedRCA, mttr, err := s.workItems.UpsertRCA(ctx, workItemID, rca)
	if err != nil {
		return nil, nil, err
	}

	item, err := s.workItems.GetWorkItem(ctx, workItemID)
	if err != nil {
		return nil, nil, err
	}

	item.MTTRMinutes = mttr

	if item.Active() {
		if err := s.dashboard.UpsertIncident(ctx, *item); err != nil {
			return nil, nil, err
		}
		s.debouncer.Register(*item)
	}

	return savedRCA, item, nil
}

func (s *Service) TransitionIncidentStatus(ctx context.Context, workItemID string, next domain.IncidentStatus) (*domain.WorkItem, error) {
	item, err := s.workItems.GetWorkItem(ctx, workItemID)
	if err != nil {
		return nil, err
	}

	if err := workflow.ValidateTransition(item.Status, next); err != nil {
		return nil, err
	}

	if next == domain.StatusClosed {
		rca, err := s.workItems.GetRCA(ctx, workItemID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, domain.ErrMissingRCA
			}

			return nil, err
		}

		if err := workflow.EnsureClosureAllowed(rca); err != nil {
			return nil, err
		}
	}

	updated, err := s.workItems.TransitionStatus(ctx, workItemID, next)
	if err != nil {
		return nil, err
	}

	if updated.Active() {
		if err := s.dashboard.UpsertIncident(ctx, *updated); err != nil {
			return nil, err
		}
		s.debouncer.Register(*updated)
	} else {
		if err := s.dashboard.RemoveIncident(ctx, updated.ID); err != nil {
			return nil, err
		}
		s.debouncer.Clear(updated.ComponentID)
	}

	return updated, nil
}

func (s *Service) Health(ctx context.Context) HealthReport {
	report := HealthReport{
		Status:       "ok",
		Dependencies: map[string]string{},
		QueueDepth:   s.QueueDepth(),
		GeneratedAt:  time.Now().UTC(),
	}

	dependencies := map[string]repository.HealthStore{
		"postgres": s.workItems,
		"mongo":    s.signals,
		"redis":    s.dashboard,
	}

	for name, dependency := range dependencies {
		dependencyCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		err := dependency.Ping(dependencyCtx)
		cancel()

		if err != nil {
			report.Status = "degraded"
			report.Dependencies[name] = err.Error()
			continue
		}

		report.Dependencies[name] = "ok"
	}

	return report
}

func (s *Service) warmDashboard(ctx context.Context) error {
	items, err := s.workItems.ListActiveWorkItems(ctx)
	if err != nil {
		return err
	}

	for _, item := range items {
		if err := s.dashboard.UpsertIncident(ctx, item); err != nil {
			return err
		}
		s.debouncer.Register(item)
	}

	return nil
}
