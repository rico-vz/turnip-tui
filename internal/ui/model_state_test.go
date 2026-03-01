package ui

import (
	"errors"
	"reflect"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rico-vz/turnip-tui/internal/config"
	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

type stateClient struct{}

func (stateClient) FetchIslands(_ interface{ Done() <-chan struct{} }) ([]turnipexchange.Island, error) {
	return nil, nil
}

type stateScheduler struct {
	lastFailures int
	next         time.Duration
}

func (s *stateScheduler) NextInterval(failures int) time.Duration {
	s.lastFailures = failures
	return s.next
}

type stateAlerts struct {
	seenMin     int
	seenIslands []turnipexchange.Island
	next        []turnipexchange.Island
}

func (a *stateAlerts) Evaluate(islands []turnipexchange.Island, minPrice int) []turnipexchange.Island {
	a.seenMin = minPrice
	a.seenIslands = append([]turnipexchange.Island(nil), islands...)
	return a.next
}

type statePlayer struct{}

func (statePlayer) Play() error     { return nil }
func (statePlayer) Warning() string { return "" }

func testConfig() config.Config {
	return config.Config{
		MinPrice:         500,
		PollBase:         45 * time.Second,
		PollJitter:       15 * time.Second,
		HTTPTimeout:      10 * time.Second,
		HideTwitchPromos: true,
		SoundFile:        "ding.mp3",
	}
}

func TestUpdatePollResultSuccessUpdatesStateAndSorts(t *testing.T) {
	sched := &stateScheduler{next: 45 * time.Second}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})

	now := time.Date(2026, 2, 27, 11, 30, 0, 0, time.UTC)
	input := []turnipexchange.Island{
		{Name: "Low", TurnipPrice: 300, CreationTime: "2026-02-27 10:00:00"},
		{Name: "HighOld", TurnipPrice: 600, CreationTime: "2026-02-27 09:00:00"},
		{Name: "HighNew", TurnipPrice: 600, CreationTime: "2026-02-27 10:30:00"},
	}

	updatedModel, _ := m.Update(pollResultMsg{
		islands:   input,
		fetchedAt: now,
		err:       nil,
	})
	got := updatedModel.(Model)

	if got.lastErr != "" {
		t.Fatalf("expected empty lastErr, got %q", got.lastErr)
	}
	if got.consecutiveFailures != 0 {
		t.Fatalf("expected failure streak reset, got %d", got.consecutiveFailures)
	}
	if !got.lastSuccess.Equal(now) {
		t.Fatalf("expected lastSuccess %v, got %v", now, got.lastSuccess)
	}
	if !got.nextPollAt.Equal(now.Add(45 * time.Second)) {
		t.Fatalf("expected nextPollAt %v, got %v", now.Add(45*time.Second), got.nextPollAt)
	}
	if sched.lastFailures != 0 {
		t.Fatalf("expected scheduler to receive 0 failures, got %d", sched.lastFailures)
	}

	names := []string{got.islands[0].Name, got.islands[1].Name, got.islands[2].Name}
	want := []string{"HighNew", "HighOld", "Low"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("unexpected island sort order, got %v want %v", names, want)
	}
}

func TestUpdatePollResultFailurePreservesIslandsAndBacksOff(t *testing.T) {
	sched := &stateScheduler{next: 90 * time.Second}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})
	m.islands = []turnipexchange.Island{{Name: "KeepMe", TurnipPrice: 350, CreationTime: "2026-02-27 10:00:00"}}

	now := time.Date(2026, 2, 27, 11, 45, 0, 0, time.UTC)
	updatedModel, _ := m.Update(pollResultMsg{
		fetchedAt: now,
		err:       errors.New("timeout"),
	})
	got := updatedModel.(Model)

	if got.consecutiveFailures != 1 {
		t.Fatalf("expected one failure, got %d", got.consecutiveFailures)
	}
	if got.lastErr == "" {
		t.Fatalf("expected lastErr to be set")
	}
	if len(got.islands) != 1 || got.islands[0].Name != "KeepMe" {
		t.Fatalf("expected prior islands to be preserved, got %+v", got.islands)
	}
	if sched.lastFailures != 1 {
		t.Fatalf("expected scheduler to receive one failure, got %d", sched.lastFailures)
	}
	if !got.nextPollAt.Equal(now.Add(90 * time.Second)) {
		t.Fatalf("expected nextPollAt with backoff, got %v", got.nextPollAt)
	}
}

func TestThresholdFloorAtZero(t *testing.T) {
	sched := &stateScheduler{next: time.Minute}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})
	m.minPrice = 5

	updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'-'}})
	got := updatedModel.(Model)
	if got.minPrice != 0 {
		t.Fatalf("expected min price floor at 0, got %d", got.minPrice)
	}
}

func TestPollTriggerIgnoredWhenPolling(t *testing.T) {
	sched := &stateScheduler{next: time.Minute}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})
	m.polling = true

	updatedModel, cmd := m.Update(pollTriggerMsg{})
	got := updatedModel.(Model)

	if !got.polling {
		t.Fatalf("polling flag should remain true")
	}
	if cmd != nil {
		t.Fatalf("expected no command when poll trigger arrives during active poll")
	}
}

func TestUpdatePollResultAlertsIgnoreTwitchPromosWhenHidden(t *testing.T) {
	sched := &stateScheduler{next: time.Minute}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})

	updatedModel, _ := m.Update(pollResultMsg{
		islands: []turnipexchange.Island{
			{Name: "Visible", TurnipPrice: 600, Description: "regular island", CreationTime: "2026-02-27 10:00:00"},
			{Name: "Promo", TurnipPrice: 700, Description: "COME JOIN MY TWITCH STREAM!!", CreationTime: "2026-02-27 10:30:00"},
		},
		fetchedAt: time.Date(2026, 2, 27, 11, 30, 0, 0, time.UTC),
	})
	_ = updatedModel

	if len(alerts.seenIslands) != 1 || alerts.seenIslands[0].Name != "Visible" {
		t.Fatalf("expected alerts to ignore Twitch promos, got %+v", alerts.seenIslands)
	}
}

func TestThresholdAdjustAlertsIgnoreTwitchPromosWhenHidden(t *testing.T) {
	sched := &stateScheduler{next: time.Minute}
	alerts := &stateAlerts{}
	m := NewModel(testConfig(), fakeClient{}, sched, alerts, statePlayer{})
	m.islands = []turnipexchange.Island{
		{Name: "Visible", TurnipPrice: 600, Description: "regular island", CreationTime: "2026-02-27 10:00:00"},
		{Name: "Promo", TurnipPrice: 700, Description: "Twitch: hawaiiancharm808", CreationTime: "2026-02-27 10:30:00"},
	}

	updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'+'}})
	_ = updatedModel

	if len(alerts.seenIslands) != 1 || alerts.seenIslands[0].Name != "Visible" {
		t.Fatalf("expected threshold alerts to ignore Twitch promos, got %+v", alerts.seenIslands)
	}
}
