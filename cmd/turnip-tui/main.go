package main

import (
	"fmt"
	"io"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/rico-vz/turnip-tui/internal/alerts"
	"github.com/rico-vz/turnip-tui/internal/audio"
	"github.com/rico-vz/turnip-tui/internal/config"
	"github.com/rico-vz/turnip-tui/internal/poller"
	"github.com/rico-vz/turnip-tui/internal/turnipexchange"
	"github.com/rico-vz/turnip-tui/internal/ui"
)

var runProgram = func(model tea.Model) error {
	program := tea.NewProgram(model, tea.WithAltScreen())
	_, err := program.Run()
	return err
}

var exitProcess = os.Exit

func main() {
	exitProcess(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	cfg, err := config.Parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "config error: %v\n", err)
		return 1
	}

	client := turnipexchange.NewClient(cfg.HTTPTimeout, turnipexchange.DefaultEndpoint)
	scheduler := poller.NewScheduler(cfg.PollBase, cfg.PollJitter, poller.DefaultMaxBackoff, poller.NewSeed())
	alertEngine := alerts.NewEngine()
	audioPlayer := audio.NewPlayer(cfg.SoundFile)

	model := ui.NewModel(cfg, client, scheduler, alertEngine, audioPlayer)

	if err := runProgram(model); err != nil {
		fmt.Fprintf(stderr, "runtime error: %v\n", err)
		return 1
	}
	return 0
}
