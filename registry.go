package jitterbreaker

import (
	"sync"
	"sync/atomic"

	"github.com/LYH2263/go-jitterbreaker/internal/audit"
	"github.com/LYH2263/go-jitterbreaker/internal/clock"
	"github.com/LYH2263/go-jitterbreaker/internal/metrics"
	"github.com/LYH2263/go-jitterbreaker/internal/persist"
)

type Registry struct {
	mu             sync.RWMutex
	breakers       map[string]*Breaker
	closed         atomic.Bool
	store          persist.Store
	auditor        *audit.Logger
	clock          clock.Clock
	metrics        *metrics.Registry
	defaultPolicy  TargetPolicy
	calls          atomic.Int64
	rejected       atomic.Int64
	shortCircuited atomic.Int64
}

func New(opts ...Option) *Registry {
	r := &Registry{
		breakers:      make(map[string]*Breaker),
		metrics:       metrics.NewRegistry(),
		clock:         clock.Real{},
		defaultPolicy: defaultPolicy(),
	}
	for _, o := range opts {
		o(r)
	}
	if r.store == nil {
		r.store = persist.NewMemoryStore()
	}
	return r
}

func (r *Registry) ensureLocked(name string) *Breaker {
	b, ok := r.breakers[name]
	if ok {
		return b
	}
	b = newBreaker(name, r.defaultPolicy, r.clock, r.metrics)
	r.breakers[name] = b
	r.metrics.IncTargets(1)
	return b
}

func (r *Registry) Breaker(name string) (*Breaker, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.breakers[name]
	return b, ok
}

func (r *Registry) Metrics() *metrics.Registry { return r.metrics }
func (r *Registry) IsClosed() bool             { return r.closed.Load() }
