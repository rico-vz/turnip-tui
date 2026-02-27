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
