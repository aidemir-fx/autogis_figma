// Package ratelimit provides a simple in-memory sliding-window rate limiter.
package ratelimit

import (
	"sync"
	"time"
)

const (
	maxTrackedKeys = 50_000
	cleanupEvery   = time.Minute
)

// Limiter tracks per-key request counts within a sliding time window.
type Limiter struct {
	mu          sync.Mutex
	store       map[string]entry
	limit       int
	window      time.Duration
	maxKeys     int
	lastCleanup time.Time
}

type entry struct {
	timestamps []time.Time
}

// New creates a Limiter that allows at most limit requests per window per key.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		store:       make(map[string]entry),
		limit:       limit,
		window:      window,
		maxKeys:     maxTrackedKeys,
		lastCleanup: time.Now(),
	}
}

// Allow returns true if the key is within its rate limit, false otherwise.
// Expired timestamps are pruned on every call.
func (l *Limiter) Allow(key string) bool {
	if key == "" {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-l.window)
	if now.Sub(l.lastCleanup) >= cleanupEvery {
		for key, current := range l.store {
			current.timestamps = prune(current.timestamps, cutoff)
			if len(current.timestamps) == 0 {
				delete(l.store, key)
				continue
			}
			l.store[key] = current
		}
		l.lastCleanup = now
	}

	current, exists := l.store[key]
	valid := prune(current.timestamps, cutoff)
	if !exists && len(l.store) >= l.maxKeys {
		// Do not evict an active client's bucket or scan the full map on every
		// attacker-controlled key. The periodic cleanup reclaims expired keys.
		return false
	}

	if len(valid) >= l.limit {
		current.timestamps = valid
		l.store[key] = current
		return false
	}
	current.timestamps = append(valid, now)
	l.store[key] = current
	return true
}

func prune(timestamps []time.Time, cutoff time.Time) []time.Time {
	valid := timestamps[:0]
	for _, timestamp := range timestamps {
		if timestamp.After(cutoff) {
			valid = append(valid, timestamp)
		}
	}
	return valid
}
