package poller

import (
	"math/bits"
	"math/rand"
	"time"
)

const DefaultMaxBackoff = 5 * time.Minute

type Scheduler struct {
	base       time.Duration
	jitter     time.Duration
	maxBackoff time.Duration
	rng        *rand.Rand
}

func NewScheduler(base, jitter, maxBackoff time.Duration, seed int64) *Scheduler {
	return &Scheduler{
		base:       base,
		jitter:     jitter,
		maxBackoff: maxBackoff,
		rng:        rand.New(rand.NewSource(seed)),
	}
}

func NewSeed() int64 {
	return time.Now().UnixNano()
}

func (s *Scheduler) NextInterval(consecutiveFailures int) time.Duration {
	base := s.base
	if consecutiveFailures > 0 {
		if s.base >= s.maxBackoff {
			base = s.maxBackoff
		} else {
			maxMultiplier := uint64(s.maxBackoff / s.base)
			if maxMultiplier <= 1 {
				base = s.maxBackoff
			} else {
				maxExponent := bits.Len64(maxMultiplier-1) - 1
				if consecutiveFailures > maxExponent {
					base = s.maxBackoff
				} else {
					base = s.base * (time.Duration(1) << consecutiveFailures)
					if base > s.maxBackoff {
						base = s.maxBackoff
					}
				}
			}
		}
	}

	delta := time.Duration(0)
	if s.jitter > 0 {
		rangeWidth := int64(s.jitter)*2 + 1
		delta = time.Duration(s.rng.Int63n(rangeWidth)-int64(s.jitter)) * time.Nanosecond
	}

	next := base + delta
	if next < time.Second {
		return time.Second
	}
	return next
}
