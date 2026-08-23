package jitterbreaker

import "context"

func (b *Breaker) idleLocked() bool {
	return b.state == StateClosed && b.window.Total() == 0 && b.failures == 0 && b.successes == 0
}

// PruneIdle 移除无窗口活动的 Closed 目标。
func (r *Registry) PruneIdle(ctx context.Context) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for name, b := range r.breakers {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		if b.idleLocked() {
			delete(r.breakers, name)
			r.metrics.IncTargets(-1)
			n++
		}
	}
	return n, nil
}
