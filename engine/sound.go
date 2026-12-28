package engine

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/ebiten/v2/audio/vorbis"
	"github.com/hajimehoshi/ebiten/v2/audio/wav"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	sampleRate = 48000
	// buffered is how much is ready to be heard. With less there are gaps when the
	// computer is busy, and with more it takes longer before a change is heard.
	buffered = 100 * time.Millisecond

	// mostAlike is how many of the same sound can be heard at once, and mostSounds
	// how many sounds in all. More are a blast of noise. Loops do not count.
	mostAlike  = 4
	mostSounds = 24
	mostLoops  = 24
	// apart is how many seconds must be between two of the same sound. Closer
	// together, they only sound like a louder one.
	apart = 0.04
	// longFile is how many seconds a file must have to be decoded while it plays.
	longFile = 5

	leastPitch, mostPitch = 0.25, 4

	// musicGroup is the group that the player's volume for music counts for.
	musicGroup = "music"
	// musicFade is how many seconds one Music takes to make way for another.
	musicFade = 1
)

// sounds plays the sounds and the music of a game. It keeps the books: what
// plays, where in its file it is, and how loud. The mixers follow them.
type sounds struct {
	audible bool // it uses the computer's sound; if not, it only keeps the books
	// device is that of oto, which Ebitengine uses too. Ebitengine would end the game if
	// the computer has no sound. It is nil until something is to be heard.
	device *oto.Context

	source fs.FS // the files of the game
	files  map[string]soundFile
	voices []*voice  // in the order they began
	loops  *output   // all that loop, so that they stay in time; nil until there is one
	last   []*output // of voices that are over, but the end of them is still to be heard
	paused bool      // by the editor

	soundVolume, musicVolume float64 // the player's setting
}

// soundFile is a file that has been read.
type soundFile struct {
	data    []byte  // as in the file
	decoded []byte  // nil if it is long, or has not been played yet
	seconds float64 // how long it is
}

// voice is one sound that plays: one from a script, or the Music of a scene.
type voice struct {
	id     string
	sound  api.Sound
	world  *world // where it was started; nil for a Music, which goes from scene to scene
	entity string // the ID of the one it belongs to

	age     float64 // seconds
	at      float64 // seconds into the file
	until   float64 // how long the file is
	level   float64 // how far it has faded in
	group   float64 // the volume of its group, as it was while its scene ran
	leaving bool    // it is fading out
	still   bool    // it waits for the end of a pause

	tape *tape   // nil if nothing is audible
	own  *output // nil for a loop
}

// output is a mixer that is heard.
type output struct {
	*mixer
	player *oto.Player // it ends when nothing has it any more
}

func newSounds(source fs.FS) *sounds {
	return &sounds{source: source, files: map[string]soundFile{}, soundVolume: 1, musicVolume: 1}
}

// load makes sure that a file is there and is a sound. An empty path has not
// been chosen yet.
func (s *sounds) load(path string) error {
	if _, ok := s.files[path]; ok || path == "" {
		return nil
	}
	data, err := fs.ReadFile(s.source, path)
	if err != nil {
		return fmt.Errorf("load sound: %w", err)
	}
	decoded, err := decode(path, data)
	if err != nil {
		return err
	}
	if decoded.Length() < frameBytes {
		return fmt.Errorf("load sound %s: there is nothing in it", path)
	}
	s.files[path] = soundFile{data: data, seconds: float64(decoded.Length()/frameBytes) / sampleRate}
	return nil
}

// stream is a sound that is being decoded.
type stream interface {
	io.ReadSeeker
	Length() int64
}

func decode(file string, data []byte) (stream, error) {
	var s stream
	var err error
	switch strings.ToLower(path.Ext(file)) {
	case ".wav":
		s, err = wav.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	case ".ogg":
		s, err = vorbis.DecodeWithSampleRate(sampleRate, bytes.NewReader(data))
	default:
		return nil, fmt.Errorf("load sound %s: only WAV and OGG files work", file)
	}
	if err != nil {
		return nil, fmt.Errorf("load sound %s: %w", file, err)
	}
	return s, nil
}

// check returns the sound with what was left out filled in, or what is wrong
// with it.
func (s *sounds) check(sound api.Sound) (api.Sound, error) {
	if sound.Pitch == 0 {
		sound.Pitch = 1
	}
	if err := s.load(sound.File); err != nil {
		return sound, err
	}
	seconds := s.files[sound.File].seconds
	for _, field := range []struct {
		name               string
		value, least, most float64
	}{
		{"Volume", sound.Volume, 0, 1},
		{"Pitch", sound.Pitch, leastPitch, mostPitch},
		{"Pan", sound.Pan, -1, 1},
		{"Fade", sound.Fade, 0, math.MaxFloat64},
		{"From", sound.From, 0, seconds},
		{"LoopFrom", sound.LoopFrom, 0, seconds},
	} {
		if !(field.value >= field.least && field.value <= field.most) { // also if it is not a number
			return sound, fmt.Errorf("%s: %s must be from %v to %v, but is %v", sound.File, field.name, field.least, field.most, field.value)
		}
	}
	if sound.Loop && frameAt(sound.LoopFrom) >= frameAt(seconds) {
		return sound, fmt.Errorf("%s: LoopFrom is the end of the file", sound.File)
	}
	return sound, nil
}

func frameAt(seconds float64) int64 { return int64(math.Round(seconds * sampleRate)) }

// play begins a sound and returns its ID, which is empty if too much can be
// heard already. The group is the volume of its group.
func (s *sounds) play(sound api.Sound, w *world, entity string, group float64) (id string, err error) {
	if sound.File == "" {
		return "", nil
	}
	if sound, err = s.check(sound); err != nil {
		return "", err
	}
	if sound.Loop {
		if s.count(func(v *voice) bool { return v.sound.Loop && v.world != nil }) >= mostLoops {
			return "", fmt.Errorf("%s: there are %d loops already", sound.File, mostLoops)
		}
	} else if s.paused || s.crowded(sound.File) {
		return "", nil
	}
	v := &voice{id: scene.NewID(), sound: sound, world: w, entity: entity, at: sound.From, group: group}
	if sound.Fade == 0 {
		v.level = 1
	}
	if err := s.begin(v); err != nil {
		return "", err
	}
	return v.id, nil
}

func (s *sounds) count(which func(*voice) bool) (n int) {
	for _, v := range s.voices {
		if which(v) {
			n++
		}
	}
	return n
}

// crowded says if one more sound from a file would be too much.
func (s *sounds) crowded(file string) bool {
	once := func(v *voice) bool { return !v.sound.Loop }
	alike := func(v *voice) bool { return once(v) && v.sound.File == file }
	return s.count(once) >= mostSounds || s.count(alike) >= mostAlike ||
		s.count(func(v *voice) bool { return alike(v) && v.age < apart }) > 0
}

// begin adds a voice, from the place it is at. A loop is heard from the next
// update on, together with all others that began in this one.
func (s *sounds) begin(v *voice) error {
	v.until = s.files[v.sound.File].seconds
	if s.audible {
		src, err := s.decoded(v.sound.File)
		if err != nil {
			return err
		}
		if v.tape, err = newTape(src, frameAt(v.at), v.sound.Loop, frameAt(v.sound.LoopFrom)); err != nil {
			return fmt.Errorf("play %s: %w", v.sound.File, err)
		}
		if !v.sound.Loop {
			if v.own, err = s.open(&mixer{ends: true, wanted: []track{s.track(v)}}); err != nil {
				return err
			}
		}
	}
	s.voices = append(s.voices, v)
	return nil
}

// decoded returns the decoded file, for one voice.
func (s *sounds) decoded(path string) (io.ReadSeeker, error) {
	file := s.files[path]
	if file.decoded == nil {
		decoded, err := decode(path, file.data)
		if err != nil || file.seconds >= longFile {
			return decoded, err
		}
		if file.decoded, err = io.ReadAll(decoded); err != nil {
			return nil, fmt.Errorf("load sound %s: %w", path, err)
		}
		s.files[path] = file
	}
	return bytes.NewReader(file.decoded), nil
}

// open lets a mixer be heard. Only a game that has sounds needs a device, and it takes a
// moment until that can say that there is none.
func (s *sounds) open(m *mixer) (*output, error) {
	if s.device == nil {
		device, _, err := oto.NewContext(&oto.NewContextOptions{SampleRate: sampleRate, ChannelCount: 2, Format: oto.FormatFloat32LE})
		if err != nil {
			s.audible = false
			return nil, fmt.Errorf("the game is silent: %w", err)
		}
		s.device = device
	}
	player := s.device.NewPlayer(m)
	player.SetBufferSize(int(buffered.Seconds()*sampleRate) * heardBytes)
	if !s.paused {
		player.Play()
	}
	return &output{m, player}, nil
}

// find returns the voice with an ID, or nil if it is over or about to be.
func (s *sounds) find(id string) *voice {
	for _, v := range s.voices {
		if v.id == id && id != "" && !v.leaving {
			return v
		}
	}
	return nil
}

// change makes a voice sound like that from now on.
func (s *sounds) change(v *voice, sound api.Sound) error {
	sound, err := s.check(sound)
	if err != nil {
		return err
	}
	fixed := func(s api.Sound) api.Sound {
		return api.Sound{File: s.File, Loop: s.Loop, From: s.From, LoopFrom: s.LoopFrom}
	}
	if fixed(sound) != fixed(v.sound) {
		return fmt.Errorf("%s: the File, Loop, From and LoopFrom of a sound that plays cannot change", v.sound.File)
	}
	v.sound = sound
	return nil
}

// leave makes a voice fade out. If it stands still, nobody hears it, so it ends.
func (v *voice) leave() {
	v.leaving = true
	if v.still {
		v.level = 0
	}
}

// want makes a Music the one that plays, or none if it is nil.
func (s *sounds) want(music *scene.Music) error {
	var file string
	if music != nil {
		file = music.File
	}
	var wanted *voice
	others := false
	for _, v := range s.voices {
		switch {
		case v.world != nil:
		case v.sound.File == file:
			wanted = v
		default:
			others = true
			v.leave()
		}
	}
	if file == "" {
		return nil
	}
	if wanted == nil {
		if err := s.load(file); err != nil {
			return err
		}
		wanted = &voice{sound: api.Sound{File: file, Pitch: 1, Loop: true, Group: musicGroup, Fade: musicFade}, group: 1}
		if !others {
			wanted.level = 1 // there is nothing to make way
		}
		if err := s.begin(wanted); err != nil {
			return err
		}
	}
	wanted.leaving, wanted.sound.Volume = false, music.Volume
	return nil
}

// update moves on by dt seconds.
func (s *sounds) update(dt float64) error {
	var problems []error
	if s.audible && s.device != nil {
		if err := s.device.Err(); err != nil {
			s.audible = false
			problems = append(problems, fmt.Errorf("the game is silent: %w", err))
		}
	}
	if !s.paused {
		s.last = slices.DeleteFunc(s.last, func(o *output) bool { return !o.player.IsPlaying() })
	}
	s.voices = slices.DeleteFunc(s.voices, func(v *voice) bool {
		if v.own != nil {
			problems = append(problems, v.own.problem())
		}
		if v.passes(dt) {
			return false
		}
		if v.own != nil {
			if v.leaving {
				v.own.set(nil)
			}
			s.last = append(s.last, v.own)
		}
		return true
	})
	var loops []track
	for _, v := range s.voices {
		switch {
		case v.tape == nil:
		case v.own != nil:
			v.own.set([]track{s.track(v)})
		default:
			loops = append(loops, s.track(v))
		}
	}
	if s.loops != nil {
		problems = append(problems, s.loops.problem())
		s.loops.set(loops)
	} else if len(loops) > 0 {
		var err error
		s.loops, err = s.open(&mixer{wanted: loops})
		problems = append(problems, err)
	}
	return errors.Join(problems...)
}

// passes moves a voice on by dt seconds. It returns false when it is over.
func (v *voice) passes(dt float64) bool {
	step := math.Inf(1)
	if v.sound.Fade > 0 {
		step = dt / v.sound.Fade
	}
	if v.leaving {
		if v.level -= step; v.level <= 0 {
			return false
		}
	} else if v.still {
		return true
	} else {
		v.level = min(v.level+step, 1)
	}
	v.age += dt
	if v.at += dt * v.sound.Pitch; v.at < v.until {
		return true
	}
	if v.sound.Loop {
		v.at = v.sound.LoopFrom + math.Mod(v.at-v.sound.LoopFrom, v.until-v.sound.LoopFrom)
	}
	return v.sound.Loop
}

// loudness is how loud a voice is with everything that counts.
func (s *sounds) loudness(v *voice) float64 {
	setting := s.soundVolume
	if v.sound.Group == musicGroup {
		setting = s.musicVolume
	}
	return v.sound.Volume * v.level * v.group * setting
}

// track returns what a mixer needs to know about a voice. In the middle both
// sides are as loud as in the file, and to one side only the other gets quieter.
func (s *sounds) track(v *voice) track {
	loud := s.loudness(v)
	return track{v.tape, control{
		left:  loud * min(1-v.sound.Pan, 1),
		right: loud * min(1+v.sound.Pan, 1),
		pitch: v.sound.Pitch,
		still: v.still && !v.leaving,
	}}
}

// setVolume changes the player's setting, from 0 to 1.
func (s *sounds) setVolume(sounds, music float64) {
	s.soundVolume, s.musicVolume = min(max(sounds, 0), 1), min(max(music, 0), 1)
}

// outputs returns all that can be heard.
func (s *sounds) outputs() []*output {
	all := slices.Clone(s.last)
	if s.loops != nil {
		all = append(all, s.loops)
	}
	for _, v := range s.voices {
		if v.own != nil {
			all = append(all, v.own)
		}
	}
	return all
}

// pause silences everything, or lets it go on.
func (s *sounds) pause(paused bool) {
	if paused == s.paused {
		return
	}
	s.paused = paused
	for _, o := range s.outputs() {
		if paused {
			o.player.Pause()
		} else {
			o.player.Play()
		}
	}
}

// stop ends everything at once.
func (s *sounds) stop() {
	for _, o := range s.outputs() {
		o.player.Pause()
	}
	s.voices, s.loops, s.last = nil, nil, nil
}
