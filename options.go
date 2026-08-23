package jitterbreaker

import (
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/audit"
	"github.com/LYH2263/go-jitterbreaker/internal/clock"
	"github.com/LYH2263/go-jitterbreaker/internal/persist"
)

type Option func(*Registry)

func WithClock(c clock.Clock) Option {
	return func(r *Registry) { r.clock = c }
}

func WithStore(s persist.Store) Option {
	return func(r *Registry) { r.store = s }
}

func WithAuditor(a *audit.Logger) Option {
	return func(r *Registry) { r.auditor = a }
}

func WithDefaultPolicy(p TargetPolicy) Option {
	return func(r *Registry) { r.defaultPolicy = p }
}

func defaultPolicy() TargetPolicy {
	return TargetPolicy{
		FailureThreshold: 5,
		SuccessThreshold: 2,
		WindowSize:       30 * time.Second,
		OpenTimeout:      10 * time.Second,
		HalfOpenMax:      1,
		BackoffBase:      200 * time.Millisecond,
		BackoffMax:       30 * time.Second,
		JitterFraction:   0.5,
	}
}
