package config

import (
	"testing"
	"time"
)

func TestParseDefaults(t *testing.T) {
	t.Setenv("TURNIP_TUI_MIN_PRICE", "")
	t.Setenv("TURNIP_TUI_POLL_BASE", "")
	t.Setenv("TURNIP_TUI_POLL_JITTER", "")
	t.Setenv("TURNIP_TUI_HTTP_TIMEOUT", "")
	t.Setenv("TURNIP_TUI_HIDE_TWITCH_PROMOS", "")
	t.Setenv("TURNIP_TUI_SOUND_FILE", "")

	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.MinPrice != defaultMinPrice {
		t.Fatalf("expected default min price %d, got %d", defaultMinPrice, cfg.MinPrice)
	}
	if cfg.PollBase != defaultPollBase {
		t.Fatalf("expected default poll base %v, got %v", defaultPollBase, cfg.PollBase)
	}
	if cfg.PollJitter != defaultPollJitter {
		t.Fatalf("expected default jitter %v, got %v", defaultPollJitter, cfg.PollJitter)
	}
	if cfg.HTTPTimeout != defaultHTTPTimeout {
		t.Fatalf("expected default timeout %v, got %v", defaultHTTPTimeout, cfg.HTTPTimeout)
	}
	if !cfg.HideTwitchPromos {
		t.Fatalf("expected HideTwitchPromos to default to true")
	}
	if cfg.SoundFile != defaultSoundFile {
		t.Fatalf("expected default sound file %q, got %q", defaultSoundFile, cfg.SoundFile)
	}
}

func TestParseEnvOverridesDefaults(t *testing.T) {
	t.Setenv("TURNIP_TUI_MIN_PRICE", "444")
	t.Setenv("TURNIP_TUI_POLL_BASE", "30s")
	t.Setenv("TURNIP_TUI_POLL_JITTER", "5s")
	t.Setenv("TURNIP_TUI_HTTP_TIMEOUT", "8s")
	t.Setenv("TURNIP_TUI_HIDE_TWITCH_PROMOS", "false")
	t.Setenv("TURNIP_TUI_SOUND_FILE", "env.mp3")

	cfg, err := Parse(nil)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.MinPrice != 444 {
		t.Fatalf("expected env min price 444, got %d", cfg.MinPrice)
	}
	if cfg.PollBase != 30*time.Second {
		t.Fatalf("expected env poll base 30s, got %v", cfg.PollBase)
	}
	if cfg.PollJitter != 5*time.Second {
		t.Fatalf("expected env jitter 5s, got %v", cfg.PollJitter)
	}
	if cfg.HTTPTimeout != 8*time.Second {
		t.Fatalf("expected env timeout 8s, got %v", cfg.HTTPTimeout)
	}
	if cfg.HideTwitchPromos {
		t.Fatalf("expected env HideTwitchPromos false, got true")
	}
	if cfg.SoundFile != "env.mp3" {
		t.Fatalf("expected env sound file env.mp3, got %q", cfg.SoundFile)
	}
}

func TestParseFlagsOverrideEnv(t *testing.T) {
	t.Setenv("TURNIP_TUI_MIN_PRICE", "444")
	t.Setenv("TURNIP_TUI_POLL_BASE", "30s")
	t.Setenv("TURNIP_TUI_POLL_JITTER", "5s")
	t.Setenv("TURNIP_TUI_HTTP_TIMEOUT", "8s")
	t.Setenv("TURNIP_TUI_HIDE_TWITCH_PROMOS", "false")
	t.Setenv("TURNIP_TUI_SOUND_FILE", "env.mp3")

	args := []string{
		"--min-price=510",
		"--poll-base=45s",
		"--poll-jitter=12s",
		"--http-timeout=11s",
		"--hide-twitch-promos=true",
		"--sound-file=flag.mp3",
	}
	cfg, err := Parse(args)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if cfg.MinPrice != 510 {
		t.Fatalf("expected flag min price 510, got %d", cfg.MinPrice)
	}
	if cfg.PollBase != 45*time.Second {
		t.Fatalf("expected flag poll base 45s, got %v", cfg.PollBase)
	}
	if cfg.PollJitter != 12*time.Second {
		t.Fatalf("expected flag jitter 12s, got %v", cfg.PollJitter)
	}
	if cfg.HTTPTimeout != 11*time.Second {
		t.Fatalf("expected flag timeout 11s, got %v", cfg.HTTPTimeout)
	}
	if !cfg.HideTwitchPromos {
		t.Fatalf("expected flag HideTwitchPromos true, got false")
	}
	if cfg.SoundFile != "flag.mp3" {
		t.Fatalf("expected flag sound file flag.mp3, got %q", cfg.SoundFile)
	}
}

func TestParseRejectsInvalidValues(t *testing.T) {
	t.Setenv("TURNIP_TUI_MIN_PRICE", "")
	t.Setenv("TURNIP_TUI_POLL_BASE", "")
	t.Setenv("TURNIP_TUI_POLL_JITTER", "")
	t.Setenv("TURNIP_TUI_HTTP_TIMEOUT", "")
	t.Setenv("TURNIP_TUI_HIDE_TWITCH_PROMOS", "")
	t.Setenv("TURNIP_TUI_SOUND_FILE", "")

	if _, err := Parse([]string{"--min-price=-1"}); err == nil {
		t.Fatalf("expected error for negative min price")
	}
	if _, err := Parse([]string{"--poll-base=0s"}); err == nil {
		t.Fatalf("expected error for non-positive poll base")
	}
	if _, err := Parse([]string{"--poll-jitter=-1s"}); err == nil {
		t.Fatalf("expected error for negative jitter")
	}
	if _, err := Parse([]string{"--http-timeout=0s"}); err == nil {
		t.Fatalf("expected error for non-positive timeout")
	}
	if _, err := Parse([]string{"--sound-file=   "}); err == nil {
		t.Fatalf("expected error for blank sound file")
	}
}
