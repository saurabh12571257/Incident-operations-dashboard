package domain

import "errors"

var (
	ErrNotFound          = errors.New("not found")
	ErrValidation        = errors.New("validation failed")
	ErrInvalidTransition = errors.New("invalid status transition")
	ErrMissingRCA        = errors.New("complete RCA is required before closure")
	ErrBackpressure      = errors.New("ingestion queue is saturated")
	ErrRateLimited       = errors.New("ingestion rate limit exceeded")
)
