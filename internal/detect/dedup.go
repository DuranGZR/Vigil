package detect

import (
	"fmt"
	"sync"
	"time"
)

// Decision reports how an error event should be handled for deduplication and LLM dispatch.
type Decision struct {
	AllowLLM          bool
	IsDuplicate       bool
	Count             int
	SuppressionReason string
}

type sigEntry struct {
	count        int
	lastAnalyzed time.Time
	hasAnalyzed  bool
}

// Gate enforces per-signature deduplication/cooldown and a sliding 1-minute LLM circuit breaker.
type Gate struct {
	mu                sync.Mutex
	cooldown          time.Duration
	maxAnalysesPerMin int
	now               func() time.Time
	entries           map[string]*sigEntry
	recentDispatches  []time.Time
}

// NewGate constructs a Gate with the specified cooldown and per-minute LLM budget.
func NewGate(cooldown time.Duration, maxAnalysesPerMin int, nowFn func() time.Time) *Gate {
	if cooldown <= 0 {
		cooldown = 60 * time.Second
	}
	if maxAnalysesPerMin < 1 {
		maxAnalysesPerMin = 5
	}
	if nowFn == nil {
		nowFn = time.Now
	}
	return &Gate{
		cooldown:          cooldown,
		maxAnalysesPerMin: maxAnalysesPerMin,
		now:               nowFn,
		entries:           make(map[string]*sigEntry),
	}
}

// Evaluate records an occurrence of signature and decides whether to dispatch an LLM analysis.
func (g *Gate) Evaluate(signature string) Decision {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	g.pruneDispatchesLocked(now)

	ent, exists := g.entries[signature]
	if !exists {
		ent = &sigEntry{}
		g.entries[signature] = ent
	}
	ent.count++

	if ent.hasAnalyzed && now.Sub(ent.lastAnalyzed) < g.cooldown {
		return Decision{
			AllowLLM:          false,
			IsDuplicate:       true,
			Count:             ent.count,
			SuppressionReason: fmt.Sprintf("cooldown active (%s remaining)", (g.cooldown - now.Sub(ent.lastAnalyzed)).Round(time.Second)),
		}
	}

	if len(g.recentDispatches) >= g.maxAnalysesPerMin {
		return Decision{
			AllowLLM:          false,
			IsDuplicate:       exists,
			Count:             ent.count,
			SuppressionReason: fmt.Sprintf("circuit breaker: max %d analyses/min reached", g.maxAnalysesPerMin),
		}
	}

	ent.hasAnalyzed = true
	ent.lastAnalyzed = now
	g.recentDispatches = append(g.recentDispatches, now)

	return Decision{
		AllowLLM:    true,
		IsDuplicate: exists,
		Count:       ent.count,
	}
}

// ForceAllow clears the cooldown for signature and records a manual dispatch.
// It bypasses both cooldown and the automatic circuit breaker for explicit user requests.
func (g *Gate) ForceAllow(signature string) Decision {
	g.mu.Lock()
	defer g.mu.Unlock()

	now := g.now()
	g.pruneDispatchesLocked(now)

	ent, exists := g.entries[signature]
	if !exists {
		ent = &sigEntry{count: 1}
		g.entries[signature] = ent
	}
	ent.hasAnalyzed = true
	ent.lastAnalyzed = now
	g.recentDispatches = append(g.recentDispatches, now)

	return Decision{
		AllowLLM:    true,
		IsDuplicate: exists,
		Count:       ent.count,
	}
}

// Count returns the total recorded occurrences for signature.
func (g *Gate) Count(signature string) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	if ent, ok := g.entries[signature]; ok {
		return ent.count
	}
	return 0
}

// Reset clears deduplication and cooldown state for signature so a recurrence alerts fresh.
func (g *Gate) Reset(signature string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.entries, signature)
}

// ResetAll clears deduplication and cooldown state for all signatures.
func (g *Gate) ResetAll() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.entries = make(map[string]*sigEntry)
}

func (g *Gate) pruneDispatchesLocked(now time.Time) {
	cutoff := now.Add(-time.Minute)
	keep := g.recentDispatches[:0]
	for _, ts := range g.recentDispatches {
		if ts.After(cutoff) {
			keep = append(keep, ts)
		}
	}
	g.recentDispatches = keep
}
