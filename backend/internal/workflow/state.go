package workflow

import (
	"fmt"

	"github.com/saurabhdave/incident-management-system/backend/internal/domain"
)

type State interface {
	Name() domain.IncidentStatus
	CanTransition(target domain.IncidentStatus) bool
}

type openState struct{}

func (openState) Name() domain.IncidentStatus { return domain.StatusOpen }

func (openState) CanTransition(target domain.IncidentStatus) bool {
	return target == domain.StatusInvestigating || target == domain.StatusResolved
}

type investigatingState struct{}

func (investigatingState) Name() domain.IncidentStatus { return domain.StatusInvestigating }

func (investigatingState) CanTransition(target domain.IncidentStatus) bool {
	return target == domain.StatusResolved
}

type resolvedState struct{}

func (resolvedState) Name() domain.IncidentStatus { return domain.StatusResolved }

func (resolvedState) CanTransition(target domain.IncidentStatus) bool {
	return target == domain.StatusClosed
}

type closedState struct{}

func (closedState) Name() domain.IncidentStatus { return domain.StatusClosed }

func (closedState) CanTransition(target domain.IncidentStatus) bool {
	return false
}

func ResolveState(status domain.IncidentStatus) (State, error) {
	switch status {
	case domain.StatusOpen:
		return openState{}, nil
	case domain.StatusInvestigating:
		return investigatingState{}, nil
	case domain.StatusResolved:
		return resolvedState{}, nil
	case domain.StatusClosed:
		return closedState{}, nil
	default:
		return nil, fmt.Errorf("%w: unknown status %q", domain.ErrValidation, status)
	}
}

func ValidateTransition(current, target domain.IncidentStatus) error {
	state, err := ResolveState(current)
	if err != nil {
		return err
	}

	if !state.CanTransition(target) {
		return fmt.Errorf("%w: %s -> %s", domain.ErrInvalidTransition, current, target)
	}

	return nil
}

func EnsureClosureAllowed(rca *domain.RCA) error {
	if rca == nil || !rca.Complete() {
		return domain.ErrMissingRCA
	}

	return nil
}
