package engine

import (
	"bytes"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// wavFile writes a WAV file with one channel.
func wavFile(t *testing.T, name string, rate, samples int, sample func(i int) int16) string {
	t.Helper()
	data := make([]int16, samples)
	for i := range data {
		data[i] = sample(i)
	}
	size := uint32(samples * 2)
	var file bytes.Buffer
	file.WriteString("RIFF")
	for _, part := range []any{36 + size, []byte("WAVEfmt "), uint32(16), uint16(1), uint16(1), uint32(rate), uint32(rate * 2), uint16(2), uint16(16), []byte("data"), size, data} {
		require.NoError(t, binary.Write(&file, binary.LittleEndian, part))
	}
	path := filepath.Join(t.TempDir(), name)
	require.NoError(t, os.WriteFile(path, file.Bytes(), 0o644))
	return path
}

// silence writes a WAV file in which nothing can be heard.
func silence(t *testing.T, name string, seconds float64) string {
	t.Helper()
	return wavFile(t, name, 8000, int(seconds*8000), func(int) int16 { return 0 })
}

func voiceOf(id, file string) api.Voice {
	return api.Voice{ID: id, File: api.RefTo[api.SoundRef](file), Volume: 1, Pitch: 1}
}

func (s *sounds) ids() (ids []string) {
	for _, v := range s.voices {
		ids = append(ids, v.ID)
	}
	return ids
}

func TestSoundsFollowTheList(t *testing.T) {
	s := newSounds(anywhere{})
	hit := silence(t, "hit.wav", 1)
	a, b := voiceOf("a", hit), voiceOf("b", hit)
	assert.Empty(t, s.follow([]api.Voice{a, b, {ID: "no file"}}))
	assert.Equal(t, []string{"a", "b"}, s.ids())
	first := s.voices[0]
	a.At, a.Volume = 0.5, 0.25
	assert.Empty(t, s.follow([]api.Voice{b, a}))
	assert.Same(t, first, s.voices[1], "it goes on")
	assert.Equal(t, a, first.Voice)
	a.Loop = true
	assert.Empty(t, s.follow([]api.Voice{a}))
	assert.NotSame(t, first, s.voices[0], "it is another sound with the same ID")
	assert.Empty(t, s.follow(nil))
	assert.Empty(t, s.voices)
}

func TestVoicesThatCannotBeHeard(t *testing.T) {
	s := newSounds(anywhere{})
	hit := silence(t, "hit.wav", 1)
	text := filepath.Join(t.TempDir(), "words.txt")
	require.NoError(t, os.WriteFile(text, nil, 0o644))
	broken := filepath.Join(t.TempDir(), "broken.ogg")
	require.NoError(t, os.WriteFile(broken, []byte("no"), 0o644))
	for problem, change := range map[string]func(v *api.Voice){
		"load sound: open": func(v *api.Voice) { v.File = api.RefTo[api.SoundRef]("missing.wav") },
		"only WAV and OGG": func(v *api.Voice) { v.File = api.RefTo[api.SoundRef](text) },
		"broken.ogg":       func(v *api.Voice) { v.File = api.RefTo[api.SoundRef](broken) },
		"the Volume":       func(v *api.Voice) { v.Volume = math.NaN() },
		"the Pitch":        func(v *api.Voice) { v.Pitch = 0 },
		"the Pan":          func(v *api.Voice) { v.Pan = -2 },
		"the At":           func(v *api.Voice) { v.At = 1.5 },
		"the LoopFrom":     func(v *api.Voice) { v.Loop, v.LoopFrom = true, 1 },
		"has the ID":       func(v *api.Voice) { v.ID = "good" },
	} {
		wrong := voiceOf("wrong", hit)
		change(&wrong)
		problems := s.follow([]api.Voice{voiceOf("good", hit), wrong})
		if assert.Len(t, problems, 1, problem) {
			assert.ErrorContains(t, problems[0], problem)
		}
		assert.Equal(t, []string{"good"}, s.ids(), "the others are heard")
	}
}

// singer is a system that wants a list of voices.
type singer struct {
	voices []api.Voice
	fails  bool
}

func (s *singer) Sounds() []script.Voice {
	if s.fails {
		panic("hoarse")
	}
	return s.voices
}

func TestSoundsOfSystems(t *testing.T) {
	hit := silence(t, "hit.wav", 1)
	g := newSmall(t, "")
	logs := logged(t)
	one, two := &singer{voices: []api.Voice{voiceOf("a", hit)}}, &singer{voices: []api.Voice{voiceOf("b", hit), voiceOf("c", "none.wav")}}
	for _, s := range []*singer{one, two} {
		all, err := newSystems([]api.Loader{script.NewLoader(func() *singer { return s })})
		require.NoError(t, err)
		g.systems = append(g.systems[:len(g.systems):len(g.systems)], all...)
	}
	g.step(0.1)
	assert.Empty(t, g.sounds.voices, "previews only call step")
	play := func() { g.play(0.1, pointing{outside: true}, typing{}) }
	play()
	play()
	assert.Equal(t, []string{"a", "b"}, g.sounds.ids())
	assert.Equal(t, 1, bytes.Count(logs.Bytes(), []byte("sound not played")), logs.String())
	assert.Empty(t, g.ScriptProblem())

	one.fails = true
	play()
	assert.Equal(t, []string{"b"}, g.sounds.ids(), "one that is stopped is silent")

	audio := script.Loaded[script.Audio](systemGame{g})
	seconds, ok := audio.Length(api.RefTo[api.SoundRef](hit))
	assert.True(t, ok)
	assert.Equal(t, 1., seconds)
	for _, none := range []string{"", "none.wav"} {
		_, ok = audio.Length(api.RefTo[api.SoundRef](none))
		assert.False(t, ok)
	}
}
