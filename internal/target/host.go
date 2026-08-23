package target

import (
	"strings"

	"github.com/LYH2263/go-jitterbreaker/internal/errs"
)

func Normalize(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return "", errs.ErrInvalid
	}
	return name, nil
}

func SplitHost(raw string) string {
	raw = strings.TrimPrefix(strings.TrimPrefix(raw, "https://"), "http://")
	if i := strings.Index(raw, "/"); i >= 0 {
		raw = raw[:i]
	}
	return raw
}
