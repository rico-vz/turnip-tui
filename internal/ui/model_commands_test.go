package ui

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rico-vz/turnip-tui/internal/config"
	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

type cmdClient struct {
	islands []turnipexchange.Island
	err     error
}

func (c cmdClient) FetchIslands(context.Context) ([]turnipexchange.Island, error) {
	return c.islands, c.err
}

type counterPlayer struct {
	count int
}

func (p *counterPlayer) Play() error {
	p.count++
	return nil
}

func (p *counterPlayer) Warning() string {
	return ""
}

func newTestModelForCommands() Model {
	cfg := config.Config{
		MinPrice:         500,
		PollBase:         45 * time.Second,
		PollJitter:       15 * time.Second,
		HTTPTimeout:      10 * time.Second,
		HideTwitchPromos: true,
		SoundFile:        "ding.mp3",
	}
	return NewModel(cfg, fakeClient{}, fakeScheduler{}, fakeAlerts{}, fakePlayer{})
}

func TestInitReturnsCommand(t *testing.T) {
	m := newTestModelForCommands()
	if cmd := m.Init(); cmd == nil {
		t.Fatalf("expected non-nil init command")
	}
}

func TestViewLoadingWhenWindowNotSet(t *testing.T) {
	m := newTestModelForCommands()
	if got := m.View(); got != "Loading..." {
		t.Fatalf("expected loading view, got %q", got)
	}
}

func TestViewRendersHeaderFooterBody(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 80
	m.height = 20
	m.refreshCards()
	view := m.View()
	if !strings.Contains(view, "turnip-tui") {
		t.Fatalf("expected header content in view")
	}
	if !strings.Contains(view, "twitch promos: hidden") {
		t.Fatalf("expected Twitch promo status in header")
	}
	if !strings.Contains(view, "keys: +/- threshold") {
		t.Fatalf("expected footer content in view")
	}
}

func TestViewHeaderBranches(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 100
	m.now = time.Date(2026, 2, 27, 12, 0, 0, 0, time.UTC)
	m.nextPollAt = m.now.Add(-2 * time.Second)
	header := m.viewHeader()
	if !strings.Contains(header, "last success: never") || !strings.Contains(header, "next poll: 0s") {
		t.Fatalf("expected never/0s header branch, got %q", header)
	}
	if !strings.Contains(header, "twitch promos: hidden") {
		t.Fatalf("expected hidden Twitch promo state in header, got %q", header)
	}

	m.polling = true
	header = m.viewHeader()
	if !strings.Contains(header, "polling now") {
		t.Fatalf("expected polling-now branch, got %q", header)
	}

	m.polling = false
	m.hideTwitchPromos = false
	header = m.viewHeader()
	if !strings.Contains(header, "twitch promos: shown") {
		t.Fatalf("expected shown Twitch promo state in header, got %q", header)
	}
}

func TestViewBannerPriorityAndEmpty(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 80
	m.audioWarning = "warn"
	m.lastErr = "error wins"
	banner := m.viewBanner()
	if !strings.Contains(banner, "poll error: error wins") {
		t.Fatalf("expected error banner priority")
	}

	m.lastErr = ""
	banner = m.viewBanner()
	if !strings.Contains(banner, "warn") {
		t.Fatalf("expected warning banner")
	}

	m.audioWarning = ""
	banner = m.viewBanner()
	if banner != "" {
		t.Fatalf("expected empty banner")
	}
}

func TestViewFooterContainsControls(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 80
	footer := m.viewFooter()
	if !strings.Contains(footer, "r refresh") {
		t.Fatalf("expected refresh control in footer")
	}
	if !strings.Contains(footer, "t toggle twitch promos") {
		t.Fatalf("expected Twitch promo toggle in footer")
	}
}

func TestResizeViewportEarlyReturnAndClamp(t *testing.T) {
	m := newTestModelForCommands()
	m.resizeViewport()
	if m.viewport.Width != 0 || m.viewport.Height != 0 {
		t.Fatalf("expected no resize when dimensions are zero")
	}

	m.width = 80
	m.height = 2
	m.audioWarning = "warn"
	m.resizeViewport()
	if m.viewport.Height < 3 {
		t.Fatalf("expected body height to clamp to 3, got %d", m.viewport.Height)
	}
}

func TestPollNowCmdEmitsTrigger(t *testing.T) {
	cmd := pollNowCmd()
	if cmd == nil {
		t.Fatalf("expected non-nil command")
	}
	if _, ok := cmd().(pollTriggerMsg); !ok {
		t.Fatalf("expected pollTriggerMsg")
	}
}

func TestPollAfterCmdEmitsTrigger(t *testing.T) {
	cmd := pollAfterCmd(time.Millisecond)
	msg := cmd()
	if _, ok := msg.(pollTriggerMsg); !ok {
		t.Fatalf("expected pollTriggerMsg, got %T", msg)
	}
}

func TestFetchIslandsCmdSuccessAndError(t *testing.T) {
	successCmd := fetchIslandsCmd(cmdClient{islands: []turnipexchange.Island{{Name: "A"}}})
	successMsg := successCmd().(pollResultMsg)
	if successMsg.err != nil || len(successMsg.islands) != 1 {
		t.Fatalf("expected successful fetch message, got %+v", successMsg)
	}

	failCmd := fetchIslandsCmd(cmdClient{err: errors.New("boom")})
	failMsg := failCmd().(pollResultMsg)
	if failMsg.err == nil {
		t.Fatalf("expected error fetch message")
	}
}

func TestClockCmdEmitsClockMsg(t *testing.T) {
	cmd := clockCmd()
	if cmd == nil {
		t.Fatalf("expected non-nil command")
	}
	if _, ok := cmd().(clockMsg); !ok {
		t.Fatalf("expected clockMsg")
	}
}

func TestPlayAlertsCmdBehavior(t *testing.T) {
	if cmd := playAlertsCmd(fakePlayer{}, 0); cmd != nil {
		t.Fatalf("expected nil command when count <= 0")
	}

	player := &counterPlayer{}
	cmd := playAlertsCmd(player, 3)
	if cmd == nil {
		t.Fatalf("expected non-nil command for positive count")
	}
	_ = cmd()
	if player.count != 3 {
		t.Fatalf("expected 3 play calls, got %d", player.count)
	}
}

func TestUpdateQuitAndRefreshBranches(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 80
	m.height = 20

	updated, quitCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	_ = updated
	if quitCmd == nil {
		t.Fatalf("expected quit command for q")
	}

	m = newTestModelForCommands()
	m.width = 80
	m.height = 20
	updated, refreshCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	_ = updated
	if refreshCmd == nil {
		t.Fatalf("expected refresh command for r when not polling")
	}

	m = newTestModelForCommands()
	m.width = 80
	m.height = 20
	m.polling = true
	updated, stillCmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'r'}})
	_ = updated
	if stillCmd != nil {
		t.Fatalf("expected no new command when already polling")
	}
}

func TestUpdatePollTriggerSetsPolling(t *testing.T) {
	m := newTestModelForCommands()
	updated, cmd := m.Update(pollTriggerMsg{})
	got := updated.(Model)
	if !got.polling {
		t.Fatalf("expected polling=true after poll trigger")
	}
	if cmd == nil {
		t.Fatalf("expected fetch command to be scheduled")
	}
}

type multiAlertStub struct {
	next []turnipexchange.Island
}

func (a multiAlertStub) Evaluate([]turnipexchange.Island, int) []turnipexchange.Island {
	return a.next
}

type fixedScheduler struct {
	next time.Duration
}

func (s fixedScheduler) NextInterval(int) time.Duration {
	return s.next
}

func runBatchCmd(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		return
	}
	for _, child := range batch {
		if child == nil {
			continue
		}
		_ = child()
	}
}

func TestUpdatePollResultMultipleNewAlertsPlaysOneSound(t *testing.T) {
	player := &counterPlayer{}
	alerts := multiAlertStub{
		next: []turnipexchange.Island{
			{Name: "A"},
			{Name: "B"},
			{Name: "C"},
		},
	}
	cfg := config.Config{
		MinPrice:         500,
		PollBase:         45 * time.Second,
		PollJitter:       15 * time.Second,
		HTTPTimeout:      10 * time.Second,
		HideTwitchPromos: true,
		SoundFile:        "ding.mp3",
	}
	m := NewModel(cfg, fakeClient{}, fixedScheduler{next: 0}, alerts, player)
	msg := pollResultMsg{
		islands: []turnipexchange.Island{
			{Name: "A", TurnipPrice: 600},
		},
		fetchedAt: time.Date(2026, 2, 27, 12, 0, 0, 0, time.UTC),
	}

	updated, cmd := m.Update(msg)
	_ = updated
	runBatchCmd(cmd)

	if player.count != 1 {
		t.Fatalf("expected one coalesced sound, got %d", player.count)
	}
}

func TestThresholdAdjustWithMultipleEligiblePlaysOneSound(t *testing.T) {
	player := &counterPlayer{}
	alerts := multiAlertStub{
		next: []turnipexchange.Island{
			{Name: "A"},
			{Name: "B"},
		},
	}
	cfg := config.Config{
		MinPrice:         500,
		PollBase:         45 * time.Second,
		PollJitter:       15 * time.Second,
		HTTPTimeout:      10 * time.Second,
		HideTwitchPromos: true,
		SoundFile:        "ding.mp3",
	}
	m := NewModel(cfg, fakeClient{}, fixedScheduler{next: 0}, alerts, player)
	m.width = 80
	m.height = 20
	m.islands = []turnipexchange.Island{{Name: "A", TurnipPrice: 600}}
	m.refreshCards()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	_ = updated
	runBatchCmd(cmd)

	if player.count != 1 {
		t.Fatalf("expected one coalesced sound for threshold adjustment, got %d", player.count)
	}
}

func TestCoalescedAlertSounds(t *testing.T) {
	if got := coalescedAlertSounds(0); got != 0 {
		t.Fatalf("expected zero sounds for zero alerts, got %d", got)
	}
	if got := coalescedAlertSounds(3); got != 1 {
		t.Fatalf("expected one sound for positive alert count, got %d", got)
	}
}

func TestUpdateToggleTwitchPromos(t *testing.T) {
	m := newTestModelForCommands()
	m.width = 80
	m.height = 20
	m.islands = []turnipexchange.Island{
		{Name: "Visible", Description: "regular island", CreationTime: "2026-02-27 01:00:00"},
		{Name: "Promo", Description: "Twitch: hawaiiancharm808", CreationTime: "2026-02-27 01:00:00"},
	}
	m.resizeViewport()

	if strings.Contains(m.viewport.View(), "Promo") {
		t.Fatalf("did not expect promo island in initial hidden view")
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	got := updated.(Model)
	if got.hideTwitchPromos {
		t.Fatalf("expected toggle to show Twitch promos")
	}
	if !strings.Contains(got.viewport.View(), "Promo") {
		t.Fatalf("expected promo island to appear after toggle")
	}
}
