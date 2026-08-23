package window

import (
	"sync"
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/clock"
)

type event struct {
	at   time.Time
	fail bool
}

type Sliding struct {
	mu     sync.Mutex
	span   time.Duration
	clock  clock.Clock
	events []event
}

func NewSliding(span time.Duration, clk clock.Clock) *Sliding {
	return &Sliding{span: span, clock: clk}
}

func (s *Sliding) prune(now time.Time) {
	cut := now.Add(-s.span)
	i := 0
	for i < len(s.events) && s.events[i].at.Before(cut) {
		i++
	}
	if i > 0 {
		s.events = append([]event{}, s.events[i:]...)
	}
}

func (s *Sliding) RecordSuccess() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	s.prune(now)
	s.events = append(s.events, event{at: now})
}

func (s *Sliding) RecordFailure() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.clock.Now()
	s.prune(now)
	s.events = append(s.events, event{at: now, fail: true})
}

func (s *Sliding) Failures() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(s.clock.Now())
	n := 0
	for _, e := range s.events {
		if e.fail {
			n++
		}
	}
	return n
}

func (s *Sliding) Total() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(s.clock.Now())
	return len(s.events)
}

func (s *Sliding) FailureRate() float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.prune(s.clock.Now())
	if len(s.events) == 0 {
		return 0
	}
	f := 0
	for _, e := range s.events {
		if e.fail {
			f++
		}
	}
	return float64(f) / float64(len(s.events))
}
