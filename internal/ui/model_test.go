package ui

import (
	"context"
	"testing"
	"time"

	"github.com/rico-vz/turnip-tui/internal/config"
	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
)

type fakeClient struct{}

func (fakeClient) FetchIslands(context.Context) ([]turnipexchange.Island, error) {
	return nil, nil
}

type fakeScheduler struct{}

func (fakeScheduler) NextInterval(int) time.Duration { return time.Minute }

type fakeAlerts struct{}

func (fakeAlerts) Evaluate([]turnipexchange.Island, int) []turnipexchange.Island { return nil }

type fakePlayer struct{ warning string }

func (f fakePlayer) Play() error     { return nil }
func (f fakePlayer) Warning() string { return f.warning }

func TestViewBannerShowsPollingError(t *testing.T) {
	cfg := config.Config{
		MinPrice:         500,
		PollBase:         45 * time.Second,
		PollJitter:       15 * time.Second,
		HTTPTimeout:      10 * time.Second,
		HideTwitchPromos: true,
		SoundFile:        "ding.mp3",
	}
	m := NewModel(cfg, fakeClient{}, fakeScheduler{}, fakeAlerts{}, fakePlayer{})
	m.width = 100
	m.lastErr = "network timeout"

	banner := m.viewBanner()
	if banner == "" {
		t.Fatalf("expected banner to be rendered on error")
	}
}
