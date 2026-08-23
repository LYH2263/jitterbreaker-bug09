package jitterbreaker

import (
	"github.com/LYH2263/go-jitterbreaker/internal/backoff"
	"github.com/LYH2263/go-jitterbreaker/internal/validate"
	"github.com/LYH2263/go-jitterbreaker/internal/window"
)

func (r *Registry) ApplyPolicy(name string, pol TargetPolicy) error {
	if r.closed.Load() {
		return ErrClosed
	}
	if err := validate.CheckPolicy(validate.PolicyInput{
		FailureThreshold: pol.FailureThreshold, SuccessThreshold: pol.SuccessThreshold,
		WindowSize: pol.WindowSize, OpenTimeout: pol.OpenTimeout, HalfOpenMax: pol.HalfOpenMax,
		BackoffBase: pol.BackoffBase, BackoffMax: pol.BackoffMax, JitterFraction: pol.JitterFraction,
	}); err != nil {
		return err
	}
	if err := validate.TargetName(name); err != nil {
		return err
	}
	r.mu.Lock()
	b := r.ensureLocked(name)
	old := b.policy
	b.policy = pol
	b.window = window.NewSliding(pol.WindowSize, r.clock)
	b.backoff = backoff.NewJitter(pol.BackoffBase, pol.BackoffMax, pol.JitterFraction, r.clock)
	r.mu.Unlock()
	if r.store != nil {
		if err := r.store.SavePolicy(name, toPersistPolicy(pol)); err != nil {
			r.mu.Lock()
			b.policy = old
			b.window = window.NewSliding(old.WindowSize, r.clock)
			b.backoff = backoff.NewJitter(old.BackoffBase, old.BackoffMax, old.JitterFraction, r.clock)
			r.mu.Unlock()
			return err
		}
	}
	if r.auditor != nil {
		_ = r.auditor.Write("apply_policy", name, "", nil)
	}
	return nil
}

func (r *Registry) Register(name string, pol *TargetPolicy) error {
	if err := validate.TargetName(name); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.breakers[name]; ok {
		return nil
	}
	p := r.defaultPolicy
	if pol != nil {
		if err := validate.CheckPolicy(validate.PolicyInput{
			FailureThreshold: pol.FailureThreshold, SuccessThreshold: pol.SuccessThreshold,
			WindowSize: pol.WindowSize, OpenTimeout: pol.OpenTimeout, HalfOpenMax: pol.HalfOpenMax,
			BackoffBase: pol.BackoffBase, BackoffMax: pol.BackoffMax, JitterFraction: pol.JitterFraction,
		}); err != nil {
			return err
		}
		p = *pol
	}
	r.breakers[name] = newBreaker(name, p, r.clock, r.metrics)
	r.metrics.IncTargets(1)
	return nil
}
