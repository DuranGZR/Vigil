package tui

import (
	"context"
	"time"

	"github.com/DuranGZR/Vigil/internal/agent"
	"github.com/DuranGZR/Vigil/internal/config"
	"github.com/DuranGZR/Vigil/internal/detect"
	"github.com/DuranGZR/Vigil/internal/docker"
	"github.com/DuranGZR/Vigil/internal/llm"
	"github.com/DuranGZR/Vigil/internal/notify"
)

// NewDemoModel builds a pre-populated cockpit AppModel with realistic Docker Compose incidents
// for visual previews, documentation screenshots, and layout verification tests.
func NewDemoModel(width, height int) *AppModel {
	cfg := config.Default()
	m := NewAppModel(context.Background(), Options{
		Config:     cfg,
		Notifier:   notify.NewDispatcher(false, false, nil),
		SourceRoot: `C:\Projects\active\shop-api`,
	})
	m.width = width
	m.height = height
	m.mode = modeCockpit
	m.activeTarget = &docker.Target{
		Kind: docker.TargetKindCompose,
		Name: "shop-api",
		Containers: []docker.ContainerInfo{
			{ID: "c1", Name: "shop-api-1", ComposeProject: "shop-api", ComposeService: "api"},
			{ID: "c2", Name: "shop-worker-1", ComposeProject: "shop-api", ComposeService: "worker"},
			{ID: "c3", Name: "shop-postgres-1", ComposeProject: "shop-api", ComposeService: "postgres"},
		},
	}
	m.linesSeen = 1842
	m.totalTokens = 685

	logs := []string{
		"[api] 10:02:11 INFO  POST /api/v1/checkout 200 18ms",
		"[worker] 10:02:12 INFO  job.email_receipt completed id=984",
		"[postgres] 10:02:13 WARN  connection pool at 85% (17/20)",
		"[api] 10:02:14 ERROR TypeError: Cannot read properties of undefined (reading 'discount')",
		"[api] 10:02:14     at calculateTotal (/app/src/orders.ts:42:34)",
		"[api] 10:02:14     at checkoutHandler (/app/src/routes/checkout.ts:19:18)",
		"[worker] 10:02:16 INFO  retry queue healthy depth=0",
		"[postgres] 10:02:17 INFO  checkpoint complete 42ms",
		"[api] 10:02:18 ERROR GET /api/v1/orders/412 500 22ms",
	}
	for _, l := range logs {
		m.logRing.Push(l)
	}

	ts := time.Date(2026, 12, 30, 10, 2, 14, 0, time.Local)
	ev1 := detect.ErrorEvent{
		ID:            "evt-1",
		Signature:     "sig-orders-42",
		ContainerID:   "c1",
		ContainerName: "shop-api-1",
		Service:       "api",
		Severity:      detect.SeverityError,
		Headline:      "TypeError: Cannot read properties of undefined (reading 'discount')",
		ContextLines: []string{
			"[api] 10:02:11 INFO  POST /api/v1/checkout 200 18ms",
			"[postgres] 10:02:13 WARN  connection pool at 85% (17/20)",
		},
		RawBlock:   "TypeError: Cannot read properties of undefined (reading 'discount')\n    at calculateTotal (/app/src/orders.ts:42:34)\n    at checkoutHandler (/app/src/routes/checkout.ts:19:18)",
		SourceFile: "/app/src/orders.ts",
		SourceLine: 42,
		Timestamp:  ts,
		Count:      4,
	}
	diag1 := agent.Diagnosis{
		EventID:      ev1.ID,
		Signature:    ev1.Signature,
		Summary:      "calculateTotal() crashes when cart is missing or undefined on /checkout.",
		RootCause:    "checkoutHandler() passes req.body.cart straight to calculateTotal() after a recent refactor in git_diff removed the empty-cart guard.",
		AffectedFile: "src/orders.ts",
		AffectedLine: 42,
		RelatedFiles: []string{"src/routes/checkout.ts:19"},
		CodeSnippet: `File: src/orders.ts (lines 39-45)
  39 | export function calculateTotal(cart: Cart) {
  40 |   const subtotal = cart.items.reduce((s, i) => s + i.price, 0)
  41 |   const shipping = subtotal > 500 ? 0 : 39
  42 |   const finalTotal = subtotal + shipping - cart.promo.discount
  43 |   return Math.max(0, finalTotal)
  44 | }`,
		GitDiffHint: "-  if (!cart?.promo) return subtotal + shipping\n+  const finalTotal = subtotal + shipping - cart.promo.discount",
		Evidence: []string{
			"src/orders.ts:42 dereferences cart.promo.discount without checking cart.promo",
			"git_diff shows optional chaining removed from checkout.ts:19 in the last edit",
		},
		SuggestedFix: "Use `cart.promo?.discount ?? 0` at src/orders.ts:42 and return HTTP 400 when cart is empty in checkout.ts:19.",
		Verification: "npm test -- orders.spec.ts",
		StepsUsed:    3,
		ToolsCalled:  []string{"read_file", "git_diff", "docker_logs"},
		Usage:        llm.Usage{TotalTokens: 685},
		GeneratedAt:  ts,
	}
	diag1.FixPrompt = agent.BuildFixPrompt(ev1, diag1, agent.PromptBundleOptions{RepeatCount: 4, IsSpike: true})
	diag1.CompactPrompt = agent.BuildCompactPrompt(ev1, diag1, agent.PromptBundleOptions{RepeatCount: 4, IsSpike: true})

	ev2 := detect.ErrorEvent{
		ID:            "evt-2",
		Signature:     "sig-pg-pool",
		ContainerID:   "c3",
		ContainerName: "shop-postgres-1",
		Service:       "postgres",
		Severity:      detect.SeverityFatal,
		Headline:      "remaining connection slots are reserved for superuser",
		SourceFile:    "/app/src/db/pool.ts",
		SourceLine:    14,
		Timestamp:     ts.Add(-3 * time.Minute),
		Count:         1,
	}
	ev3 := detect.ErrorEvent{
		ID:            "evt-3",
		Signature:     "sig-worker-timeout",
		ContainerID:   "c2",
		ContainerName: "shop-worker-1",
		Service:       "worker",
		Severity:      detect.SeverityError,
		Headline:      "ETIMEDOUT connecting to smtp.mailtrap.io:587",
		Timestamp:     ts.Add(-7 * time.Minute),
		Count:         2,
	}

	now := time.Now()
	t1 := detect.NewActivityTracker()
	for _, offset := range []time.Duration{-60, -40, -30, -20, -10, -5, -4, -3, -2, -1} {
		t1.Record(now.Add(offset * time.Second))
	}
	t2 := detect.NewActivityTracker()
	t2.Record(now.Add(-50 * time.Second))
	t2.Record(now.Add(-20 * time.Second))
	t2.Record(now.Add(-5 * time.Second))
	t3 := detect.NewActivityTracker()
	t3.Record(now.Add(-90 * time.Second))
	t3.Record(now.Add(-60 * time.Second))

	m.statsByID["c1"] = docker.ContainerStats{ContainerID: "c1", Service: "api", CPUPercent: 11.4, MemPercent: 48}
	m.statsByID["c2"] = docker.ContainerStats{ContainerID: "c2", Service: "worker", CPUPercent: 2.8, MemPercent: 31}
	m.statsByID["c3"] = docker.ContainerStats{ContainerID: "c3", Service: "postgres", CPUPercent: 4.1, MemPercent: 62}

	m.incidents = []*Incident{
		{Event: ev1, Count: 4, State: IncidentDiagnosed, Diagnosis: &diag1, Activity: t1},
		{Event: ev2, Count: 1, State: IncidentAnalyzing, Activity: t2},
		{Event: ev3, Count: 2, State: IncidentSuppressed, SuppressedWhy: "cooldown active (42s left)", Activity: t3},
	}
	m.sigIndex[ev1.Signature] = 0
	m.sigIndex[ev2.Signature] = 1
	m.sigIndex[ev3.Signature] = 2
	m.selectedIdx = 0
	m.flashMsg = "copied prompt to clipboard"
	m.flashUntil = time.Now().Add(time.Hour)
	return m
}
