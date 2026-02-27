package ui

import "github.com/charmbracelet/lipgloss"

type Styles struct {
	App           lipgloss.Style
	Body          lipgloss.Style
	Header        lipgloss.Style
	Footer        lipgloss.Style
	ErrorBanner   lipgloss.Style
	WarningBanner lipgloss.Style
	Card          lipgloss.Style
	CardHighlight lipgloss.Style
	CardTitle     lipgloss.Style
	CardPrice     lipgloss.Style
	CardMeta      lipgloss.Style
	CardDesc      lipgloss.Style
	Empty         lipgloss.Style
}

func NewStyles() Styles {
	ocean := lipgloss.Color("#10283A")
	shore := lipgloss.Color("#1A3A4E")
	leaf := lipgloss.Color("#72B77F")
	mint := lipgloss.Color("#BEE2C3")
	coral := lipgloss.Color("#FF9E80")
	sand := lipgloss.Color("#F4E3C1")
	foam := lipgloss.Color("#D8F2EA")
	warn := lipgloss.Color("#E5B95C")
	ink := lipgloss.Color("#08131D")

	return Styles{
		App: lipgloss.NewStyle().
			Foreground(foam),
		Body: lipgloss.NewStyle().
			Foreground(foam),
		Header: lipgloss.NewStyle().
			Foreground(foam).
			Background(shore).
			Bold(true).
			Padding(0, 1),
		Footer: lipgloss.NewStyle().
			Foreground(sand).
			Background(ocean).
			Padding(0, 1),
		ErrorBanner: lipgloss.NewStyle().
			Foreground(ink).
			Background(coral).
			Bold(true).
			Padding(0, 1),
		WarningBanner: lipgloss.NewStyle().
			Foreground(ink).
			Background(warn).
			Bold(true).
			Padding(0, 1),
		Card: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(leaf).
			Padding(0, 1),
		CardHighlight: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(coral).
			Padding(0, 1),
		CardTitle: lipgloss.NewStyle().Foreground(mint).Bold(true),
		CardPrice: lipgloss.NewStyle().Foreground(coral).Bold(true),
		CardMeta:  lipgloss.NewStyle().Foreground(foam),
		CardDesc:  lipgloss.NewStyle().Foreground(sand).Faint(true),
		Empty: lipgloss.NewStyle().
			Foreground(foam).
			Padding(1, 2),
	}
}
