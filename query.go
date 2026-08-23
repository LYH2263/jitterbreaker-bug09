package jitterbreaker

import "github.com/LYH2263/go-jitterbreaker/internal/clone"

// ExportTargetNames 导出已注册目标名（副本）。
func (r *Registry) ExportTargetNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	names := make([]string, 0, len(r.breakers))
	for k := range r.breakers {
		names = append(names, k)
	}
	return clone.Strings(names)
}
