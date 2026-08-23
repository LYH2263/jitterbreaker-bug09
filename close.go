package jitterbreaker

// ShutdownExport 关闭前导出 JSON 快照（供守护进程收尾）。
func (r *Registry) ShutdownExport(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed.Load() {
		return ErrClosed
	}
	if err := r.exportJSONLocked(path); err != nil {
		return err
	}
	r.closed.Store(true)
	if r.auditor != nil {
		_ = r.auditor.Flush()
	}
	return nil
}

func (r *Registry) Close() error {
	if !r.closed.CompareAndSwap(false, true) {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.auditor != nil {
		_ = r.auditor.Flush()
	}
	return nil
}
