package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterRejectsEmptyAndOverLimitKeys(t *testing.T) {
	limiter := New(1, time.Hour)
	if limiter.Allow("") {
		t.Fatal("empty keys must not be rate-limited as a shared anonymous bucket")
	}
	if !limiter.Allow("user-a") {
		t.Fatal("first request should pass")
	}
	if limiter.Allow("user-a") {
		t.Fatal("second request should be rejected")
	}
}

func TestLimiterDoesNotEvictActiveKeysAtCapacity(t *testing.T) {
	limiter := New(1, time.Hour)
	limiter.maxKeys = 1
	if !limiter.Allow("client-a") {
		t.Fatal("first request should pass")
	}
	if limiter.Allow("attacker-controlled-new-key") {
		t.Fatal("new key should be rejected when key table is full")
	}
	if limiter.Allow("client-a") {
		t.Fatal("attacker key churn must not evict an active client's bucket")
	}
}
