package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
	"github.com/saurabhdave/incident-management-system/backend/internal/repository"
	"github.com/saurabhdave/incident-management-system/backend/internal/workflow"
)

type Store struct {
	pool *pgxpool.Pool
}

var _ repository.WorkItemStore = (*Store)(nil)

func NewStore(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}

	return &Store{pool: pool}, nil
}

func (s *Store) Close() {
	s.pool.Close()
}

func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) RunMigrations(ctx context.Context, path string) error {
	contents, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", path, err)
	}

	if _, err := s.pool.Exec(ctx, string(contents)); err != nil {
		return fmt.Errorf("run postgres migration: %w", err)
	}

	return nil
}

func (s *Store) FindActiveByComponent(ctx context.Context, componentID string) (*domain.WorkItem, error) {
	row := s.pool.QueryRow(
		ctx,
		`SELECT id, component_id, component_type, title, summary, severity, status, alert_channel,
		        alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		        created_at, updated_at
		   FROM work_items
		  WHERE component_id = $1 AND status <> 'CLOSED'
		  ORDER BY created_at DESC
		  LIMIT 1`,
		componentID,
	)

	item, err := scanWorkItem(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	return item, nil
}

func (s *Store) EnsureActiveWorkItem(ctx context.Context, signal domain.SignalInput, alert workflow.AlertPlan) (*domain.WorkItem, bool, error) {
	active, err := s.FindActiveByComponent(ctx, signal.ComponentID)
	if err == nil {
		return active, false, nil
	}

	if !errors.Is(err, domain.ErrNotFound) {
		return nil, false, err
	}

	id := uuid.NewString()
	row := s.pool.QueryRow(
		ctx,
		`INSERT INTO work_items (
			id, component_id, component_type, title, summary, severity, status,
			alert_channel, alert_strategy, signal_count, first_signal_at, last_signal_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'OPEN', $7, $8, 1, $9, $9)
		RETURNING id, component_id, component_type, title, summary, severity, status, alert_channel,
		          alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		          created_at, updated_at`,
		id,
		signal.ComponentID,
		signal.ComponentType,
		buildTitle(signal),
		signal.Summary,
		alert.Severity,
		alert.Channel,
		alert.StrategyName,
		signal.ObservedAt,
	)

	item, err := scanWorkItem(row)
	if err == nil {
		return item, true, nil
	}

	if strings.Contains(err.Error(), "uq_work_items_active_component") {
		active, lookupErr := s.FindActiveByComponent(ctx, signal.ComponentID)
		if lookupErr != nil {
			return nil, false, lookupErr
		}

		return active, false, nil
	}

	return nil, false, err
}

func (s *Store) IncrementSignal(ctx context.Context, workItemID string, observedAt time.Time, summary string) (*domain.WorkItem, error) {
	row := s.pool.QueryRow(
		ctx,
		`UPDATE work_items
		    SET signal_count = signal_count + 1,
		        last_signal_at = GREATEST(last_signal_at, $2),
		        summary = $3,
		        updated_at = NOW()
		  WHERE id = $1
		RETURNING id, component_id, component_type, title, summary, severity, status, alert_channel,
		          alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		          created_at, updated_at`,
		workItemID,
		observedAt,
		summary,
	)

	item, err := scanWorkItem(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	return item, nil
}

func (s *Store) GetWorkItem(ctx context.Context, workItemID string) (*domain.WorkItem, error) {
	row := s.pool.QueryRow(
		ctx,
		`SELECT id, component_id, component_type, title, summary, severity, status, alert_channel,
		        alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		        created_at, updated_at
		   FROM work_items
		  WHERE id = $1`,
		workItemID,
	)

	item, err := scanWorkItem(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	return item, nil
}

func (s *Store) ListActiveWorkItems(ctx context.Context) ([]domain.WorkItem, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT id, component_id, component_type, title, summary, severity, status, alert_channel,
		        alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		        created_at, updated_at
		   FROM work_items
		  WHERE status <> 'CLOSED'`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]domain.WorkItem, 0)
	for rows.Next() {
		item, err := scanWorkItem(rows)
		if err != nil {
			return nil, err
		}

		items = append(items, *item)
	}

	return items, rows.Err()
}

func (s *Store) ListTransitions(ctx context.Context, workItemID string) ([]domain.StateTransition, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT work_item_id, from_status, to_status, changed_at
		   FROM work_item_transitions
		  WHERE work_item_id = $1
		  ORDER BY changed_at ASC`,
		workItemID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transitions := make([]domain.StateTransition, 0)
	for rows.Next() {
		var transition domain.StateTransition
		if err := rows.Scan(&transition.WorkItemID, &transition.FromStatus, &transition.ToStatus, &transition.ChangedAt); err != nil {
			return nil, err
		}

		transitions = append(transitions, transition)
	}

	return transitions, rows.Err()
}

func (s *Store) GetRCA(ctx context.Context, workItemID string) (*domain.RCA, error) {
	row := s.pool.QueryRow(
		ctx,
		`SELECT id, work_item_id, incident_start, incident_end, category, fix_applied,
		        prevention_steps, submitted_at, updated_at
		   FROM rcas
		  WHERE work_item_id = $1`,
		workItemID,
	)

	rca, err := scanRCA(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	return rca, nil
}

func (s *Store) UpsertRCA(ctx context.Context, workItemID string, rca domain.RCA) (*domain.RCA, *int, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	var firstSignalAt time.Time
	if err := tx.QueryRow(ctx, `SELECT first_signal_at FROM work_items WHERE id = $1`, workItemID).Scan(&firstSignalAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, domain.ErrNotFound
		}

		return nil, nil, err
	}

	submittedAt := time.Now().UTC()
	mttrMinutes := int(submittedAt.Sub(firstSignalAt).Minutes())
	if mttrMinutes < 0 {
		mttrMinutes = 0
	}

	row := tx.QueryRow(
		ctx,
		`INSERT INTO rcas (
			id, work_item_id, incident_start, incident_end, category, fix_applied,
			prevention_steps, submitted_at, updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		ON CONFLICT (work_item_id) DO UPDATE
		    SET incident_start = EXCLUDED.incident_start,
		        incident_end = EXCLUDED.incident_end,
		        category = EXCLUDED.category,
		        fix_applied = EXCLUDED.fix_applied,
		        prevention_steps = EXCLUDED.prevention_steps,
		        submitted_at = EXCLUDED.submitted_at,
		        updated_at = EXCLUDED.updated_at
		RETURNING id, work_item_id, incident_start, incident_end, category, fix_applied,
		          prevention_steps, submitted_at, updated_at`,
		uuid.NewString(),
		workItemID,
		rca.IncidentStart,
		rca.IncidentEnd,
		rca.Category,
		rca.FixApplied,
		rca.PreventionSteps,
		submittedAt,
	)

	savedRCA, err := scanRCA(row)
	if err != nil {
		return nil, nil, err
	}

	if _, err := tx.Exec(
		ctx,
		`UPDATE work_items
		    SET mttr_minutes = $2,
		        updated_at = NOW()
		  WHERE id = $1`,
		workItemID,
		mttrMinutes,
	); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return savedRCA, &mttrMinutes, nil
}

func (s *Store) TransitionStatus(ctx context.Context, workItemID string, next domain.IncidentStatus) (*domain.WorkItem, error) {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var current domain.IncidentStatus
	if err := tx.QueryRow(ctx, `SELECT status FROM work_items WHERE id = $1`, workItemID).Scan(&current); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrNotFound
		}

		return nil, err
	}

	row := tx.QueryRow(
		ctx,
		`UPDATE work_items
		    SET status = $2,
		        updated_at = NOW()
		  WHERE id = $1
		RETURNING id, component_id, component_type, title, summary, severity, status, alert_channel,
		          alert_strategy, signal_count, first_signal_at, last_signal_at, mttr_minutes,
		          created_at, updated_at`,
		workItemID,
		next,
	)

	item, err := scanWorkItem(row)
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(
		ctx,
		`INSERT INTO work_item_transitions (work_item_id, from_status, to_status)
		 VALUES ($1, $2, $3)`,
		workItemID,
		current,
		next,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return item, nil
}

func (s *Store) AggregateSignal(ctx context.Context, signal domain.SignalInput, severity domain.Severity) error {
	bucket := signal.ObservedAt.UTC().Truncate(time.Minute)

	_, err := s.pool.Exec(
		ctx,
		`INSERT INTO signal_aggregations (bucket_start, severity, component_type, signal_count)
		 VALUES ($1, $2, $3, 1)
		 ON CONFLICT (bucket_start, severity, component_type)
		 DO UPDATE SET signal_count = signal_aggregations.signal_count + 1`,
		bucket,
		severity,
		signal.ComponentType,
	)

	return err
}

func (s *Store) ListAggregations(ctx context.Context, since time.Time) ([]domain.AggregationPoint, error) {
	rows, err := s.pool.Query(
		ctx,
		`SELECT bucket_start, severity, component_type, signal_count
		   FROM signal_aggregations
		  WHERE bucket_start >= $1
		  ORDER BY bucket_start ASC, severity ASC`,
		since.UTC(),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	points := make([]domain.AggregationPoint, 0)
	for rows.Next() {
		var point domain.AggregationPoint
		if err := rows.Scan(&point.BucketStart, &point.Severity, &point.ComponentType, &point.SignalCount); err != nil {
			return nil, err
		}

		points = append(points, point)
	}

	return points, rows.Err()
}

func scanWorkItem(row pgx.Row) (*domain.WorkItem, error) {
	item := &domain.WorkItem{}
	var mttr sql.NullInt64

	if err := row.Scan(
		&item.ID,
		&item.ComponentID,
		&item.ComponentType,
		&item.Title,
		&item.Summary,
		&item.Severity,
		&item.Status,
		&item.AlertChannel,
		&item.AlertStrategy,
		&item.SignalCount,
		&item.FirstSignalAt,
		&item.LastSignalAt,
		&mttr,
		&item.CreatedAt,
		&item.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if mttr.Valid {
		value := int(mttr.Int64)
		item.MTTRMinutes = &value
	}

	return item, nil
}

func scanRCA(row pgx.Row) (*domain.RCA, error) {
	rca := &domain.RCA{}

	if err := row.Scan(
		&rca.ID,
		&rca.WorkItemID,
		&rca.IncidentStart,
		&rca.IncidentEnd,
		&rca.Category,
		&rca.FixApplied,
		&rca.PreventionSteps,
		&rca.SubmittedAt,
		&rca.UpdatedAt,
	); err != nil {
		return nil, err
	}

	return rca, nil
}

func buildTitle(signal domain.SignalInput) string {
	return fmt.Sprintf("%s incident on %s", signal.ComponentType, signal.ComponentID)
}
