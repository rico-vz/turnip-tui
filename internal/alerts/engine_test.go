package alerts

import (
	"testing"

	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

func TestEvaluateAlertsOnlyOncePerIsland(t *testing.T) {
	engine := NewEngine()
	island := turnipexchange.Island{Name: "Alpha", CreationTime: "2026-02-27 01:00:00", TurnipPrice: 600}

	first := engine.Evaluate([]turnipexchange.Island{island}, 500)
	second := engine.Evaluate([]turnipexchange.Island{island}, 500)

	if len(first) != 1 {
		t.Fatalf("expected first pass to alert once, got %d", len(first))
	}
	if len(second) != 0 {
		t.Fatalf("expected second pass no alerts, got %d", len(second))
	}
}

func TestEvaluateAlertsWhenPriceCrossesThresholdLater(t *testing.T) {
	engine := NewEngine()
	low := turnipexchange.Island{Name: "Beta", CreationTime: "2026-02-27 01:00:00", TurnipPrice: 300}
	high := turnipexchange.Island{Name: "Beta", CreationTime: "2026-02-27 01:00:00", TurnipPrice: 550}

	before := engine.Evaluate([]turnipexchange.Island{low}, 500)
	after := engine.Evaluate([]turnipexchange.Island{high}, 500)

	if len(before) != 0 {
		t.Fatalf("expected no alert below threshold, got %d", len(before))
	}
	if len(after) != 1 {
		t.Fatalf("expected alert when threshold met, got %d", len(after))
	}
}

func TestEvaluateAlertsAfterThresholdLowered(t *testing.T) {
	engine := NewEngine()
	island := turnipexchange.Island{Name: "Gamma", CreationTime: "2026-02-27 01:00:00", TurnipPrice: 480}

	initial := engine.Evaluate([]turnipexchange.Island{island}, 500)
	lowered := engine.Evaluate([]turnipexchange.Island{island}, 450)

	if len(initial) != 0 {
		t.Fatalf("expected no alert at 500 threshold, got %d", len(initial))
	}
	if len(lowered) != 1 {
		t.Fatalf("expected alert after threshold lowered, got %d", len(lowered))
	}
}

func TestEvaluateAlertsMarksAllEligibleOnFirstPass(t *testing.T) {
	engine := NewEngine()
	islands := []turnipexchange.Island{
		{Name: "A", CreationTime: "2026-02-27 01:00:00", TurnipPrice: 600},
		{Name: "B", CreationTime: "2026-02-27 01:01:00", TurnipPrice: 620},
		{Name: "C", CreationTime: "2026-02-27 01:02:00", TurnipPrice: 640},
	}

	first := engine.Evaluate(islands, 500)
	second := engine.Evaluate(islands, 500)

	if len(first) != 3 {
		t.Fatalf("expected first pass to alert all 3 islands, got %d", len(first))
	}
	if len(second) != 0 {
		t.Fatalf("expected second pass to alert 0 islands, got %d", len(second))
	}
}

func TestEvaluateAlertsDoesNotReAlertWhenCreationTimeChangesButMessageIDSame(t *testing.T) {
	engine := NewEngine()
	firstPoll := turnipexchange.Island{
		Name:         "Sharese's Island",
		MessageID:    "1000000000000000001",
		CreationTime: "2026-02-27 07:21:37",
		TurnipPrice:  660,
	}
	secondPoll := turnipexchange.Island{
		Name:         "Sharese's Island",
		MessageID:    "1000000000000000001",
		CreationTime: "2026-02-27 08:21:37",
		TurnipPrice:  660,
	}

	first := engine.Evaluate([]turnipexchange.Island{firstPoll}, 500)
	second := engine.Evaluate([]turnipexchange.Island{secondPoll}, 500)

	if len(first) != 1 {
		t.Fatalf("expected first pass to alert once, got %d", len(first))
	}
	if len(second) != 0 {
		t.Fatalf("expected second pass to remain deduped by messageID, got %d", len(second))
	}
}

func TestIdentityKeyPrefersMessageID(t *testing.T) {
	island := turnipexchange.Island{
		MessageID:    "1000000000000000001",
		TurnipCode:   "ABC123",
		Name:         "Alpha",
		CreationTime: "2026-02-27 01:00:00",
	}
	if got := IdentityKey(island); got != "msg:1000000000000000001" {
		t.Fatalf("unexpected messageID identity key: %q", got)
	}
}

func TestIdentityKeyFallsBackToTurnipCode(t *testing.T) {
	island := turnipexchange.Island{
		MessageID:  "not-a-snowflake",
		TurnipCode: "AbC123",
	}
	if got := IdentityKey(island); got != "code:abc123" {
		t.Fatalf("unexpected turnipCode identity key: %q", got)
	}
}
