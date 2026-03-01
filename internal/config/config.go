package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultMinPrice    = 500
	defaultPollBase    = 45 * time.Second
	defaultPollJitter  = 15 * time.Second
	defaultHTTPTimeout = 10 * time.Second
	defaultSoundFile   = "./animalcrossing-amazed-sfx.mp3"
)

type Config struct {
	MinPrice         int
	PollBase         time.Duration
	PollJitter       time.Duration
	HTTPTimeout      time.Duration
	HideTwitchPromos bool
	SoundFile        string
}

func Parse(args []string) (Config, error) {
	cfg := Config{
		MinPrice:         defaultMinPrice,
		PollBase:         defaultPollBase,
		PollJitter:       defaultPollJitter,
		HTTPTimeout:      defaultHTTPTimeout,
		HideTwitchPromos: true,
		SoundFile:        defaultSoundFile,
	}

	applyEnv(&cfg)

	fs := flag.NewFlagSet("turnip-tui", flag.ContinueOnError)
	fs.IntVar(&cfg.MinPrice, "min-price", cfg.MinPrice, "minimum turnip price to alert on")
	fs.DurationVar(&cfg.PollBase, "poll-base", cfg.PollBase, "base polling interval")
	fs.DurationVar(&cfg.PollJitter, "poll-jitter", cfg.PollJitter, "uniform jitter range (+/-)")
	fs.DurationVar(&cfg.HTTPTimeout, "http-timeout", cfg.HTTPTimeout, "HTTP timeout")
	fs.BoolVar(&cfg.HideTwitchPromos, "hide-twitch-promos", cfg.HideTwitchPromos, "hide Twitch promo listings by default")
	fs.StringVar(&cfg.SoundFile, "sound-file", cfg.SoundFile, "path to MP3 ding sound")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.MinPrice < 0 {
		return fmt.Errorf("min-price must be >= 0")
	}
	if c.PollBase <= 0 {
		return fmt.Errorf("poll-base must be > 0")
	}
	if c.PollJitter < 0 {
		return fmt.Errorf("poll-jitter must be >= 0")
	}
	if c.HTTPTimeout <= 0 {
		return fmt.Errorf("http-timeout must be > 0")
	}
	if strings.TrimSpace(c.SoundFile) == "" {
		return fmt.Errorf("sound-file must not be empty")
	}
	return nil
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("TURNIP_TUI_MIN_PRICE"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.MinPrice = n
		}
	}
	if v := os.Getenv("TURNIP_TUI_POLL_BASE"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.PollBase = d
		}
	}
	if v := os.Getenv("TURNIP_TUI_POLL_JITTER"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.PollJitter = d
		}
	}
	if v := os.Getenv("TURNIP_TUI_HTTP_TIMEOUT"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.HTTPTimeout = d
		}
	}
	if v := os.Getenv("TURNIP_TUI_HIDE_TWITCH_PROMOS"); v != "" {
		if enabled, err := strconv.ParseBool(v); err == nil {
			cfg.HideTwitchPromos = enabled
		}
	}
	if v := os.Getenv("TURNIP_TUI_SOUND_FILE"); strings.TrimSpace(v) != "" {
		cfg.SoundFile = v
	}
}
