package jitterbreaker

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/backoff"
	"github.com/LYH2263/go-jitterbreaker/internal/clock"
	"github.com/LYH2263/go-jitterbreaker/internal/metrics"
	"github.com/LYH2263/go-jitterbreaker/internal/window"
)

type Breaker struct {
	name             string
	mu               sync.Mutex
	state            State
	policy           TargetPolicy
	window           *window.Sliding
	backoff          *backoff.Jitter
	clock            clock.Clock
	metrics          *metrics.Registry
	failures         int
	successes        int
	openedAt         time.Time
	nextProbe        time.Time
	halfOpenInFlight int
	generation       atomic.Uint64
}

func newBreaker(name string, pol TargetPolicy, clk clock.Clock, m *metrics.Registry) *Breaker {
	return &Breaker{
		name:    name,
		state:   StateClosed,
		policy:  pol,
		window:  window.NewSliding(pol.WindowSize, clk),
		backoff: backoff.NewJitter(pol.BackoffBase, pol.BackoffMax, pol.JitterFraction, clk),
		clock:   clk,
		metrics: m,
	}
}

func (b *Breaker) Name() string { return b.name }

func (b *Breaker) StateNow() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeAdvanceLocked()
	return b.state
}

func (b *Breaker) Policy() TargetPolicy {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.policy
}

func (b *Breaker) info() TargetInfo {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.maybeAdvanceLocked()
	return TargetInfo{
		Name:           b.name,
		State:          b.state,
		Failures:       b.failures,
		Successes:      b.successes,
		WindowFailures: b.window.Failures(),
		WindowTotal:    b.window.Total(),
		NextProbeAt:    b.nextProbe,
		OpenedAt:       b.openedAt,
		Policy:         b.policy,
	}
}

func (b *Breaker) maybeAdvanceLocked() {
	now := b.clock.Now()
	if b.state == StateOpen && !b.nextProbe.IsZero() && !now.Before(b.nextProbe) {
		b.transitionHalfOpenLocked()
	}
}

func (b *Breaker) transitionOpenLocked() {
	b.state = StateOpen
	b.openedAt = b.clock.Now()
	delay := b.backoff.Next()
	b.nextProbe = b.openedAt.Add(delay)
	b.metrics.IncOpen(1)
	b.generation.Add(1)
}

func (b *Breaker) transitionHalfOpenLocked() {
	b.state = StateHalfOpen
	b.halfOpenInFlight = 0
	b.metrics.IncHalfOpen(1)
}

func (b *Breaker) transitionClosedLocked() {
	if b.state != StateClosed {
		b.metrics.IncOpen(-1)
		if b.state == StateHalfOpen {
			b.metrics.IncHalfOpen(-1)
		}
	}
	b.state = StateClosed
	b.failures = 0
	b.successes = 0
	b.backoff.Reset()
	b.nextProbe = time.Time{}
}
