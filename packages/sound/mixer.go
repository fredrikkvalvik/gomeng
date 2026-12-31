package sound

import (
	"crypto/rand"
	"log/slog"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

const (
	// mostAlike is how many of the same sound can be heard at once, and mostSounds how many
	// sounds in all. More are a blast of noise. Loops do not count.
	mostAlike  = 4
	mostSounds = 24
	mostLoops  = 24
	// apart is how many seconds must be between two of the same sound. Closer together, they
	// only sound like a louder one.
	apart = 0.04
	// shortest is how many seconds a part must have to be repeated.
	shortest = 0.001
	// musicFade is how many seconds one Music takes to make way for another.
	musicFade = 1

	// volumeFile is where the disk has the player's volumes, and volumeDelay how many seconds
	// they must be left alone before they are written, so that dragging a slider does not
	// write all the time.
	volumeFile  = "sound/volume"
	volumeDelay = 0.5
)

// Mixer is the system. It keeps the books: what plays, where in its file it is, and how loud.
// The engine plays what is in Sounds.
type Mixer struct {
	voices []*voice // in the order they began
	volume levels   // the player's settings

	opened         bool   // it knows what is on the disk
	resumed        bool   // it goes on from a state
	stored, latest levels // the volumes on the disk, and those of the last update
	unchanged      float64
	full           bool // the log says that there are too many loops
}

// levels is how loud sounds and music are, from 0 to 1.
type levels struct{ Sounds, Music float64 }

// voice is one sound that plays. Its fields are exported to be saved.
type voice struct {
	ID    string
	Sound Sound
	Owner script.EntityRef // the entity that started it; empty for a Music, which goes from scene to scene
	Run   string           // the run of the scene that the owner was in

	Age     float64 // seconds
	At      float64 // seconds into the file
	Until   float64 // how long the file is
	Level   float64 // how far it has faded in
	Leaving bool    // it is fading out
	Still   bool    // it waits for the end of a pause
}

func newMixer() *Mixer { return &Mixer{volume: levels{1, 1}} }

// mixerOf returns the mixer of a game, with the volumes of the last time.
func mixerOf(in script.Subject) *Mixer {
	m := script.Loaded[*Mixer](in)
	m.open(in.Game())
	return m
}

func (m *Mixer) open(game script.Game) {
	if m.opened {
		return
	}
	m.opened = true
	if m.resumed {
		m.measure(script.Loaded[script.Audio](game))
		return
	}
	if file, ok := script.Loaded[script.Disk](game).Read(volumeFile); ok {
		if err := script.Decode(file, &m.volume); err != nil {
			slog.Warn("volumes not read", "error", err)
		}
	}
	m.stored, m.latest = m.volume, m.volume
}

// measure looks at the files again after a reload: they may have changed.
func (m *Mixer) measure(files script.Audio) {
	m.voices = slices.DeleteFunc(m.voices, func(v *voice) bool {
		seconds, ok := files.Length(v.Sound.File)
		v.Until, v.Sound = seconds, v.Sound.within(seconds)
		if v.At >= seconds {
			v.At = v.Sound.LoopFrom
		}
		return !ok
	})
}

func (m *Mixer) start(on script.Subject, s Sound) (id string) {
	seconds, ok := script.Loaded[script.Audio](on.Game()).Length(s.File)
	if !ok || !s.Loop && m.crowded(s.File) || s.Loop && m.tooManyLoops() {
		return ""
	}
	s = s.within(seconds)
	run := script.Loaded[script.Running](on.Game()).Run(on.Ref())
	return m.begin(&voice{Sound: s, Owner: on.Ref(), Run: run, Until: seconds}).ID
}

func (m *Mixer) begin(v *voice) *voice {
	v.ID, v.At = rand.Text(), v.Sound.From
	if v.Sound.Fade == 0 {
		v.Level = 1
	}
	m.voices = append(m.voices, v)
	return v
}

func (m *Mixer) count(which func(*voice) bool) (n int) {
	for _, v := range m.voices {
		if which(v) {
			n++
		}
	}
	return n
}

// crowded says if one more sound from a file would be too much.
func (m *Mixer) crowded(file script.SoundRef) bool {
	once := func(v *voice) bool { return !v.Sound.Loop }
	alike := func(v *voice) bool { return once(v) && v.Sound.File == file }
	return m.count(once) >= mostSounds || m.count(alike) >= mostAlike ||
		m.count(func(v *voice) bool { return alike(v) && v.Age < apart }) > 0
}

// tooManyLoops says if there can be no more. The log says so, because it can also be the scene
// that has too many entities with one.
func (m *Mixer) tooManyLoops() bool {
	if m.count(func(v *voice) bool { return v.Sound.Loop && !v.isMusic() }) < mostLoops {
		return false
	}
	if !m.full {
		m.full = true
		slog.Error("sound not played: there are too many loops already", "loops", mostLoops)
	}
	return true
}

// find returns the voice with an ID, or nil if it is over or about to be.
func (m *Mixer) find(id string) *voice {
	for _, v := range m.voices {
		if v.ID == id && !v.Leaving {
			return v
		}
	}
	return nil
}

// Hear plays the sound of a button.
func (m *Mixer) Hear(game script.Game, on script.EntityRef, message any) {
	if _, ok := message.(script.Pressed); !ok {
		return
	}
	button, ok := game.Entity(on)
	if !ok {
		return
	}
	if file := buttonSound(game, button); file.IsSet() {
		m.open(game)
		m.start(button, Sound{File: file, Volume: 1})
	}
}

// buttonSound returns that of the closest Buttons that has one.
func buttonSound(game script.Game, button script.Entity) script.SoundRef {
	for e, ok := button, true; ok; e, ok = e.Parent() {
		if b, _ := script.Get[Buttons](e); b.Pressed.IsSet() {
			return b.Pressed
		}
	}
	running := script.Loaded[script.Running](game)
	for e, b := range script.All[Buttons](game) {
		if b.Pressed.IsSet() && running.IsGlobal(e.Ref()) {
			return b.Pressed
		}
	}
	return script.SoundRef{}
}

// AfterUpdate lets dt seconds of the player's time pass for all sounds.
func (m *Mixer) AfterUpdate(game script.Game, dt float64) {
	m.open(game)
	m.followMusic(game)
	running := script.Loaded[script.Running](game)
	for _, v := range m.voices {
		switch {
		case !v.Sound.Loop || v.isMusic() || v.Leaving:
		case running.Run(v.Owner) != v.Run: // it is gone, or the scene has started over
			v.leave()
		default:
			v.Still = running.Speed(v.Owner) == 0
		}
	}
	m.voices = slices.DeleteFunc(m.voices, func(v *voice) bool { return !v.passes(dt) })
	m.keepVolume(game, dt)
}

// followMusic makes the Music of the scene the one that plays.
func (m *Mixer) followMusic(game script.Game) {
	var music Music
	if on, ok := script.Find[Music](game); ok {
		music, _ = script.Get[Music](on)
	}
	var wanted *voice
	others := false
	for _, v := range m.voices {
		switch {
		case !v.isMusic():
		case v.Sound.File == music.File:
			wanted = v
		default:
			others = true
			v.leave()
		}
	}
	if wanted == nil {
		seconds, ok := script.Loaded[script.Audio](game).Length(music.File)
		if !ok {
			return
		}
		wanted = m.begin(&voice{Sound: Sound{File: music.File, Pitch: 1, Loop: true, Music: true, Fade: musicFade}, Until: seconds})
		if !others {
			wanted.Level = 1 // there is nothing to make way
		}
	}
	wanted.Leaving, wanted.Sound.Volume = false, music.Volume
}

// isMusic says if it is the Music of a scene.
func (v *voice) isMusic() bool { return !v.Owner.IsSet() }

// leave makes a voice fade out. If it stands still, nobody hears it, so it ends.
func (v *voice) leave() {
	v.Leaving = true
	if v.Still {
		v.Level = 0
	}
}

// passes moves a voice on by dt seconds. It returns false when it is over.
func (v *voice) passes(dt float64) bool {
	step := math.Inf(1)
	if v.Sound.Fade > 0 {
		step = dt / v.Sound.Fade
	}
	switch {
	case v.Leaving:
		if v.Level -= step; v.Level <= 0 {
			return false
		}
	case v.Still:
		return true
	default:
		v.Level = min(v.Level+step, 1)
	}
	first := v.Age == 0
	if v.Age += dt; first {
		return true // nobody has heard it yet
	}
	if v.At += dt * v.Sound.Pitch; v.At < v.Until {
		return true
	}
	if v.Sound.Loop {
		v.At = v.Sound.LoopFrom + math.Mod(v.At-v.Sound.LoopFrom, v.Until-v.Sound.LoopFrom)
	}
	return v.Sound.Loop
}

// keepVolume writes the volumes once they have been left alone.
func (m *Mixer) keepVolume(game script.Game, dt float64) {
	if m.volume != m.latest {
		m.latest, m.unchanged = m.volume, 0
		return
	}
	if m.unchanged += dt; m.volume == m.stored || m.unchanged < volumeDelay {
		return
	}
	m.stored = m.volume // also if it fails, or it would try again on every update
	file, err := script.Encode(m.volume)
	if err != nil {
		slog.Error("volumes not kept", "error", err)
		return
	}
	script.Loaded[script.Disk](game).Write(volumeFile, file)
}

// Sounds is what the engine plays.
func (m *Mixer) Sounds() []script.Voice {
	var heard []script.Voice
	for _, v := range m.voices {
		volume := m.volume.Sounds
		if v.Sound.Music {
			volume = m.volume.Music
		}
		heard = append(heard, script.Voice{
			ID: v.ID, File: v.Sound.File, At: v.At, Loop: v.Sound.Loop, LoopFrom: v.Sound.LoopFrom,
			Volume: v.Sound.Volume * v.Level * volume, Pitch: v.Sound.Pitch, Pan: v.Sound.Pan, Held: v.Still && !v.Leaving,
		})
	}
	return heard
}

// state is what goes on after a reload.
type state struct {
	Voices         []voice
	Volume, Stored levels
}

// SaveState returns all that plays, and how loud the player wants it.
func (m *Mixer) SaveState() ([]byte, error) {
	s := state{Volume: m.volume, Stored: m.stored}
	for _, v := range m.voices {
		s.Voices = append(s.Voices, *v)
	}
	return script.Encode(s)
}

// LoadState goes on from what SaveState returned.
func (m *Mixer) LoadState(data []byte) error {
	var s state
	if err := script.Decode(data, &s); err != nil {
		return err
	}
	for _, v := range s.Voices {
		m.voices = append(m.voices, &v)
	}
	m.volume, m.latest, m.stored, m.resumed = s.Volume, s.Volume, s.Stored, true
	return nil
}
