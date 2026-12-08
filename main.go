package main

import (
	"sync"
	"time"
)

type Limiter struct {
	limit  int
	window time.Duration

	mu          sync.Mutex
	redemptions map[string][]time.Time
}

func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		limit:       limit,
		window:      window,
		redemptions: make(map[string][]time.Time),
	}
}

// Allow records a redemption and returns true when the user has quota available.
func (l *Limiter) Allow(userID string) bool {
	if l.limit <= 0 || l.window <= 0 {
		return false
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)
	recent := l.redemptions[userID]
	for len(recent) > 0 && !recent[0].After(cutoff) {
		recent = recent[1:]
	}
	if len(recent) >= l.limit {
		return false
	}

	l.redemptions[userID] = append(recent, now)
	return true
}
