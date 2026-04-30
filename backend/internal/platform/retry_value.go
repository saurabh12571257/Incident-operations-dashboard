package platform

import (
	"context"
	"errors"
	"time"
)

func WithRetryValue[T any](ctx context.Context, attempts int, baseDelay time.Duration, operation func() (T, error)) (T, error) {
	var zero T

	if attempts < 1 {
		attempts = 1
	}

	var lastErr error

	for attempt := 1; attempt <= attempts; attempt++ {
		value, err := operation()
		if err == nil {
			return value, nil
		}

		lastErr = err
		if attempt == attempts {
			break
		}

		delay := time.Duration(attempt*attempt) * baseDelay
		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return zero, errors.Join(ctx.Err(), lastErr)
		case <-timer.C:
		}
	}

	return zero, lastErr
}

func WithRetryValue2[T any, U any](ctx context.Context, attempts int, baseDelay time.Duration, operation func() (T, U, error)) (T, U, error) {
	var zeroT T
	var zeroU U

	if attempts < 1 {
		attempts = 1
	}

	var lastErr error

	for attempt := 1; attempt <= attempts; attempt++ {
		valueT, valueU, err := operation()
		if err == nil {
			return valueT, valueU, nil
		}

		lastErr = err
		if attempt == attempts {
			break
		}

		delay := time.Duration(attempt*attempt) * baseDelay
		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return zeroT, zeroU, errors.Join(ctx.Err(), lastErr)
		case <-timer.C:
		}
	}

	return zeroT, zeroU, lastErr
}
