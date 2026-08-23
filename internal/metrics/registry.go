package metrics

import "sync/atomic"

type Registry struct{ targets, open, halfOpen atomic.Int64 }

func NewRegistry() *Registry            { return &Registry{} }
func (r *Registry) IncTargets(d int64)  { r.targets.Add(d) }
func (r *Registry) IncOpen(d int64)     { r.open.Add(d) }
func (r *Registry) IncHalfOpen(d int64) { r.halfOpen.Add(d) }
func (r *Registry) Targets() int64      { return r.targets.Load() }
func (r *Registry) Open() int64         { return r.open.Load() }
