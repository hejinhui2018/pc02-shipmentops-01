package dispatch

import (
	"fmt"
	"time"

	"github.com/hejinhui2018/pc02-shipmentops-01/internal/domain"
)

type RetryPolicy struct {
	MaxAttempts int
	Backoff     time.Duration
}

func (p RetryPolicy) Validate() error {
	if p.MaxAttempts <= 0 {
		return fmt.Errorf("max attempts must be positive")
	}
	if p.Backoff < 0 {
		return fmt.Errorf("backoff cannot be negative")
	}
	return nil
}

func Retryable(status domain.ShipmentStatus) bool {
	return status == domain.StatusProcessing || status == domain.StatusPartially || status == domain.StatusException
}

func NextAttempt(attempt int, policy RetryPolicy) (time.Duration, error) {
	if err := policy.Validate(); err != nil {
		return 0, err
	}
	if attempt < 1 || attempt > policy.MaxAttempts {
		return 0, fmt.Errorf("attempt %d outside policy", attempt)
	}
	return time.Duration(attempt-1) * policy.Backoff, nil
}
