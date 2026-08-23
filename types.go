package jitterbreaker

import "time"

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half_open"
	default:
		return "unknown"
	}
}

type TargetPolicy struct {
	FailureThreshold int
	SuccessThreshold int
	WindowSize       time.Duration
	OpenTimeout      time.Duration
	HalfOpenMax      int
	BackoffBase      time.Duration
	BackoffMax       time.Duration
	JitterFraction   float64
}

type TargetInfo struct {
	Name           string
	State          State
	Failures       int
	Successes      int
	WindowFailures int
	WindowTotal    int
	NextProbeAt    time.Time
	OpenedAt       time.Time
	Policy         TargetPolicy
}

type RegistryStats struct {
	Targets        int
	Open           int
	HalfOpen       int
	Calls          int64
	Rejected       int64
	ShortCircuited int64
}

type CallResult struct {
	Target     string
	Allowed    bool
	State      State
	Latency    time.Duration
	Err        error
	RetryAfter time.Duration
}
