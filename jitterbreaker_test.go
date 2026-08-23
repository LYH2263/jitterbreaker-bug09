package jitterbreaker_test

import (
	"context"
	"sync"
	"testing"
	"time"

	jb "github.com/LYH2263/go-jitterbreaker"
)

type stepClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *stepClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func newReg(t *testing.T, opts ...jb.Option) *jb.Registry {
	t.Helper()
	reg := jb.New(opts...)
	t.Cleanup(func() { _ = reg.Close() })
	return reg
}

func newRegClock(t *testing.T, start time.Time) (*jb.Registry, *stepClock) {
	t.Helper()
	sc := &stepClock{t: start}
	reg := jb.New(jb.WithClock(sc))
	t.Cleanup(func() { _ = reg.Close() })
	return reg, sc
}

func tripOpen(t *testing.T, reg *jb.Registry, target string, fails int) {
	t.Helper()
	for i := 0; i < fails; i++ {
		_, err := reg.Execute(context.Background(), target, func(ctx context.Context) error {
			return jb.ErrOpen
		})
		if err == nil {
			t.Fatalf("trip %d: want error", i)
		}
	}
}

func waitHalfOpen(t *testing.T, reg *jb.Registry, target string, clk *stepClock) {
	t.Helper()
	deadline := clk.Now().Add(2 * time.Minute)
	for clk.Now().Before(deadline) {
		b, ok := reg.Breaker(target)
		if !ok {
			t.Fatal("breaker missing")
		}
		if b.StateNow() == jb.StateHalfOpen {
			return
		}
		clk.Advance(50 * time.Millisecond)
	}
	t.Fatal("timeout waiting half-open")
}

func policyHalfOpenOne() jb.TargetPolicy {
	p := jb.TargetPolicy{
		FailureThreshold: 2,
		SuccessThreshold: 1,
		WindowSize:       time.Minute,
		OpenTimeout:      time.Second,
		HalfOpenMax:      1,
		BackoffBase:      10 * time.Millisecond,
		BackoffMax:       50 * time.Millisecond,
		JitterFraction:   0,
	}
	return p
}
