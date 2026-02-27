package poller

import (
	"testing"
	"time"
)

func TestNextIntervalWithoutFailuresStaysInJitterRange(t *testing.T) {
	s := NewScheduler(45*time.Second, 15*time.Second, DefaultMaxBackoff, 1)
	got := s.NextInterval(0)

	min := 30 * time.Second
	max := 60 * time.Second
	if got < min || got > max {
		t.Fatalf("interval %v out of range [%v,%v]", got, min, max)
	}
}

func TestBackoffGrowsAndCaps(t *testing.T) {
	s := NewScheduler(45*time.Second, 0, 5*time.Minute, 1)

	if got := s.NextInterval(1); got != 90*time.Second {
		t.Fatalf("expected 90s, got %v", got)
	}
	if got := s.NextInterval(2); got != 180*time.Second {
		t.Fatalf("expected 180s, got %v", got)
	}
	if got := s.NextInterval(5); got != 5*time.Minute {
		t.Fatalf("expected capped 5m, got %v", got)
	}
}

func TestBackoffLargeFailureStreakStillCapsAtMax(t *testing.T) {
	s := NewScheduler(45*time.Second, 0, 5*time.Minute, 1)

	if got := s.NextInterval(63); got != 5*time.Minute {
		t.Fatalf("expected capped 5m on large failure streak, got %v", got)
	}
}
