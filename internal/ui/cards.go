package ui

import (
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/lipgloss"

	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

const (
	gridGap             = 2
	minCardWidth        = 36
	metaLeftColumnWidth = 20
	metaMinGap          = 3
	islandURLBase       = "https://turnip.exchange/island/"
	maxBellPostAge      = 12 * time.Hour
)

func ColumnsForWidth(width int) int {
	if width >= (2*minCardWidth)+gridGap {
		return 2
	}
	return 1
}

func RenderCards(styles Styles, islands []turnipexchange.Island, minPrice int, width int) string {
	if len(islands) == 0 {
		return styles.Empty.Render("No islands available yet. Waiting for next poll...")
	}

	columns := ColumnsForWidth(width)
	cardWidth := width
	if columns == 2 {
		cardWidth = (width - gridGap) / 2
	}

	rendered := make([]string, 0, len(islands))
	for _, island := range islands {
		rendered = append(rendered, renderCard(styles, island, minPrice, cardWidth))
	}

	if columns == 1 {
		rows := make([]string, 0, len(rendered))
		rowStyle := styles.Body.Copy().Width(width)
		for _, row := range rendered {
			rows = append(rows, rowStyle.Render(row))
		}
		return strings.Join(rows, "\n")
	}

	rows := make([]string, 0, (len(rendered)+1)/2)
	rowStyle := styles.Body.Copy().Width(width)
	for i := 0; i < len(rendered); i += 2 {
		left := rendered[i]
		right := styles.Body.Copy().Width(cardWidth).Render("")
		if i+1 < len(rendered) {
			right = rendered[i+1]
		}
		row := lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", gridGap), right)
		rows = append(rows, rowStyle.Render(row))
	}
	return strings.Join(rows, "\n")
}

func renderCard(styles Styles, island turnipexchange.Island, minPrice, cardWidth int) string {
	cardStyle := styles.Card.Copy()
	if island.TurnipPrice >= minPrice {
		cardStyle = styles.CardHighlight.Copy()
	}

	innerWidth := cardWidth - cardStyle.GetHorizontalFrameSize()
	if innerWidth < (minCardWidth - cardStyle.GetHorizontalFrameSize()) {
		innerWidth = minCardWidth - cardStyle.GetHorizontalFrameSize()
	}
	cardStyle = cardStyle.Width(innerWidth)

	createdAt := island.CreationTimestamp()
	now := time.Now().UTC()

	priceLine := renderMetaLine(
		fmt.Sprintf("%d bells", island.TurnipPrice),
		fmt.Sprintf("Posted %s", postedAgo(createdAt, now)),
	)
	badges := renderBadges(styles, island, now)

	lines := []string{
		renderTitleLine(styles, island, innerWidth),
		styles.CardPrice.Render(priceLine),
		renderFlagsLine(styles, badges),
		styles.CardMeta.Render(renderMetaLine(
			fmt.Sprintf("Queue: %s", sanitizeForTerminal(zeroFallback(island.Queued, "n/a"))),
			fmt.Sprintf("Fee: %d", island.Fee),
		)),
		styles.CardMeta.Render(renderMetaLine(
			fmt.Sprintf("Fruit: %s", titleizeFirst(zeroFallback(island.Fruit, "unknown"))),
			fmt.Sprintf("Hemisphere: %s", titleizeFirst(zeroFallback(island.Hemisphere, "unknown"))),
		)),
	}

	return cardStyle.Render(strings.Join(lines, "\n"))
}

func zeroFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func titleizeFirst(s string) string {
	clean := strings.TrimSpace(sanitizeForTerminal(s))
	if clean == "" {
		return ""
	}
	runes := []rune(clean)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}

func renderTitleLine(styles Styles, island turnipexchange.Island, _ int) string {
	link := renderIslandLink(styles, island)
	if link == "" {
		return styles.CardTitle.Render(sanitizeForTerminal(island.Name))
	}

	return link + " " + styles.CardTitle.Render(sanitizeForTerminal(island.Name))
}

func renderIslandLink(styles Styles, island turnipexchange.Island) string {
	url := islandURL(island)
	if url == "" {
		return ""
	}
	return terminalHyperlink(url, styles.CardLink.Render("[↗]"))
}

func islandURL(island turnipexchange.Island) string {
	code := strings.TrimSpace(island.TurnipCode)
	if code == "" {
		return ""
	}
	return islandURLBase + code
}

func terminalHyperlink(url, label string) string {
	return "\x1b]8;;" + url + "\x1b\\" + label + "\x1b]8;;\x1b\\"
}

func postedAgo(createdAt, now time.Time) string {
	if createdAt.IsZero() {
		return "unknown"
	}
	if now.Before(createdAt) {
		return "just now"
	}
	return humanizeAge(now.Sub(createdAt))
}

func humanizeAge(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return pluralDuration(int64(d/time.Minute), "minute")
	}
	if d > maxBellPostAge {
		return "12 hours ago"
	}
	return pluralDuration(int64(d/time.Hour), "hour")
}

func pluralDuration(value int64, unit string) string {
	count := int(value)
	if count <= 1 {
		return fmt.Sprintf("%d %s ago", count, unit)
	}
	return fmt.Sprintf("%d %ss ago", count, unit)
}

func renderBadges(styles Styles, island turnipexchange.Island, now time.Time) string {
	badges := make([]string, 0, 3)
	if island.DiscordOnly > 0 {
		badges = append(badges, styles.BadgeDiscord.Render("DISC"))
	}
	if island.PatreonOnly > 0 {
		badges = append(badges, styles.BadgePatreon.Render("PTRN"))
	}
	if isTreasureIsland(island.Description) || isStalePost(island.CreationTimestamp(), now) {
		badges = append(badges, styles.BadgeTreasure.Render("TREASURE ISLAND"))
	}
	return strings.Join(badges, " ")
}

func renderFlagsLine(styles Styles, badges string) string {
	if badges == "" {
		return styles.CardMeta.Render(" ")
	}
	return badges
}

func renderMetaLine(left, right string) string {
	gap := metaLeftColumnWidth - lipgloss.Width(left)
	if gap < metaMinGap {
		gap = metaMinGap
	}
	return left + strings.Repeat(" ", gap) + right
}

func isTreasureIsland(desc string) bool {
	return strings.Contains(strings.ToLower(desc), "treasure island")
}

func isTwitchPromo(desc string) bool {
	desc = strings.ToLower(desc)
	return strings.Contains(desc, "twitch stream") || strings.Contains(desc, "twitch:")
}

func filterVisibleIslands(islands []turnipexchange.Island, hideTwitchPromos bool) []turnipexchange.Island {
	if !hideTwitchPromos {
		return islands
	}

	filtered := make([]turnipexchange.Island, 0, len(islands))
	for _, island := range islands {
		if isTwitchPromo(island.Description) {
			continue
		}
		filtered = append(filtered, island)
	}
	return filtered
}

func isStalePost(createdAt, now time.Time) bool {
	if createdAt.IsZero() {
		return false
	}
	return now.Sub(createdAt) > maxBellPostAge
}

func sanitizeForTerminal(s string) string {
	return strings.Map(func(r rune) rune {
		switch r {
		case '\n', '\r', '\t':
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
}
