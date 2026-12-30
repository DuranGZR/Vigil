package detect

import (
	"sync"
	"time"
)

const (
	sparkBuckets   = 12
	sparkBucketDur = 10 * time.Second // 12 x 10s = 2-minute sliding window
)

var sparkGlyphs = []rune{'·', '▁', '▂', '▃', '▄', '▅', '▆', '▇', '█'}

// ActivityTracker maintains a fixed-memory 2-minute sliding bucket histogram for monochrome sparklines.
type ActivityTracker struct {
	mu      sync.Mutex
	buckets [sparkBuckets]int
	lastIdx int64
	init    bool
}

// NewActivityTracker returns an empty ActivityTracker.
func NewActivityTracker() *ActivityTracker {
	return &ActivityTracker{}
}

// Record increments the bucket corresponding to now.
func (a *ActivityTracker) Record(now time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()

	idx := now.Unix() / int64(sparkBucketDur/time.Second)
	a.advanceLocked(idx)
	a.buckets[sparkBuckets-1]++
}

// Render returns a 12-character monochrome Unicode sparkline and reports whether the latest bucket spikes.
func (a *ActivityTracker) Render(now time.Time) (bars string, isSpike bool) {
	a.mu.Lock()
	defer a.mu.Unlock()

	if a.init {
		idx := now.Unix() / int64(sparkBucketDur/time.Second)
		a.advanceLocked(idx)
	}

	maxVal := 0
	priorSum := 0
	priorNonZero := 0
	for i, v := range a.buckets {
		if v > maxVal {
			maxVal = v
		}
		if i < sparkBuckets-1 && v > 0 {
			priorSum += v
			priorNonZero++
		}
	}

	runes := make([]rune, sparkBuckets)
	for i, v := range a.buckets {
		if v == 0 || maxVal == 0 {
			runes[i] = sparkGlyphs[0]
			continue
		}
		level := 1 + (v*(len(sparkGlyphs)-2))/maxVal
		if level >= len(sparkGlyphs) {
			level = len(sparkGlyphs) - 1
		}
		runes[i] = sparkGlyphs[level]
	}

	latest := a.buckets[sparkBuckets-1]
	if priorNonZero == 0 {
		isSpike = latest >= 5
	} else {
		mean := float64(priorSum) / float64(priorNonZero)
		isSpike = latest >= 3 && float64(latest) >= 3.0*mean
	}

	return string(runes), isSpike
}

func (a *ActivityTracker) advanceLocked(curIdx int64) {
	if !a.init {
		a.lastIdx = curIdx
		a.init = true
		return
	}
	delta := curIdx - a.lastIdx
	if delta <= 0 {
		return
	}
	if delta >= sparkBuckets {
		for i := range a.buckets {
			a.buckets[i] = 0
		}
	} else {
		shift := int(delta)
		copy(a.buckets[:sparkBuckets-shift], a.buckets[shift:])
		for i := sparkBuckets - shift; i < sparkBuckets; i++ {
			a.buckets[i] = 0
		}
	}
	a.lastIdx = curIdx
}
