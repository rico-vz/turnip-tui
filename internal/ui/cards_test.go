package ui

import (
	"strings"
	"testing"

	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

func TestColumnsForWidthCollapsesToOne(t *testing.T) {
	if got := ColumnsForWidth(60); got != 1 {
		t.Fatalf("expected 1 column for narrow width, got %d", got)
	}
}

func TestColumnsForWidthUsesTwoOnWideScreens(t *testing.T) {
	if got := ColumnsForWidth(100); got != 2 {
		t.Fatalf("expected 2 columns for wide width, got %d", got)
	}
}

func TestRenderCardsContainsIslandNames(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{
			Name:         "A",
			TurnipPrice:  650,
			CreationTime: "2026-02-27 01:00:00",
			Description:  "hello",
		},
		{
			Name:         "B",
			TurnipPrice:  250,
			CreationTime: "2026-02-27 01:01:00",
			Description:  "world",
		},
	}
	rendered := RenderCards(styles, islands, 500, 100)
	if !strings.Contains(rendered, "A") || !strings.Contains(rendered, "B") {
		t.Fatalf("rendered cards did not include island names")
	}
}

func TestSanitizeForTerminalRemovesControlCharacters(t *testing.T) {
	input := "hello\tworld\nline\x00end\r"
	got := sanitizeForTerminal(input)
	if strings.ContainsRune(got, '\x00') {
		t.Fatalf("expected NUL to be removed, got %q", got)
	}
	if strings.Contains(got, "\n") || strings.Contains(got, "\r") || strings.Contains(got, "\t") {
		t.Fatalf("expected newlines/tabs/carriage returns normalized, got %q", got)
	}
}

func TestTruncateReturnsFallbackForSanitizedEmptyText(t *testing.T) {
	got := truncate("\x00\x01\x02", 72)
	if got != "No description provided." {
		t.Fatalf("expected fallback text, got %q", got)
	}
}

func TestRenderCardsSingleColumnPath(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "Solo", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", Description: "desc"},
	}
	rendered := RenderCards(styles, islands, 400, 60)
	if !strings.Contains(rendered, "Solo") {
		t.Fatalf("expected single column render to include island name")
	}
}

func TestRenderCardsTwoColumnOddFillerPath(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "A", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", Description: "desc"},
		{Name: "B", TurnipPrice: 400, CreationTime: "2026-02-27 01:00:00", Description: "desc"},
		{Name: "C", TurnipPrice: 300, CreationTime: "2026-02-27 01:00:00", Description: "desc"},
	}
	rendered := RenderCards(styles, islands, 400, 100)
	if !strings.Contains(rendered, "A") || !strings.Contains(rendered, "C") {
		t.Fatalf("expected two-column render to include all card names")
	}
}

func TestZeroFallbackBehavior(t *testing.T) {
	if got := zeroFallback("", "n/a"); got != "n/a" {
		t.Fatalf("expected fallback, got %q", got)
	}
	if got := zeroFallback("value", "n/a"); got != "value" {
		t.Fatalf("expected original value, got %q", got)
	}
}

func TestTruncateBranches(t *testing.T) {
	if got := truncate("abc", 0); got != "" {
		t.Fatalf("expected empty string for max<=0, got %q", got)
	}
	if got := truncate("abc", 3); got != "abc" {
		t.Fatalf("expected exact boundary text, got %q", got)
	}
	if got := truncate("abcdef", 2); got != "ab" {
		t.Fatalf("expected small-max branch, got %q", got)
	}
	if got := truncate("abcdefghijklmnopqrstuvwxyz", 10); got != "abcdefg..." {
		t.Fatalf("expected ellipsis truncation, got %q", got)
	}
}
