package jitterbreaker

// ExportSnapshot 导出全部目标快照（每次新建切片）。
func (r *Registry) ExportSnapshot() []TargetInfo {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]TargetInfo, 0, len(r.breakers))
	for _, b := range r.breakers {
		out = append(out, b.info())
	}
	return out
}

func (r *Registry) Snapshot() []TargetInfo {
	return r.ExportSnapshot()
}
