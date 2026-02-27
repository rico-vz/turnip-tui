package audio

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
)

type mp3Decoder interface {
	io.Reader
	SampleRate() int
	Length() int64
}

type playback interface {
	Play()
	IsPlaying() bool
	Close() error
}

type otoPlayback struct {
	player *oto.Player
}

func (p otoPlayback) Play() {
	p.player.Play()
}

func (p otoPlayback) IsPlaying() bool {
	return p.player.IsPlaying()
}

func (p otoPlayback) Close() error {
	return p.player.Close()
}

var (
	readFile      = os.ReadFile
	newDecoder    = func(r io.Reader) (mp3Decoder, error) { return mp3.NewDecoder(r) }
	newContext    = oto.NewContext
	newPlayback   = func(ctx *oto.Context, r io.Reader) playback { return otoPlayback{player: ctx.NewPlayer(r)} }
	sleepDuration = time.Sleep
)

type Player struct {
	mu      sync.Mutex
	ctx     *oto.Context
	ready   chan struct{}
	data    []byte
	warning string
}

func NewPlayer(path string) *Player {
	raw, err := readFile(path)
	if err != nil {
		return &Player{warning: fmt.Sprintf("audio disabled: %v", err)}
	}

	decoder, err := newDecoder(bytes.NewReader(raw))
	if err != nil {
		return &Player{warning: fmt.Sprintf("audio disabled: decode failed: %v", err)}
	}

	ctx, ready, err := newContext(&oto.NewContextOptions{
		SampleRate:   decoder.SampleRate(),
		ChannelCount: 2,
		Format:       oto.FormatSignedInt16LE,
	})
	if err != nil {
		return &Player{warning: fmt.Sprintf("audio disabled: %v", err)}
	}

	return &Player{
		ctx:   ctx,
		ready: ready,
		data:  raw,
	}
}

func (p *Player) Warning() string {
	return p.warning
}

func (p *Player) Play() error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.ctx == nil {
		return nil
	}

	go func(raw []byte, ready chan struct{}, ctx *oto.Context) {
		<-ready
		decoder, err := newDecoder(bytes.NewReader(raw))
		if err != nil {
			return
		}
		player := newPlayback(ctx, decoder)
		defer player.Close()

		length := decoder.Length()
		playDuration := time.Duration(0)
		if length > 0 {
			// go-mp3 outputs 16-bit stereo PCM.
			bytesPerSecond := int64(decoder.SampleRate() * 2 * 2)
			playDuration = time.Duration(length*int64(time.Second)) / time.Duration(bytesPerSecond)
		}

		player.Play()
		if playDuration > 0 {
			sleepDuration(playDuration + 150*time.Millisecond)
			return
		}
		for player.IsPlaying() {
			sleepDuration(20 * time.Millisecond)
		}
	}(append([]byte(nil), p.data...), p.ready, p.ctx)
	return nil
}
