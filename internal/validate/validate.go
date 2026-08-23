package validate

import (
	"strings"
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/errs"
)

func TargetName(name string) error {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return errs.ErrInvalid
	}
	return nil
}

type PolicyInput struct {
	FailureThreshold, SuccessThreshold, HalfOpenMax  int
	WindowSize, OpenTimeout, BackoffBase, BackoffMax time.Duration
	JitterFraction                                   float64
}

func CheckPolicy(p PolicyInput) error {
	if p.FailureThreshold <= 0 || p.SuccessThreshold <= 0 || p.HalfOpenMax <= 0 {
		return errs.ErrInvalid
	}
	if p.WindowSize <= 0 || p.OpenTimeout <= 0 {
		return errs.ErrInvalid
	}
	if p.BackoffBase <= 0 || p.BackoffMax < p.BackoffBase {
		return errs.ErrInvalid
	}
	if p.JitterFraction < 0 || p.JitterFraction > 1 {
		return errs.ErrInvalid
	}
	return nil
}
