package jitterbreaker_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestBug09_ConcurrentHalfOpenProbeOnce(t *testing.T) {
	start := time.Date(2025, 7, 1, 0, 0, 0, 0, time.UTC)
	reg, clk := newRegClock(t, start)
	pol := policyHalfOpenOne()
	_ = reg.ApplyPolicy("probe/once", pol)
	tripOpen(t, reg, "probe/once", pol.FailureThreshold)
	waitHalfOpen(t, reg, "probe/once", clk)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	var startGate sync.WaitGroup
	startGate.Add(1)
	for i := 0; i < 32; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			startGate.Wait()
			res, err := reg.Execute(context.Background(), "probe/once", func(ctx context.Context) error {
				time.Sleep(2 * time.Millisecond)
				return nil
			})
			if err == nil && res.Allowed {
				allowed.Add(1)
			}
		}()
	}
	startGate.Done()
	wg.Wait()
	if allowed.Load() != 1 {
		t.Fatalf("allowed count %d", allowed.Load())
	}
}
