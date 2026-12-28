package engine

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/soundfile"
)

const (
	// frameBytes is what decoded files have for one moment: two channels of 16 bits.
	frameBytes = soundfile.FrameBytes
	// heardBytes is the same for what a mixer gives: two channels of 32 bits.
	heardBytes = 8
	// rampFrames is how long a sound takes to stop or go on. At once would click.
	rampFrames = sampleRate / 200
	// glide is how much closer volume and pitch get, in each frame, to what they
	// should be. Jumps would click, or be heard as steps.
	glide = 1. / (sampleRate / 50)
)

// control is how a tape should sound now.
type control struct {
	left, right float64 // volumes
	pitch       float64
	still       bool // it waits where it is
}

// tape is a file that is being played. After it is made, only the mixer that
// reads it touches it.
type tape struct {
	src      io.ReadSeeker // of frames as in frameBytes
	loop     bool
	loopFrom int64 // frame

	raw, unread []byte     // unread is the rest of raw
	now, next   [2]float64 // the frames before and after the place it is at
	between     float64    // how far it is from now to next
	begun       bool
	last        bool // there is nothing after now
	over        bool

	sounds control // as it is, while it glides to what it should be
	ramp   float64 // 0 is silent, and 1 is normal
}

// newTape returns a tape that begins at a frame.
func newTape(src io.ReadSeeker, at int64, loop bool, loopFrom int64) (*tape, error) {
	if _, err := src.Seek(at*frameBytes, io.SeekStart); err != nil {
		return nil, err
	}
	t := &tape{src: src, loop: loop, loopFrom: loopFrom, raw: make([]byte, 1024*frameBytes)}
	if at == 0 {
		t.ramp = 1 // so that a hit begins as hard as it should
	}
	return t, nil
}

// read returns the next frame of the file, or false at its end.
func (t *tape) read() (frame [2]float64, ok bool, err error) {
	for again := false; len(t.unread) < frameBytes; again = true {
		n, err := io.ReadFull(t.src, t.raw)
		if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
			return frame, false, err
		}
		if t.unread = t.raw[:n]; n >= frameBytes {
			break
		}
		if !t.loop || again {
			return frame, false, nil
		}
		if _, err := t.src.Seek(t.loopFrom*frameBytes, io.SeekStart); err != nil {
			return frame, false, err
		}
	}
	for i := range frame {
		frame[i] = float64(int16(binary.LittleEndian.Uint16(t.unread[2*i:]))) / (1 << 15)
	}
	t.unread = t.unread[frameBytes:]
	return frame, true, nil
}

// advance goes to the next frame of the file.
func (t *tape) advance() error {
	if t.last {
		t.over = true
		return nil
	}
	next, ok, err := t.read()
	t.now, t.next, t.last = t.next, next, !ok
	return err
}

// addTo plays the tape on top of what is in sum, two values for each frame.
func (t *tape) addTo(sum []float64, want control) error {
	if !t.begun {
		t.begun, t.sounds = true, want
		for range 2 {
			if err := t.advance(); err != nil {
				return err
			}
		}
	}
	for i := 0; i < len(sum) && !t.over; i += 2 {
		if !want.still {
			t.ramp = min(t.ramp+1./rampFrames, 1)
		} else if t.ramp = max(t.ramp-1./rampFrames, 0); t.ramp == 0 {
			return nil
		}
		s := &t.sounds
		s.left += (want.left - s.left) * glide
		s.right += (want.right - s.right) * glide
		s.pitch += (want.pitch - s.pitch) * glide
		sum[i] += (t.now[0] + (t.next[0]-t.now[0])*t.between) * s.left * t.ramp
		sum[i+1] += (t.now[1] + (t.next[1]-t.now[1])*t.between) * s.right * t.ramp
		for t.between += s.pitch; t.between >= 1 && !t.over; t.between-- {
			if err := t.advance(); err != nil {
				return err
			}
		}
	}
	return nil
}

// track is a tape and how it should sound.
type track struct {
	tape *tape
	control
}

// mixer plays tapes together. The computer's sound reads it from a goroutine of
// its own. Everything that set changes is heard from the same frame on, so tapes
// that start together stay together.
type mixer struct {
	ends bool // it is over when its tapes are; if not, it goes on in silence

	mu     sync.Mutex
	wanted []track
	err    error

	// Only Read uses these.
	playing []track
	sum     []float64
}

// set replaces what plays. Do not change tracks afterwards.
func (m *mixer) set(tracks []track) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.wanted = tracks
}

// problem returns what has gone wrong since the last time, or nil.
func (m *mixer) problem() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	err := m.err
	m.err = nil
	return err
}

// follow makes playing what is wanted, and what is stopping.
func (m *mixer) follow() {
	m.mu.Lock()
	defer m.mu.Unlock()
	playing := slices.Clone(m.wanted)
	for _, p := range m.playing {
		if !slices.ContainsFunc(m.wanted, func(w track) bool { return w.tape == p.tape }) && p.tape.ramp > 0 {
			p.still = true
			playing = append(playing, p)
		}
	}
	m.playing = slices.DeleteFunc(playing, func(p track) bool { return p.tape.over })
}

func (m *mixer) Read(b []byte) (int, error) {
	if m.follow(); m.ends && len(m.playing) == 0 {
		return 0, io.EOF
	}
	frames := len(b) / heardBytes
	m.sum = slices.Grow(m.sum[:0], frames*2)[:frames*2]
	clear(m.sum)
	for _, p := range m.playing {
		if err := p.tape.addTo(m.sum, p.control); err != nil {
			p.tape.over = true
			m.mu.Lock()
			m.err = errors.Join(m.err, fmt.Errorf("read sound: %w", err))
			m.mu.Unlock()
		}
	}
	for i, v := range m.sum {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(float32(v)))
	}
	return frames * heardBytes, nil
}
