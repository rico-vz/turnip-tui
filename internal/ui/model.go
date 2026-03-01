package ui

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/rico-vz/turnip-tui/internal/config"
	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

type islandsClient interface {
	FetchIslands(ctx context.Context) ([]turnipexchange.Island, error)
}

type scheduler interface {
	NextInterval(consecutiveFailures int) time.Duration
}

type alertEngine interface {
	Evaluate(islands []turnipexchange.Island, minPrice int) []turnipexchange.Island
}

type audioPlayer interface {
	Play() error
	Warning() string
}

type pollTriggerMsg struct{}

type pollResultMsg struct {
	islands   []turnipexchange.Island
	fetchedAt time.Time
	err       error
}

type clockMsg time.Time

type Model struct {
	cfg       config.Config
	styles    Styles
	viewport  viewport.Model
	client    islandsClient
	scheduler scheduler
	alerts    alertEngine
	player    audioPlayer

	width  int
	height int
	now    time.Time

	islands             []turnipexchange.Island
	minPrice            int
	hideTwitchPromos    bool
	lastSuccess         time.Time
	lastErr             string
	audioWarning        string
	nextPollAt          time.Time
	consecutiveFailures int
	polling             bool
}

func NewModel(cfg config.Config, client islandsClient, scheduler scheduler, alerts alertEngine, player audioPlayer) Model {
	styles := NewStyles()
	vp := viewport.New(0, 0)
	vp.SetContent("Loading islands...")
	vp.Style = styles.Body

	return Model{
		cfg:              cfg,
		styles:           styles,
		viewport:         vp,
		client:           client,
		scheduler:        scheduler,
		alerts:           alerts,
		player:           player,
		minPrice:         cfg.MinPrice,
		hideTwitchPromos: cfg.HideTwitchPromos,
		now:              time.Now(),
		audioWarning:     player.Warning(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		pollNowCmd(),
		clockCmd(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.resizeViewport()

	case tea.KeyMsg:
		key := msg.String()
		switch key {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			if !m.polling {
				cmds = append(cmds, pollNowCmd())
			}
		case "t":
			m.hideTwitchPromos = !m.hideTwitchPromos
		case "+", "=", "-":
			delta := 10
			if key == "-" {
				delta = -10
			}
			m.applyThresholdDelta(delta)
			alertCount := len(m.alerts.Evaluate(m.visibleIslands(), m.minPrice))
			cmds = append(cmds, playAlertsCmd(m.player, coalescedAlertSounds(alertCount)))
		}
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
		m.refreshCards()

	case pollTriggerMsg:
		if m.polling {
			break
		}
		m.polling = true
		cmds = append(cmds, fetchIslandsCmd(m.client))

	case pollResultMsg:
		m.polling = false
		m.now = msg.fetchedAt
		if msg.err != nil {
			m.lastErr = msg.err.Error()
			m.consecutiveFailures++
		} else {
			m.lastErr = ""
			m.consecutiveFailures = 0
			m.islands = msg.islands
			sortIslands(m.islands)
			m.lastSuccess = msg.fetchedAt
			newAlerts := m.alerts.Evaluate(m.visibleIslands(), m.minPrice)
			cmds = append(cmds, playAlertsCmd(m.player, coalescedAlertSounds(len(newAlerts))))
		}

		delay := m.scheduler.NextInterval(m.consecutiveFailures)
		m.nextPollAt = msg.fetchedAt.Add(delay)
		cmds = append(cmds, pollAfterCmd(delay))
		m.refreshCards()
		m.resizeViewport()

	case clockMsg:
		m.now = time.Time(msg)
		cmds = append(cmds, clockCmd())

	default:
		m.viewport, cmd = m.viewport.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	header := m.viewHeader()
	banner := m.viewBanner()
	footer := m.viewFooter()

	body := m.viewport.View()
	root := m.styles.App.Width(m.width).Height(m.height)

	parts := []string{header}
	if banner != "" {
		parts = append(parts, banner)
	}
	parts = append(parts, body, footer)

	return root.Render(strings.Join(parts, "\n"))
}

func (m *Model) applyThresholdDelta(delta int) {
	m.minPrice += delta
	if m.minPrice < 0 {
		m.minPrice = 0
	}
	m.refreshCards()
}

func (m *Model) refreshCards() {
	contentWidth := m.viewport.Width
	if contentWidth <= 0 {
		if m.width > 0 {
			contentWidth = m.width - 2
		} else {
			contentWidth = 80
		}
	}
	if contentWidth < minCardWidth {
		contentWidth = minCardWidth
	}
	m.viewport.SetContent(RenderCards(m.styles, m.visibleIslands(), m.minPrice, contentWidth))
}

func (m Model) visibleIslands() []turnipexchange.Island {
	return filterVisibleIslands(m.islands, m.hideTwitchPromos)
}

func (m *Model) resizeViewport() {
	if m.width <= 0 || m.height <= 0 {
		return
	}

	header := m.viewHeader()
	banner := m.viewBanner()
	footer := m.viewFooter()

	used := lipgloss.Height(header) + lipgloss.Height(footer)
	if banner != "" {
		used += lipgloss.Height(banner)
	}
	bodyHeight := m.height - used
	if bodyHeight < 3 {
		bodyHeight = 3
	}

	m.viewport.Width = m.width
	m.viewport.Height = bodyHeight
	m.refreshCards()
}

func (m Model) viewHeader() string {
	lastSuccess := "never"
	if !m.lastSuccess.IsZero() {
		lastSuccess = m.lastSuccess.Local().Format("15:04:05")
	}

	nextPoll := "pending"
	if m.polling {
		nextPoll = "polling now"
	} else if !m.nextPollAt.IsZero() {
		remaining := m.nextPollAt.Sub(m.now)
		if remaining < 0 {
			remaining = 0
		}
		nextPoll = remaining.Round(time.Second).String()
	}

	twitchStatus := "shown"
	if m.hideTwitchPromos {
		twitchStatus = "hidden"
	}

	line := fmt.Sprintf("turnip-tui  |  min: %d bells  |  twitch promos: %s  |  last success: %s  |  next poll: %s", m.minPrice, twitchStatus, lastSuccess, nextPoll)
	return m.styles.Header.Width(m.width).Render(line)
}

func (m Model) viewBanner() string {
	if m.lastErr != "" {
		return m.styles.ErrorBanner.Width(m.width).Render("poll error: " + m.lastErr)
	}
	if m.audioWarning != "" {
		return m.styles.WarningBanner.Width(m.width).Render(m.audioWarning)
	}
	return ""
}

func (m Model) viewFooter() string {
	controls := "keys: +/- threshold  t toggle twitch promos  r refresh  q quit  arrows/pgup/pgdn scroll"
	return m.styles.Footer.Width(m.width).Render(controls)
}

func sortIslands(islands []turnipexchange.Island) {
	sort.SliceStable(islands, func(i, j int) bool {
		if islands[i].TurnipPrice != islands[j].TurnipPrice {
			return islands[i].TurnipPrice > islands[j].TurnipPrice
		}
		return islands[i].CreationTimestamp().After(islands[j].CreationTimestamp())
	})
}

func pollNowCmd() tea.Cmd {
	return func() tea.Msg {
		return pollTriggerMsg{}
	}
}

func pollAfterCmd(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg {
		return pollTriggerMsg{}
	})
}

func fetchIslandsCmd(client islandsClient) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		islands, err := client.FetchIslands(ctx)
		return pollResultMsg{
			islands:   islands,
			fetchedAt: time.Now(),
			err:       err,
		}
	}
}

func clockCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return clockMsg(t)
	})
}

func playAlertsCmd(player audioPlayer, count int) tea.Cmd {
	if count <= 0 {
		return nil
	}
	return func() tea.Msg {
		for i := 0; i < count; i++ {
			_ = player.Play()
		}
		return nil
	}
}

func coalescedAlertSounds(alertCount int) int {
	if alertCount > 0 {
		return 1
	}
	return 0
}
