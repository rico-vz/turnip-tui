package ui

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/charmbracelet/lipgloss"

	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

const (
	gridGap      = 2
	minCardWidth = 36
	islandURLBase = "https://turnip.exchange/island/"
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
	created := "unknown"
	if !createdAt.IsZero() {
		created = createdAt.UTC().Format("2006-01-02 15:04 UTC")
	}

	priceLine := fmt.Sprintf("%d bells", island.TurnipPrice)
	if badges := renderBadges(styles, island); badges != "" {
		priceLine += "  " + badges
	}

	description := truncate(island.Description, 72)
	lines := []string{
		renderTitleLine(styles, island, innerWidth),
		styles.CardPrice.Render(priceLine),
		styles.CardMeta.Render(fmt.Sprintf("Queue: %s   Fee: %d", sanitizeForTerminal(zeroFallback(island.Queued, "n/a")), island.Fee)),
		styles.CardMeta.Render(fmt.Sprintf("Fruit: %s   Hemisphere: %s", sanitizeForTerminal(zeroFallback(island.Fruit, "unknown")), sanitizeForTerminal(zeroFallback(island.Hemisphere, "unknown")))),
		styles.CardMeta.Render("Created: " + created),
		styles.CardDesc.Render(description),
	}

	return cardStyle.Render(strings.Join(lines, "\n"))
}

func zeroFallback(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func truncate(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(strings.TrimSpace(sanitizeForTerminal(s)))
	if len(runes) <= max {
		if len(runes) == 0 {
			return "No description provided."
		}
		return string(runes)
	}
	if max <= 3 {
		return string(runes[:max])
	}
	return string(runes[:max-3]) + "..."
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

func renderBadges(styles Styles, island turnipexchange.Island) string {
	badges := make([]string, 0, 3)
	if island.DiscordOnly > 0 {
		badges = append(badges, styles.BadgeDiscord.Render("DISC"))
	}
	if island.PatreonOnly > 0 {
		badges = append(badges, styles.BadgePatreon.Render("PTRN"))
	}
	if isTreasureIsland(island.Description) {
		badges = append(badges, styles.BadgeTreasure.Render("⚠ TREASURE"))
	}
	return strings.Join(badges, " ")
}

func isTreasureIsland(desc string) bool {
	return strings.Contains(strings.ToLower(desc), "treasure island")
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
