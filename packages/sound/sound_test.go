package sound_test

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
	"github.com/fredrikkvalvik/gomeng/packages/sound/testdata/radio/scripts"
)

var calm, wild, rain, shot = file("calm"), file("wild"), file("rain"), file("shot")

func file(name string) script.SoundRef { return api.RefTo[script.SoundRef]("assets/" + name + ".wav") }

// radio is a game with the music calm at half its volume.
type radio struct {
	*gametest.Game
	t *testing.T
}

func newRadio(t *testing.T) radio {
	t.Chdir("testdata/radio")
	r := radio{gametest.Start(t, scripts.Host()), t}
	t.Cleanup(func() { assert.Empty(t, r.Problem()) })
	return r
}

type volumes = map[string]float64

// after lets some seconds pass, and says how loud each file is then.
func (r radio) after(seconds float64) volumes {
	r.t.Helper()
	r.StepBy(seconds)
	heard := volumes{}
	for _, v := range r.Sounds() {
		heard[filepath.Base(v.File.String())] += v.Volume
	}
	return heard
}

// at returns how far into its file the only voice of that is.
func (r radio) at(file script.SoundRef) float64 {
	r.t.Helper()
	for _, v := range r.Sounds() {
		if v.File == file {
			return v.At
		}
	}
	require.Fail(r.t, "not heard", file)
	return 0
}

func loop(file script.SoundRef) sound.Sound { return sound.Sound{File: file, Volume: 1, Loop: true} }

func TestPlay(t *testing.T) {
	r := newRadio(t)
	cloud := r.Find("Cloud")
	for range 5 {
		sound.Play(cloud, shot)
	}
	assert.Equal(t, volumes{"calm.wav": 0.5, "shot.wav": 1}, r.after(0.001), "all at once sound like one")
	assert.Zero(t, r.at(shot), "it is heard from its beginning")
	for range 10 {
		sound.Play(cloud, shot)
		r.after(0.05)
	}
	assert.Equal(t, volumes{"calm.wav": 0.5, "shot.wav": 4}, r.after(0.05), "more are noise")
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(1), "they are over")

	sound.Play(cloud, script.SoundRef{})
	assert.Empty(t, r.Logs())
	for range 2 {
		sound.Play(cloud, file("missing"))
	}
	assert.Contains(t, r.Logs(), "sound not played")
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(0.1))
	assert.Panics(t, func() { sound.Start(cloud, sound.Sound{File: shot, Volume: math.NaN()}) })
}

func TestLoopsBelongToTheirEntity(t *testing.T) {
	r := newRadio(t)
	cloud, sky := r.Find("Cloud"), r.Find("Sky")
	id := sound.Start(cloud, sound.Sound{File: rain, Volume: 0.5, Loop: true, Fade: 2})
	sound.Start(sky, loop(wild))
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.25, "wild.wav": 1}, r.after(1))
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.5, "wild.wav": 1}, r.after(1))
	at := r.at(rain)

	r.SetField(r.Find("Sky"), "Speed", 0.)
	assert.Equal(t, volumes{"calm.wav": 0.5, "wild.wav": 1}, r.after(0.3), "it stands still in a pause")
	r.SetField(r.Find("Sky"), "Speed", 1.)
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.5, "wild.wav": 1}, r.after(0.25))
	assert.InDelta(t, at+0.25, r.at(rain), 1e-9)

	r.SetField(sky, "Gone", cloud.Ref())
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.25, "wild.wav": 1}, r.after(1))
	_, ok := sound.Get(sky, id)
	assert.False(t, ok, "it is about to be over")
	assert.Equal(t, volumes{"calm.wav": 0.5, "wild.wav": 1}, r.after(1))
}

// The entities of a scene that starts over have the same IDs as before.
func TestLoopsEndWhenTheSceneStartsOver(t *testing.T) {
	r := newRadio(t)
	sound.Start(r.Find("Sky"), sound.Sound{File: rain, Volume: 1, Loop: true, Fade: 1})
	sound.Play(r.Find("Sky"), shot)
	r.after(1)
	r.SetField(r.Find("Sky"), "Next", "main")
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.75, "shot.wav": 1}, r.after(0.25), "the shot is heard to its end")
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(1))
}

func TestStoppingInAPause(t *testing.T) {
	r := newRadio(t)
	id := sound.Start(r.Find("Cloud"), sound.Sound{File: rain, Volume: 1, Loop: true, Fade: 0.5})
	r.after(1)
	r.SetField(r.Find("Sky"), "Speed", 0.)
	r.after(0.1)
	sound.Stop(r.Find("Cloud"), id)
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(0.1), "nobody heard it, so it does not come back to fade out")
	r.SetField(r.Find("Sky"), "Speed", 1.)
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(0.1))
}

func TestSettingsOfASound(t *testing.T) {
	r := newRadio(t)
	cloud := r.Find("Cloud")
	id := sound.Start(cloud, sound.Sound{File: rain, Volume: 1, Loop: true, From: 1.5, LoopFrom: 0.5})
	s, ok := sound.Get(cloud, id)
	require.True(t, ok)
	assert.Equal(t, 1., s.Pitch, "what is left out is filled in")
	r.after(0.1)
	r.after(0.25)
	assert.Equal(t, 1.75, r.at(rain))
	s.Pitch, s.Pan, s.From, s.LoopFrom, s.File = 2, -1, 0, 0, shot
	sound.Set(cloud, id, s)
	r.after(0.25)
	assert.Equal(t, 0.75, r.at(rain), "it started over, where it always does")
	now, _ := sound.Get(cloud, id)
	assert.Equal(t, sound.Sound{File: rain, Volume: 1, Pitch: 2, Pan: -1, Loop: true, From: 1.5, LoopFrom: 0.5}, now)
	sound.Stop(cloud, id)
	sound.Stop(cloud, "long gone")
	_, ok = sound.Get(cloud, id)
	assert.False(t, ok)

	id = sound.Start(cloud, sound.Sound{File: rain, Volume: 2, Pitch: 9, Pan: -2, Fade: -1, From: 3, Loop: true, LoopFrom: 2})
	now, _ = sound.Get(cloud, id)
	assert.Equal(t, sound.Sound{File: rain, Volume: 1, Pitch: 4, Pan: -1, From: 2, Loop: true}, now)
	r.after(0.1)
	r.after(0.1)
	assert.Empty(t, r.Logs())

	for range 30 {
		sound.Start(cloud, loop(wild))
	}
	assert.Contains(t, r.Logs(), "too many loops")
	assert.Empty(t, sound.Start(cloud, loop(wild)))
}

func TestMusic(t *testing.T) {
	r := newRadio(t)
	r.SetField(r.Find("Sky"), "Speed", 0.)
	assert.Equal(t, volumes{"calm.wav": 0.5}, r.after(0.1), "it begins at once, also in a pause")
	r.SetField(r.Find("Sky"), "Speed", 1.)
	r.SetField(r.Find("Sky"), "Next", "cave")
	assert.Equal(t, volumes{"calm.wav": 0.375, "wild.wav": 0.25}, r.after(0.25))
	at := r.at(calm)

	camera := r.Find("Camera")
	script.Set(camera, sound.Music{File: calm, Volume: 1})
	assert.Equal(t, volumes{"calm.wav": 0.875, "wild.wav": 0.125}, r.after(0.125), "it comes back")
	assert.InDelta(t, at+0.125, r.at(calm), 1e-9)
	assert.Equal(t, volumes{"calm.wav": 1}, r.after(1))
	script.Set(camera, sound.Music{Volume: 1})
	assert.Empty(t, r.after(1), "one without a File is silence")
}

func TestButtons(t *testing.T) {
	r := newRadio(t)
	r.Click("Plain")
	assert.Contains(t, r.after(0.1), "click.wav")
	assert.NotContains(t, r.after(0), "shot.wav")
	r.after(2)
	r.Click("Loud")
	assert.Contains(t, r.after(0.1), "shot.wav", "the closest one counts")
	assert.NotContains(t, r.after(0), "click.wav")
}

func TestVolume(t *testing.T) {
	r := newRadio(t)
	cloud := r.Find("Cloud")
	sound.Start(cloud, loop(rain))
	own := loop(wild)
	own.Music = true
	sound.Start(cloud, own)
	sound.SetVolume(cloud, 0.25, 0.5)
	want := volumes{"calm.wav": 0.25, "rain.wav": 0.25, "wild.wav": 0.5}
	assert.Equal(t, want, r.after(0.25))
	r.Reload()
	assert.Equal(t, want, r.after(0.25))
	r.after(0.5)
	assert.FileExists(t, filepath.Join(r.SaveDir(), "sound", "volume"))
	r.Restart()
	assert.Equal(t, volumes{"calm.wav": 0.25}, r.after(0.1), "it is kept until the next time")
	game := r.Game.Game() // all that a system has
	sounds, music := sound.Volume(game)
	assert.Equal(t, []float64{0.25, 0.5}, []float64{sounds, music})
	sound.SetVolume(game, -1, 2)
	sounds, music = sound.Volume(game)
	assert.Equal(t, []float64{0, 1}, []float64{sounds, music})
	assert.Empty(t, r.Logs())
}

func TestReload(t *testing.T) {
	r := newRadio(t)
	cloud := r.Find("Cloud")
	want := sound.Sound{File: rain, Volume: 0.5, Loop: true, Fade: 1, Pitch: 1}
	id := sound.Start(cloud, want)
	sound.Play(cloud, shot)
	r.after(0.25)
	r.after(0.5)
	before := r.Sounds()
	r.Reload()
	r.after(0)
	assert.Equal(t, before, r.Sounds(), "all go on where they were, with the same IDs")
	got, ok := sound.Get(r.Find("Cloud"), id)
	assert.True(t, ok)
	assert.Equal(t, want, got)
	assert.Empty(t, r.Logs())
}

// A script says what it wants in every update, and keeps the ID.
func TestSpeaker(t *testing.T) {
	r := newRadio(t)
	cloud := r.Find("Cloud")
	r.SetField(cloud, "File", rain.String())
	r.after(0.5)
	r.SetField(cloud, "Volume", 0.5)
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.5}, r.after(0.1))
	r.Reload()
	assert.Equal(t, volumes{"calm.wav": 0.5, "rain.wav": 0.5}, r.after(0.1))
}
