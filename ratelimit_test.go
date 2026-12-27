package main

import (
	"testing"
	"time"
)

func TestWarnLimiter_FirstCallAllowed(t *testing.T) {
	t.Parallel()

	limiter := newFrozenWarnLimiter(time.Hour)

	if !limiter.allow("/sys/class/video4linux/video0/device/uevent") {
		t.Fatal("first call for a key must be allowed")
	}
}

func TestWarnLimiter_SecondCallWithinIntervalSuppressed(t *testing.T) {
	t.Parallel()

	limiter, advance := newFrozenWarnLimiterWithAdvance(2 * time.Hour)

	limiter.allow("key")

	advance(time.Hour)

	if limiter.allow("key") {
		t.Fatal("call within the interval must be suppressed")
	}
}

func TestWarnLimiter_AllowedAgainAfterInterval(t *testing.T) {
	t.Parallel()

	limiter, advance := newFrozenWarnLimiterWithAdvance(time.Hour)

	limiter.allow("key")

	advance(time.Hour)

	if !limiter.allow("key") {
		t.Fatal("call after the interval must be allowed again")
	}
}

func TestWarnLimiter_KeysAreIndependent(t *testing.T) {
	t.Parallel()

	limiter := newFrozenWarnLimiter(time.Hour)

	limiter.allow("video0")

	if !limiter.allow("video1") {
		t.Fatal("a different key must not be suppressed by another key's warning")
	}
}
