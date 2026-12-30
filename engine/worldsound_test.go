package engine

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// talksAs returns what a script on an entity has.
func (h *hand) talksAs(id string) api.Context {
	h.t.Helper()
	e := h.g.Entity(id)
	require.NotNil(h.t, e)
	return scriptContext{scriptEntity: scriptEntity{e, h.g}, script: "Test"}
}

// listens lets some time of the player pass and returns how loud each file is.
func (h *hand) listens(seconds float64) map[string]float64 {
	h.t.Helper()
	h.g.play(seconds, pointing{outside: true}, typing{})
	stage := Stage{g: h.g}
	heard := map[string]float64{}
	for _, s := range stage.Sounds() {
		heard[filepath.Base(s.File.String())] += s.Volume
	}
	return heard
}

type volumes = map[string]float64

func TestLoopsBelongToTheirEntity(t *testing.T) {
	rain, wind, shot := silence(t, "rain.wav", 1), silence(t, "wind.wav", 1), silence(t, "shot.wav", 10)
	h := newHand(t, part(t, "cloud", ""), part(t, "sky", "", &scene.Realtime{}))
	cloud, sky := h.talksAs("cloud"), h.talksAs("sky")
	id := cloud.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 0.5, Loop: true, Fade: 2})
	sky.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](wind), Volume: 1, Loop: true})
	cloud.Play(api.RefTo[api.SoundRef](shot))
	assert.Equal(t, volumes{"rain.wav": 0.25, "wind.wav": 1, "shot.wav": 1}, h.listens(1))
	assert.Equal(t, volumes{"rain.wav": 0.5, "wind.wav": 1, "shot.wav": 1}, h.listens(1))

	cloud.SetSpeed(0)
	assert.Equal(t, volumes{"wind.wav": 1, "shot.wav": 1}, h.listens(1), "it stands still in a pause")
	at := h.g.sounds.find(id).at
	h.listens(0.3)
	assert.Equal(t, at, h.g.sounds.find(id).at)
	cloud.SetSpeed(1)
	assert.Equal(t, volumes{"rain.wav": 0.5, "wind.wav": 1, "shot.wav": 1}, h.listens(0.25))

	cloud.Destroy(entityRef("cloud"))
	assert.Equal(t, volumes{"rain.wav": 0.25, "wind.wav": 1, "shot.wav": 1}, h.listens(1))
	_, ok := sky.Sound(id)
	assert.False(t, ok, "it is about to be over")
	assert.Equal(t, volumes{"wind.wav": 1, "shot.wav": 1}, h.listens(1))
}

func TestStoppingInAPause(t *testing.T) {
	rain := silence(t, "rain.wav", 1)
	h := newHand(t, part(t, "cloud", ""))
	cloud := h.talksAs("cloud")
	cloud.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 1, Loop: true, Fade: 5})
	h.listens(5)
	cloud.SetSpeed(0)
	h.listens(1)
	cloud.SwitchScene(api.RefTo[api.SceneRef]("main"))
	assert.Empty(t, h.listens(0.1), "nobody heard it, so it does not come back to fade out")
	assert.Empty(t, h.listens(0.1))
	assert.Empty(t, h.g.sounds.voices)
}

func TestSettingsOfASound(t *testing.T) {
	logs := logged(t)
	rain := silence(t, "rain.wav", 2)
	h := newHand(t, part(t, "cloud", ""))
	ctx := h.talksAs("cloud")
	id := ctx.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 1, Loop: true, From: 1.5, LoopFrom: 0.5})
	sound, ok := ctx.Sound(id)
	require.True(t, ok)
	assert.Equal(t, 1., sound.Pitch, "what is left out is filled in")
	h.listens(0.25)
	assert.Equal(t, 1.75, h.g.sounds.find(id).at)
	sound.Pitch, sound.Pan = 2, -1
	ctx.SetSound(id, sound)
	h.listens(0.25)
	assert.Equal(t, 0.75, h.g.sounds.find(id).at, "it started over")
	now, _ := ctx.Sound(id)
	assert.Equal(t, sound, now)
	assert.Empty(t, logs.String())

	sound.LoopFrom = 0
	ctx.SetSound(id, sound)
	assert.Contains(t, logs.String(), "cannot change")
	now, _ = ctx.Sound(id)
	assert.Equal(t, 0.5, now.LoopFrom)
	for wrong, sound := range map[string]api.Sound{
		"Volume":               {File: api.RefTo[api.SoundRef](rain), Volume: 2},
		"Pitch":                {File: api.RefTo[api.SoundRef](rain), Pitch: 9},
		"Pan must":             {File: api.RefTo[api.SoundRef](rain), Pan: -2},
		"Fade":                 {File: api.RefTo[api.SoundRef](rain), Fade: -1},
		"From must":            {File: api.RefTo[api.SoundRef](rain), From: 3},
		"the end of the file":  {File: api.RefTo[api.SoundRef](rain), Loop: true, LoopFrom: 2},
		"load sound: open non": {File: api.RefTo[api.SoundRef]("none.wav")},
	} {
		assert.Empty(t, ctx.PlaySound(sound))
		assert.Contains(t, logs.String(), wrong)
	}
	for range mostLoops {
		ctx.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Loop: true})
	}
	assert.Contains(t, logs.String(), "24 loops already")
	assert.Len(t, h.g.sounds.voices, mostLoops)

	ctx.StopSound(id)
	ctx.StopSound("long gone")
	_, ok = ctx.Sound(id)
	assert.False(t, ok)
}

func TestGroupVolumes(t *testing.T) {
	tune, rain := silence(t, "tune.wav", 1), silence(t, "rain.wav", 1)
	h := newHand(t, part(t, "cloud", ""), part(t, "radio", "", &scene.Music{File: api.RefTo[api.SoundRef](tune), Volume: 1}))
	ctx := h.talksAs("cloud")
	ctx.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 1, Loop: true, Group: "weather", Fade: 1})
	h.listens(1)
	ctx.SetGroupVolume("music", 0.5, 1)
	assert.Equal(t, 0.5, ctx.GroupVolume("music"))
	assert.Equal(t, 1., ctx.GroupVolume("weather"))
	ctx.SetSpeed(0)
	assert.Equal(t, volumes{"tune.wav": 0.75}, h.listens(0.5), "also in a pause")
	assert.Equal(t, volumes{"tune.wav": 0.5}, h.listens(0.5))
	ctx.SetSpeed(1)
	ctx.SetVolume(0.5, 0.1)
	ctx.SetGroupVolume("weather", 0.5, 0)
	assert.InDeltaMapValues(t, volumes{"tune.wav": 0.05, "rain.wav": 0.25}, h.listens(0.1), 1e-9)

	ctx.SetVolume(1, 1)
	ctx.SwitchScene(api.RefTo[api.SceneRef]("main"))
	assert.InDeltaMapValues(t, volumes{"tune.wav": 0.5, "rain.wav": 0.5}, h.listens(0.5), 0.26, "what fades out does not get louder")
	assert.Less(t, h.listens(0.1)["rain.wav"], 0.3)
	assert.Equal(t, 1., scriptContext{scriptEntity: scriptEntity{h.g.current.scene.Entities()[0], h.g}}.GroupVolume("weather"))
}

func TestSoundsAfterAReload(t *testing.T) {
	logs := logged(t)
	rain, shot := silence(t, "rain.wav", 2), silence(t, "shot.wav", 2)
	h := newHand(t, part(t, "cloud", ""))
	ctx := h.talksAs("cloud")
	want := api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 0.5, Loop: true, Fade: 1, Group: "weather", Pitch: 1}
	id := ctx.PlaySound(want)
	over := ctx.PlaySound(api.Sound{File: api.RefTo[api.SoundRef](rain), Volume: 1, Loop: true, Fade: 9})
	ctx.Play(api.RefTo[api.SoundRef](shot))
	ctx.SetGroupVolume("weather", 0.5, 0)
	h.listens(1.25)
	ctx.StopSound(over)
	stage := Stage{g: h.g}
	require.NoError(t, stage.Reload())
	ctx = h.talksAs("cloud")
	assert.Equal(t, volumes{"rain.wav": 0.25}, h.listens(0.25))
	assert.Equal(t, 1.5, h.g.sounds.find(id).at)
	got, ok := ctx.Sound(id)
	assert.True(t, ok)
	assert.Equal(t, want, got)

	state, err := h.g.Save()
	require.NoError(t, err)
	state.Current.Loops[0].Sound.File = api.RefTo[api.SoundRef]("gone.wav")
	require.NoError(t, h.g.Load(state))
	assert.Empty(t, h.listens(0.1))
	assert.Contains(t, logs.String(), "a sound does not go on")
}

func TestOwnMusic(t *testing.T) {
	calm, wild, drum := silence(t, "calm.wav", 3), silence(t, "wild.wav", 3), silence(t, "drum.wav", 3)
	h := newHand(t, withScript(part(t, "band", "", &scene.Realtime{}), "Band"))
	h.sets("band", "Drum", textValue(drum))
	h.sets("band", "Tune", textValue(calm))
	h.listens(0.5)
	assert.Equal(t, volumes{"calm.wav": 1, "drum.wav": 0}, h.listens(0.5))
	h.sets("band", "Excited", number(0.5))
	assert.Equal(t, volumes{"calm.wav": 1, "drum.wav": 0.5}, h.listens(0.5))
	assert.Equal(t, h.g.sounds.voices[0].at, h.g.sounds.voices[1].at)
	h.sets("band", "Tune", textValue(wild))
	assert.Equal(t, volumes{"calm.wav": 0.5, "wild.wav": 0.5, "drum.wav": 0.5}, h.listens(0.5))
	assert.Equal(t, volumes{"wild.wav": 1, "drum.wav": 0.5}, h.listens(0.5))
	assert.Empty(t, h.g.ScriptProblem())
}
