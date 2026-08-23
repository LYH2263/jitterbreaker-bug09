package persist

import (
	"sync"
	"time"
)

type Policy struct {
	FailureThreshold int
	SuccessThreshold int
	WindowSize       time.Duration
	OpenTimeout      time.Duration
	HalfOpenMax      int
	BackoffBase      time.Duration
	BackoffMax       time.Duration
	JitterFraction   float64
}

type Store interface {
	SavePolicy(name string, pol Policy) error
	LoadPolicy(name string) (Policy, bool, error)
	List() ([]string, error)
}

type memoryStore struct {
	mu   sync.RWMutex
	data map[string]Policy
}

func NewMemoryStore() Store { return &memoryStore{data: make(map[string]Policy)} }

func (m *memoryStore) SavePolicy(name string, pol Policy) error {
	m.mu.Lock()
	m.data[name] = pol
	m.mu.Unlock()
	return nil
}

func (m *memoryStore) LoadPolicy(name string) (Policy, bool, error) {
	m.mu.RLock()
	p, ok := m.data[name]
	m.mu.RUnlock()
	return p, ok, nil
}

func (m *memoryStore) List() ([]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]string, 0, len(m.data))
	for k := range m.data {
		out = append(out, k)
	}
	return out, nil
}
