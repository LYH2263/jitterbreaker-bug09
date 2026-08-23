package jitterbreaker

import "time"

func (r *Registry) AggregateProbeSchedule() time.Time {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var earliest time.Time
	for _, b := range r.breakers {
		info := b.info()
		if info.NextProbeAt.IsZero() {
			continue
		}
		if earliest.IsZero() || info.NextProbeAt.Before(earliest) {
			earliest = info.NextProbeAt
		}
	}
	return earliest
}

func (r *Registry) WindowFailureRate(target string) float64 {
	r.mu.RLock()
	b, ok := r.breakers[target]
	r.mu.RUnlock()
	if !ok {
		return 0
	}
	info := b.info()
	if info.WindowTotal == 0 {
		return 0
	}
	return float64(info.WindowFailures) / float64(info.WindowTotal)
}
