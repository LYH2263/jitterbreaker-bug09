package backoff

import (
	"math/rand"
	"sync"
	"time"

	"github.com/LYH2263/go-jitterbreaker/internal/clock"
)

type Jitter struct {
	mu       sync.Mutex
	base     time.Duration
	max      time.Duration
	fraction float64
	attempt  int
	clock    clock.Clock
	rng      *rand.Rand
}

func NewJitter(base, max time.Duration, fraction float64, clk clock.Clock) *Jitter {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	return &Jitter{
		base: base, max: max, fraction: fraction, clock: clk,
		rng: rand.New(rand.NewSource(clk.Now().UnixNano())),
	}
}

func (j *Jitter) Next() time.Duration {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.attempt++
	exp := j.base << (j.attempt - 1)
	if exp > j.max || exp < 0 {
		exp = j.max
	}
	jitter := time.Duration(float64(exp) * j.fraction * j.rng.Float64())
	return exp - jitter
}

func (j *Jitter) Reset() { j.mu.Lock(); j.attempt = 0; j.mu.Unlock() }
