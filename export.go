package jitterbreaker

import (
	"encoding/json"
	"os"
)

type exportPayload struct {
	Targets []TargetInfo  `json:"targets"`
	Stats   RegistryStats `json:"stats"`
}

func (r *Registry) exportJSONLocked(path string) error {
	targets := make([]TargetInfo, 0, len(r.breakers))
	for _, b := range r.breakers {
		targets = append(targets, b.info())
	}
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
	payload := exportPayload{Targets: targets, Stats: st}
	b, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// ExportJSON 导出全部目标到文件。
func (r *Registry) ExportJSON(path string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.exportJSONLocked(path)
}
