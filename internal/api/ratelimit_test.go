package api

import (
	"testing"
	"time"
)

func TestRateLimiterBoundedAndRefills(t *testing.T) {
	now := time.Unix(100, 0)
	limiter := newRateLimiter(60, 2, 2)
	limiter.now = func() time.Time { return now }
	if !limiter.allow("one") || !limiter.allow("one") || limiter.allow("one") {
		t.Fatal("burst limit was not enforced")
	}
	now = now.Add(time.Second)
	if !limiter.allow("one") {
		t.Fatal("token did not refill")
	}
	limiter.allow("two")
	limiter.allow("three")
	if len(limiter.entries) != 2 {
		t.Fatalf("entry count=%d", len(limiter.entries))
	}
}
