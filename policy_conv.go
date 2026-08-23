package jitterbreaker

import "github.com/LYH2263/go-jitterbreaker/internal/persist"

func toPersistPolicy(p TargetPolicy) persist.Policy {
	return persist.Policy{
		FailureThreshold: p.FailureThreshold,
		SuccessThreshold: p.SuccessThreshold,
		WindowSize:       p.WindowSize,
		OpenTimeout:      p.OpenTimeout,
		HalfOpenMax:      p.HalfOpenMax,
		BackoffBase:      p.BackoffBase,
		BackoffMax:       p.BackoffMax,
		JitterFraction:   p.JitterFraction,
	}
}
