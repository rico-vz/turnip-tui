package audio

import (
	"bytes"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/ebitengine/oto/v3"
)

type fakeDecoder struct {
	sampleRate int
	length     int64
}

func (f fakeDecoder) Read(_ []byte) (int, error) {
	return 0, io.EOF
}

func (f fakeDecoder) SampleRate() int {
	return f.sampleRate
}

func (f fakeDecoder) Length() int64 {
	return f.length
}

type fakePlayback struct {
	playCalled int
	playing    []bool
	idx        int
}

func (f *fakePlayback) Play() {
	f.playCalled++
}

func (f *fakePlayback) IsPlaying() bool {
	if len(f.playing) == 0 {
		return false
	}
	if f.idx >= len(f.playing) {
		return f.playing[len(f.playing)-1]
	}
	v := f.playing[f.idx]
	f.idx++
	return v
}

func (f *fakePlayback) Close() error {
	return nil
}

func withAudioTestSeams(t *testing.T) {
	t.Helper()
	oldReadFile := readFile
	oldNewDecoder := newDecoder
	oldNewContext := newContext
	oldNewPlayback := newPlayback
	oldSleep := sleepDuration
	t.Cleanup(func() {
		readFile = oldReadFile
		newDecoder = oldNewDecoder
		newContext = oldNewContext
		newPlayback = oldNewPlayback
		sleepDuration = oldSleep
	})
}

func TestNewPlayerReadFileFailureIsNonFatal(t *testing.T) {
	withAudioTestSeams(t)
	readFile = func(string) ([]byte, error) { return nil, errors.New("missing file") }

	p := NewPlayer("missing.mp3")
	if p == nil {
		t.Fatalf("expected player instance")
	}
	if p.Warning() == "" || p.ctx != nil {
		t.Fatalf("expected warning and nil context for read failure")
	}
}

func TestNewPlayerDecodeFailureIsNonFatal(t *testing.T) {
	withAudioTestSeams(t)
	readFile = func(string) ([]byte, error) { return []byte("data"), nil }
	newDecoder = func(io.Reader) (mp3Decoder, error) { return nil, errors.New("bad mp3") }

	p := NewPlayer("invalid.mp3")
	if p.Warning() == "" || p.ctx != nil {
		t.Fatalf("expected warning and nil context for decode failure")
	}
}

func TestNewPlayerContextFailureIsNonFatal(t *testing.T) {
	withAudioTestSeams(t)
	readFile = func(string) ([]byte, error) { return []byte("data"), nil }
	newDecoder = func(io.Reader) (mp3Decoder, error) { return fakeDecoder{sampleRate: 44100}, nil }
	newContext = func(*oto.NewContextOptions) (*oto.Context, chan struct{}, error) {
		return nil, nil, errors.New("device unavailable")
	}

	p := NewPlayer("invalid.mp3")
	if p.Warning() == "" || p.ctx != nil {
		t.Fatalf("expected warning and nil context for context failure")
	}
}

func TestNewPlayerSuccess(t *testing.T) {
	withAudioTestSeams(t)
	readFile = func(string) ([]byte, error) { return []byte("mp3"), nil }
	newDecoder = func(io.Reader) (mp3Decoder, error) { return fakeDecoder{sampleRate: 32000}, nil }
	newContext = func(*oto.NewContextOptions) (*oto.Context, chan struct{}, error) {
		ch := make(chan struct{})
		close(ch)
		return &oto.Context{}, ch, nil
	}

	p := NewPlayer("ok.mp3")
	if p.Warning() != "" {
		t.Fatalf("expected no warning, got %q", p.Warning())
	}
	if p.ctx == nil || p.ready == nil || !bytes.Equal(p.data, []byte("mp3")) {
		t.Fatalf("expected populated player fields")
	}
}

func TestPlayWithNilContextIsNoop(t *testing.T) {
	p := &Player{}
	if err := p.Play(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
}

func TestPlayDecoderFailureInGoroutineIsNonFatal(t *testing.T) {
	withAudioTestSeams(t)
	done := make(chan struct{})
	newDecoder = func(io.Reader) (mp3Decoder, error) {
		close(done)
		return nil, errors.New("decode fail")
	}
	p := &Player{
		ctx:   &oto.Context{},
		ready: closedChan(),
		data:  []byte("mp3"),
	}
	if err := p.Play(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	<-done
}

func TestPlayLengthGreaterThanZeroBranch(t *testing.T) {
	withAudioTestSeams(t)
	done := make(chan struct{})
	sleepCalled := 0
	fp := &fakePlayback{}

	newDecoder = func(io.Reader) (mp3Decoder, error) {
		return fakeDecoder{sampleRate: 1000, length: 4000}, nil
	}
	newPlayback = func(*oto.Context, io.Reader) playback {
		return fp
	}
	sleepDuration = func(_ time.Duration) {
		sleepCalled++
		close(done)
	}

	p := &Player{
		ctx:   &oto.Context{},
		ready: closedChan(),
		data:  []byte("mp3"),
	}
	if err := p.Play(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	<-done
	if fp.playCalled != 1 {
		t.Fatalf("expected Play to be called once, got %d", fp.playCalled)
	}
	if sleepCalled == 0 {
		t.Fatalf("expected duration sleep branch to execute")
	}
}

func TestPlayLengthZeroLoopsUntilStopped(t *testing.T) {
	withAudioTestSeams(t)
	done := make(chan struct{})
	sleepCalled := 0
	fp := &fakePlayback{playing: []bool{true, false}}

	newDecoder = func(io.Reader) (mp3Decoder, error) {
		return fakeDecoder{sampleRate: 44100, length: 0}, nil
	}
	newPlayback = func(*oto.Context, io.Reader) playback {
		return fp
	}
	sleepDuration = func(_ time.Duration) {
		sleepCalled++
		if sleepCalled == 1 {
			close(done)
		}
	}

	p := &Player{
		ctx:   &oto.Context{},
		ready: closedChan(),
		data:  []byte("mp3"),
	}
	if err := p.Play(); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	<-done
	if fp.playCalled != 1 {
		t.Fatalf("expected Play to be called once, got %d", fp.playCalled)
	}
	if sleepCalled == 0 {
		t.Fatalf("expected loop sleep branch to execute")
	}
}

func closedChan() chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}
