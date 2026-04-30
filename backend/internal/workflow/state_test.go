package workflow

import (
	"testing"
	"time"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
)

func TestValidateTransitionRejectsSkippedState(t *testing.T) {
	t.Parallel()

	if err := ValidateTransition(domain.StatusOpen, domain.StatusClosed); err == nil {
		t.Fatal("expected OPEN -> CLOSED transition to fail")
	}
}

func TestEnsureClosureAllowedRequiresCompleteRCA(t *testing.T) {
	t.Parallel()

	if err := EnsureClosureAllowed(nil); err == nil {
		t.Fatal("expected nil RCA to be rejected")
	}

	partial := &domain.RCA{}
	if err := EnsureClosureAllowed(partial); err == nil {
		t.Fatal("expected incomplete RCA to be rejected")
	}
}

func TestEnsureClosureAllowedAcceptsCompleteRCA(t *testing.T) {
	t.Parallel()

	rca := &domain.RCA{
		IncidentStart:   time.Now().Add(-2 * time.Hour).UTC(),
		IncidentEnd:     time.Now().Add(-1 * time.Hour).UTC(),
		Category:        domain.RCACategoryApplication,
		FixApplied:      "Rolled back the failing worker deployment",
		PreventionSteps: "Added a canary gate for job queue consumers",
	}

	if err := EnsureClosureAllowed(rca); err != nil {
		t.Fatalf("expected complete RCA to be accepted, got %v", err)
	}
}
