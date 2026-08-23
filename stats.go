package jitterbreaker

func (r *Registry) Stats() RegistryStats {
	r.mu.RLock()
	defer r.mu.RUnlock()
	st := RegistryStats{
		Targets: len(r.breakers), Calls: r.calls.Load(),
		Rejected: r.rejected.Load(), ShortCircuited: r.shortCircuited.Load(),
	}
	for _, b := range r.breakers {
		switch b.StateNow() {
		case StateOpen:
			st.Open++
		case StateHalfOpen:
			st.HalfOpen++
		}
	}
	return st
}
