package ui

import (
	"strings"
	"testing"
	"time"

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

func TestRenderCardsShowsDiscordBadge(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "Disc", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", DiscordOnly: 1, Description: "desc"},
	}
	rendered := RenderCards(styles, islands, 400, 60)
	if !strings.Contains(rendered, "DISC") {
		t.Fatalf("expected DISC badge in render")
	}
}

func TestRenderCardsShowsPatreonBadge(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "Ptrn", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", PatreonOnly: 1, Description: "desc"},
	}
	rendered := RenderCards(styles, islands, 400, 60)
	if !strings.Contains(rendered, "PTRN") {
		t.Fatalf("expected PTRN badge in render")
	}
}

func TestRenderCardsShowsTreasureBadgeFromDescription(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "Treasure", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", Description: "Come visit my TrEaSuRe IsLaNd today"},
	}
	rendered := RenderCards(styles, islands, 400, 60)
	if !strings.Contains(rendered, "TREASURE ISLAND") {
		t.Fatalf("expected treasure warning badge in render")
	}
}

func TestRenderCardsNoBadgeWhenFlagsUnsetAndNoTreasureText(t *testing.T) {
	styles := NewStyles()
	islands := []turnipexchange.Island{
		{Name: "Normal", TurnipPrice: 500, CreationTime: "2026-02-27 01:00:00", Description: "regular island"},
	}
	rendered := RenderCards(styles, islands, 400, 60)
	if strings.Contains(rendered, "DISC") || strings.Contains(rendered, "PTRN") || strings.Contains(rendered, "TREASURE ISLAND") {
		t.Fatalf("expected no badges in render")
	}
}

func TestRenderCardsBadgesAreOnOwnLine(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "Inline",
		TurnipPrice:  512,
		CreationTime: "2026-02-27 01:00:00",
		DiscordOnly:  1,
		Description:  "desc",
	}
	rendered := renderCard(styles, island, 400, 60)
	priceIdx := strings.Index(rendered, "bells | Posted")
	discIdx := strings.Index(rendered, "DISC")
	if priceIdx < 0 || discIdx < 0 {
		t.Fatalf("expected both posted line and DISC badge in render")
	}
	if discIdx < priceIdx {
		t.Fatalf("expected badge to appear after posted line")
	}
	if !strings.Contains(rendered[priceIdx:discIdx], "\n") {
		t.Fatalf("expected badge not to render inline with price")
	}
	queueIdx := strings.Index(rendered, "Queue:")
	if queueIdx < 0 || discIdx > queueIdx {
		t.Fatalf("expected badges line before queue line")
	}
}

func TestIsTreasureIslandCaseInsensitive(t *testing.T) {
	if !isTreasureIsland("TrEaSuRe IsLaNd here") {
		t.Fatalf("expected mixed-case treasure island phrase to match")
	}
	if isTreasureIsland("completely normal island") {
		t.Fatalf("did not expect unrelated description to match")
	}
}

func TestRenderCardShowsHyperlinkArrowWhenTurnipCodePresent(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "Linked",
		TurnipPrice:  500,
		TurnipCode:   "ABC123",
		CreationTime: "2026-02-27 01:00:00",
		Description:  "desc",
	}

	rendered := renderCard(styles, island, 400, 60)
	if !strings.Contains(rendered, "https://turnip.exchange/island/ABC123") {
		t.Fatalf("expected island URL to be embedded in hyperlink")
	}
	if !strings.Contains(rendered, "↗") {
		t.Fatalf("expected link arrow to be rendered")
	}
}

func TestRenderCardOmitsHyperlinkArrowWhenTurnipCodeMissing(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "NoLink",
		TurnipPrice:  500,
		CreationTime: "2026-02-27 01:00:00",
		Description:  "desc",
	}

	rendered := renderCard(styles, island, 400, 60)
	if strings.Contains(rendered, "https://turnip.exchange/island/") {
		t.Fatalf("did not expect island URL without turnip code")
	}
	if strings.Contains(rendered, "↗") {
		t.Fatalf("did not expect link arrow without turnip code")
	}
}

func TestIslandURLTrimsWhitespace(t *testing.T) {
	island := turnipexchange.Island{TurnipCode: "  CODE-1  "}
	if got := islandURL(island); got != "https://turnip.exchange/island/CODE-1" {
		t.Fatalf("unexpected island URL: %q", got)
	}
}

func TestRenderTitleLinePrefixesLinkWhenTurnipCodePresent(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:       "Prefix Island",
		TurnipCode: "ABC123",
	}

	line := renderTitleLine(styles, island, 20)
	if !strings.Contains(line, "[↗]") {
		t.Fatalf("expected [↗] prefix in title line")
	}
	if !strings.Contains(line, "Prefix Island") {
		t.Fatalf("expected island name in title line")
	}
}

func TestRenderCardUsesPostedAgoAndOmitsCreatedAndDescription(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "Posted",
		TurnipPrice:  500,
		CreationTime: "2026-02-27 01:00:00",
		Description:  "this text should not appear in card output",
	}
	rendered := renderCard(styles, island, 400, 60)

	if !strings.Contains(rendered, "bells | Posted ") {
		t.Fatalf("expected posted-ago text on price line")
	}
	if strings.Contains(rendered, "Created:") {
		t.Fatalf("did not expect Created line")
	}
	if strings.Contains(rendered, "this text should not appear in card output") {
		t.Fatalf("did not expect description text in rendered card")
	}
}

func TestRenderCardCapitalizesFruitAndHemisphere(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "Caps",
		TurnipPrice:  500,
		CreationTime: "2026-02-27 01:00:00",
		Fruit:        "apple",
		Hemisphere:   "north",
	}
	rendered := renderCard(styles, island, 400, 60)
	if !strings.Contains(rendered, "Fruit: Apple   Hemisphere: North") {
		t.Fatalf("expected fruit and hemisphere to have uppercase first letter")
	}
}

func TestPostedAgoHumanReadable(t *testing.T) {
	now := time.Date(2026, 2, 27, 12, 0, 0, 0, time.UTC)
	created := now.Add(-2 * time.Hour)
	if got := postedAgo(created, now); got != "2 hours ago" {
		t.Fatalf("unexpected postedAgo value: %q", got)
	}
	if got := postedAgo(time.Time{}, now); got != "unknown" {
		t.Fatalf("expected unknown for zero timestamp, got %q", got)
	}
}

func TestRenderCardIncludesSpacerLineWhenNoFlags(t *testing.T) {
	styles := NewStyles()
	island := turnipexchange.Island{
		Name:         "NoFlags",
		TurnipPrice:  500,
		CreationTime: "2026-02-27 01:00:00",
		Description:  "regular island",
	}
	rendered := renderCard(styles, island, 400, 60)

	priceIdx := strings.Index(rendered, "bells | Posted")
	queueIdx := strings.Index(rendered, "Queue:")
	if priceIdx < 0 || queueIdx < 0 {
		t.Fatalf("expected both posted line and queue line in render")
	}
	between := rendered[priceIdx:queueIdx]
	if strings.Count(between, "\n") < 2 {
		t.Fatalf("expected spacer line between posted and queue when no flags")
	}
}
