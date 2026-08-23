package audit

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/clock"
)

type Entry struct {
	At     time.Time `json:"at"`
	Action string    `json:"action"`
	Target string    `json:"target"`
	Detail string    `json:"detail"`
	Meta   any       `json:"meta,omitempty"`
}

type Logger struct {
	mu    sync.Mutex
	clock clock.Clock
	buf   []Entry
	limit int
}

func New(clk clock.Clock, limit int) *Logger {
	if limit <= 0 {
		limit = 1024
	}
	return &Logger{clock: clk, limit: limit}
}

func (l *Logger) Write(action, target, detail string, meta any) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.buf = append(l.buf, Entry{At: l.clock.Now(), Action: action, Target: target, Detail: detail, Meta: meta})
	if len(l.buf) > l.limit {
		l.buf = l.buf[len(l.buf)-l.limit:]
	}
	return nil
}

func (l *Logger) Flush() []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := append([]Entry{}, l.buf...)
	l.buf = nil
	return out
}

func (l *Logger) Snapshot() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, _ := json.Marshal(l.buf)
	return string(b)
}
