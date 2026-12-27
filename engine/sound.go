package engine

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	sampleRate = 48000
	// bytesPerSecond is for two channels of 16 bits.
	bytesPerSecond = sampleRate * 4

	// mostAlike is how many of the same sound can be heard at once, and mostSounds
	// how many sounds in all. More are a blast of noise.
	mostAlike  = 4
	mostSounds = 24
	// apart is how many seconds must be between two of the same sound. Closer
	// together, they only sound like a louder one.
	apart = 0.04
	// fadeSeconds is how long one music takes to make way for another.
	fadeSeconds = 1
)

// sounds plays the sounds and the music of a game.
type sounds struct {
	audible bool           // it uses the computer's sound; if not, it only keeps the books
	device  *audio.Context // nil until something is to be heard

	files  map[string]soundFile
	voices []*voice          // the sounds that can be heard now
	tracks map[string]*track // the music, by path; more than one while it changes
	paused bool

	soundVolume, musicVolume float64
}

// soundFile is a file that has been read.
type soundFile struct {
	data []byte // as in the file
	pcm  []byte // ready to play; nil until it is played as a sound
}

// voice is one sound that plays.
type voice struct {
	path      string
	at, until float64 // seconds
	player    *audio.Player
}

// track is one music.
type track struct {
	volume float64 // from its component
	level  float64 // how far it has faded in
	player *audio.Player
}

func newSounds() *sounds {
	return &sounds{files: map[string]soundFile{}, tracks: map[string]*track{}, soundVolume: 1, musicVolume: 1}
}

// load makes sure that a file is there and is a sound. An empty path has not
// been chosen yet.
func (s *sounds) load(path string) error {
	if _, ok := s.files[path]; ok || path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("load sound: %w", err)
	}
	if _, err := decode(path, data); err != nil {
		return err
	}
	s.files[path] = soundFile{data: data}
	return nil
}

// stream is a sound that is being decoded.
type stream interface {
	io.ReadSeeker
	Length() int64
}

func decode(path string, data []byte) (stream, error) {
	var s stream
	var err error
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		s, err = wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	case ".ogg":
		s, err = vorbis.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	default:
		return nil, fmt.Errorf("load sound %s: only WAV and OGG files work", path)
	}
	if err != nil {
		return nil, fmt.Errorf("load sound %s: %w", path, err)
	}
	return s, nil
}

// play plays a sound once, unless too much can be heard already.
func (s *sounds) play(path string) error {
	if err := s.load(path); err != nil || path == "" || s.paused {
		return err
	}
	alike := 0
	for _, v := range s.voices {
		if v.path == path {
			alike++
			if v.at < apart {
				return nil
			}
		}
	}
	if alike >= mostAlike || len(s.voices) >= mostSounds {
		return nil
	}
	file := s.files[path]
	if file.pcm == nil {
		decoded, err := decode(path, file.data)
		if err != nil {
			return err
		}
		if file.pcm, err = io.ReadAll(decoded); err != nil {
			return fmt.Errorf("load sound %s: %w", path, err)
		}
		s.files[path] = file
	}
	v := &voice{path: path, until: float64(len(file.pcm)) / bytesPerSecond}
	if s.open() {
		v.player = s.device.NewPlayerFromBytes(file.pcm)
		v.player.SetVolume(s.soundVolume)
		v.player.Play()
	}
	s.voices = append(s.voices, v)
	return nil
}

// open makes sure that there is a device, and says if there is. Only a game
// that has sounds needs one.
func (s *sounds) open() bool {
	if s.audible && s.device == nil {
		s.device = audio.NewContext(sampleRate)
	}
	return s.audible
}

// update moves on by dt seconds and makes wanted the music, if it is not nil.
func (s *sounds) update(dt float64, wanted *scene.Music) error {
	var heard []*voice
	for _, v := range s.voices {
		if v.at += dt; v.at < v.until {
			heard = append(heard, v)
		} else {
			v.close()
		}
	}
	s.voices = heard

	if wanted != nil && wanted.File != "" {
		if err := s.load(wanted.File); err != nil {
			return err
		}
		t := s.tracks[wanted.File]
		if t == nil {
			var err error
			if t, err = s.newTrack(wanted.File); err != nil {
				return err
			}
			if len(s.tracks) == 0 {
				t.level = 1 // there is nothing to make way
			}
			s.tracks[wanted.File] = t
		}
		t.volume = wanted.Volume
	}
	for path, t := range s.tracks {
		if wanted != nil && path == wanted.File {
			t.level = min(t.level+dt/fadeSeconds, 1)
		} else if t.level -= dt / fadeSeconds; t.level <= 0 {
			t.close()
			delete(s.tracks, path)
			continue
		}
		if t.player != nil {
			t.player.SetVolume(t.level * t.volume * s.musicVolume)
		}
	}
	return nil
}

func (s *sounds) newTrack(path string) (*track, error) {
	t := &track{}
	if !s.open() {
		return t, nil
	}
	decoded, err := decode(path, s.files[path].data)
	if err != nil {
		return nil, err
	}
	if t.player, err = s.device.NewPlayer(audio.NewInfiniteLoop(decoded, decoded.Length())); err != nil {
		return nil, fmt.Errorf("play %s: %w", path, err)
	}
	t.player.SetVolume(0)
	t.player.Play()
	return t, nil
}

// setVolume changes how loud everything is, from 0 to 1.
func (s *sounds) setVolume(sounds, music float64) {
	s.soundVolume, s.musicVolume = min(max(sounds, 0), 1), min(max(music, 0), 1)
	for _, v := range s.voices {
		if v.player != nil {
			v.player.SetVolume(s.soundVolume)
		}
	}
}

// pause silences everything, or lets it go on.
func (s *sounds) pause(paused bool) {
	if paused == s.paused {
		return
	}
	s.paused = paused
	turn := func(p *audio.Player) {
		switch {
		case p == nil:
		case paused:
			p.Pause()
		default:
			p.Play()
		}
	}
	for _, v := range s.voices {
		turn(v.player)
	}
	for _, t := range s.tracks {
		turn(t.player)
	}
}

// stop ends everything.
func (s *sounds) stop() {
	for _, v := range s.voices {
		v.close()
	}
	for _, t := range s.tracks {
		t.close()
	}
	s.voices = nil
	clear(s.tracks)
}

func (v *voice) close() {
	if v.player != nil {
		v.player.Close()
	}
}

func (t *track) close() {
	if t.player != nil {
		t.player.Close()
	}
}
