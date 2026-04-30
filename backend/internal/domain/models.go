package domain

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type ComponentType string

const (
	ComponentAPI    ComponentType = "API"
	ComponentMCP    ComponentType = "MCP_HOST"
	ComponentCache  ComponentType = "CACHE"
	ComponentQueue  ComponentType = "ASYNC_QUEUE"
	ComponentRDBMS  ComponentType = "RDBMS"
	ComponentNoSQL  ComponentType = "NOSQL"
	ComponentWorker ComponentType = "WORKER"
)

var validComponentTypes = []ComponentType{
	ComponentAPI,
	ComponentMCP,
	ComponentCache,
	ComponentQueue,
	ComponentRDBMS,
	ComponentNoSQL,
	ComponentWorker,
}

func ParseComponentType(value string) (ComponentType, error) {
	normalized := ComponentType(strings.ToUpper(strings.TrimSpace(value)))

	if slices.Contains(validComponentTypes, normalized) {
		return normalized, nil
	}

	return "", fmt.Errorf("%w: unsupported component type %q", ErrValidation, value)
}

type Severity string

const (
	SeverityP0 Severity = "P0"
	SeverityP1 Severity = "P1"
	SeverityP2 Severity = "P2"
	SeverityP3 Severity = "P3"
)

var severityRank = map[Severity]int{
	SeverityP0: 0,
	SeverityP1: 1,
	SeverityP2: 2,
	SeverityP3: 3,
}

func (s Severity) Rank() int {
	if rank, ok := severityRank[s]; ok {
		return rank
	}

	return 99
}

type IncidentStatus string

const (
	StatusOpen          IncidentStatus = "OPEN"
	StatusInvestigating IncidentStatus = "INVESTIGATING"
	StatusResolved      IncidentStatus = "RESOLVED"
	StatusClosed        IncidentStatus = "CLOSED"
)

type RootCauseCategory string

const (
	RCACategoryInfrastructure RootCauseCategory = "INFRASTRUCTURE"
	RCACategoryDeployment     RootCauseCategory = "DEPLOYMENT"
	RCACategoryConfiguration  RootCauseCategory = "CONFIGURATION"
	RCACategoryDependency     RootCauseCategory = "DEPENDENCY"
	RCACategoryCapacity       RootCauseCategory = "CAPACITY"
	RCACategoryApplication    RootCauseCategory = "APPLICATION_BUG"
)

var validRootCauseCategories = []RootCauseCategory{
	RCACategoryInfrastructure,
	RCACategoryDeployment,
	RCACategoryConfiguration,
	RCACategoryDependency,
	RCACategoryCapacity,
	RCACategoryApplication,
}

func ParseRootCauseCategory(value string) (RootCauseCategory, error) {
	normalized := RootCauseCategory(strings.ToUpper(strings.TrimSpace(value)))

	if slices.Contains(validRootCauseCategories, normalized) {
		return normalized, nil
	}

	return "", fmt.Errorf("%w: unsupported RCA category %q", ErrValidation, value)
}

type SignalInput struct {
	ComponentID   string                 `json:"componentId" bson:"component_id"`
	ComponentType ComponentType          `json:"componentType" bson:"component_type"`
	Summary       string                 `json:"summary" bson:"summary"`
	Source        string                 `json:"source" bson:"source"`
	ObservedAt    time.Time              `json:"observedAt" bson:"observed_at"`
	Payload       map[string]any         `json:"payload" bson:"payload"`
	Labels        map[string]string      `json:"labels,omitempty" bson:"labels,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty" bson:"metadata,omitempty"`
}

func (s *SignalInput) Normalize() error {
	s.ComponentID = strings.TrimSpace(s.ComponentID)
	s.Summary = strings.TrimSpace(s.Summary)
	s.Source = strings.TrimSpace(s.Source)

	if s.ComponentID == "" {
		return fmt.Errorf("%w: componentId is required", ErrValidation)
	}

	if s.Summary == "" {
		return fmt.Errorf("%w: summary is required", ErrValidation)
	}

	if s.Source == "" {
		s.Source = "ingestion-api"
	}

	if s.ObservedAt.IsZero() {
		s.ObservedAt = time.Now().UTC()
	} else {
		s.ObservedAt = s.ObservedAt.UTC()
	}

	if s.Payload == nil {
		s.Payload = map[string]any{}
	}

	if s.Labels == nil {
		s.Labels = map[string]string{}
	}

	if s.Metadata == nil {
		s.Metadata = map[string]interface{}{}
	}

	return nil
}

type WorkItem struct {
	ID            string         `json:"id"`
	ComponentID   string         `json:"componentId"`
	ComponentType ComponentType  `json:"componentType"`
	Title         string         `json:"title"`
	Summary       string         `json:"summary"`
	Severity      Severity       `json:"severity"`
	Status        IncidentStatus `json:"status"`
	AlertChannel  string         `json:"alertChannel"`
	AlertStrategy string         `json:"alertStrategy"`
	SignalCount   int            `json:"signalCount"`
	FirstSignalAt time.Time      `json:"firstSignalAt"`
	LastSignalAt  time.Time      `json:"lastSignalAt"`
	MTTRMinutes   *int           `json:"mttrMinutes,omitempty"`
	CreatedAt     time.Time      `json:"createdAt"`
	UpdatedAt     time.Time      `json:"updatedAt"`
}

func (w WorkItem) Active() bool {
	return w.Status != StatusClosed
}

type RCA struct {
	ID              string            `json:"id"`
	WorkItemID      string            `json:"workItemId"`
	IncidentStart   time.Time         `json:"incidentStart"`
	IncidentEnd     time.Time         `json:"incidentEnd"`
	Category        RootCauseCategory `json:"category"`
	FixApplied      string            `json:"fixApplied"`
	PreventionSteps string            `json:"preventionSteps"`
	SubmittedAt     time.Time         `json:"submittedAt"`
	UpdatedAt       time.Time         `json:"updatedAt"`
}

func (r RCA) Complete() bool {
	return !r.IncidentStart.IsZero() &&
		!r.IncidentEnd.IsZero() &&
		r.Category != "" &&
		strings.TrimSpace(r.FixApplied) != "" &&
		strings.TrimSpace(r.PreventionSteps) != ""
}

func (r *RCA) Normalize() error {
	r.FixApplied = strings.TrimSpace(r.FixApplied)
	r.PreventionSteps = strings.TrimSpace(r.PreventionSteps)

	if r.IncidentStart.IsZero() || r.IncidentEnd.IsZero() {
		return fmt.Errorf("%w: incidentStart and incidentEnd are required", ErrValidation)
	}

	if r.IncidentEnd.Before(r.IncidentStart) {
		return fmt.Errorf("%w: incidentEnd must be after incidentStart", ErrValidation)
	}

	if r.Category == "" {
		return fmt.Errorf("%w: category is required", ErrValidation)
	}

	if _, err := ParseRootCauseCategory(string(r.Category)); err != nil {
		return err
	}

	if r.FixApplied == "" {
		return fmt.Errorf("%w: fixApplied is required", ErrValidation)
	}

	if r.PreventionSteps == "" {
		return fmt.Errorf("%w: preventionSteps is required", ErrValidation)
	}

	r.IncidentStart = r.IncidentStart.UTC()
	r.IncidentEnd = r.IncidentEnd.UTC()

	return nil
}

type SignalRecord struct {
	ID            string                 `json:"id" bson:"_id,omitempty"`
	WorkItemID    string                 `json:"workItemId" bson:"work_item_id"`
	ComponentID   string                 `json:"componentId" bson:"component_id"`
	ComponentType ComponentType          `json:"componentType" bson:"component_type"`
	Summary       string                 `json:"summary" bson:"summary"`
	Source        string                 `json:"source" bson:"source"`
	ObservedAt    time.Time              `json:"observedAt" bson:"observed_at"`
	Payload       map[string]any         `json:"payload" bson:"payload"`
	Labels        map[string]string      `json:"labels,omitempty" bson:"labels,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty" bson:"metadata,omitempty"`
	CreatedAt     time.Time              `json:"createdAt" bson:"created_at"`
}

type StateTransition struct {
	WorkItemID string         `json:"workItemId"`
	FromStatus IncidentStatus `json:"fromStatus"`
	ToStatus   IncidentStatus `json:"toStatus"`
	ChangedAt  time.Time      `json:"changedAt"`
}

type AggregationPoint struct {
	BucketStart   time.Time     `json:"bucketStart"`
	Severity      Severity      `json:"severity"`
	ComponentType ComponentType `json:"componentType"`
	SignalCount   int           `json:"signalCount"`
}

type DashboardSummary struct {
	ActiveIncidents int              `json:"activeIncidents"`
	BySeverity      map[Severity]int `json:"bySeverity"`
	QueueDepth      int              `json:"queueDepth"`
	SignalsPerSec   float64          `json:"signalsPerSec"`
	ProcessedPerSec float64          `json:"processedPerSec"`
	FailedWrites    uint64           `json:"failedWrites"`
	GeneratedAt     time.Time        `json:"generatedAt"`
}

type DashboardSnapshot struct {
	Summary    DashboardSummary   `json:"summary"`
	Incidents  []WorkItem         `json:"incidents"`
	Timeseries []AggregationPoint `json:"timeseries"`
}

type IncidentDetail struct {
	WorkItem    WorkItem          `json:"workItem"`
	RCA         *RCA              `json:"rca,omitempty"`
	Signals     []SignalRecord    `json:"signals"`
	Transitions []StateTransition `json:"transitions"`
}

func SortWorkItems(items []WorkItem) {
	slices.SortStableFunc(items, func(left, right WorkItem) int {
		if left.Severity.Rank() != right.Severity.Rank() {
			return left.Severity.Rank() - right.Severity.Rank()
		}

		if left.LastSignalAt.Equal(right.LastSignalAt) {
			return strings.Compare(left.ComponentID, right.ComponentID)
		}

		if left.LastSignalAt.After(right.LastSignalAt) {
			return -1
		}

		return 1
	})
}
