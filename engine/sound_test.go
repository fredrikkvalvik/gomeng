package engine

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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

func TestSounds(t *testing.T) {
	s := newSounds(anywhere{})
	hit := silence(t, "hit.wav", 1)
	start := func(path string) error {
		_, err := s.play(api.Sound{File: api.RefTo[api.SoundRef](path), Volume: 1}, &world{}, "", 1)
		return err
	}
	play := func(times int, apart float64) int {
		for range times {
			require.NoError(t, start(hit))
			require.NoError(t, s.update(apart))
		}
		return len(s.voices)
	}
	assert.Equal(t, 1, play(5, 0.001), "all at once sound like one")
	assert.Equal(t, mostAlike, play(10, 0.05))
	require.NoError(t, s.update(1))
	assert.Empty(t, s.voices, "they are over")

	s.pause(true)
	assert.Zero(t, play(1, 0))
	s.pause(false)

	assert.ErrorContains(t, start("missing.wav"), "load sound")
	text := filepath.Join(t.TempDir(), "words.txt")
	require.NoError(t, os.WriteFile(text, nil, 0o644))
	assert.ErrorContains(t, start(text), "only WAV and OGG")
	broken := filepath.Join(t.TempDir(), "broken.ogg")
	require.NoError(t, os.WriteFile(broken, []byte("no"), 0o644))
	assert.ErrorContains(t, start(broken), "broken.ogg")
}

func TestMusicFades(t *testing.T) {
	s := newSounds(anywhere{})
	calm := &scene.Music{File: api.RefTo[api.SoundRef](silence(t, "calm.wav", 1)), Volume: 1}
	wild := &scene.Music{File: api.RefTo[api.SoundRef](silence(t, "wild.wav", 1)), Volume: 1}
	plays := func(dt float64, music *scene.Music) map[string]float64 {
		require.NoError(t, s.want(music))
		require.NoError(t, s.update(dt))
		levels := map[string]float64{}
		for _, v := range s.voices {
			levels[filepath.Base(v.sound.File.String())] = v.level
		}
		return levels
	}
	assert.Equal(t, map[string]float64{"calm.wav": 1}, plays(0.1, calm), "the first one begins at once")
	assert.Equal(t, map[string]float64{"calm.wav": 0.75, "wild.wav": 0.25}, plays(0.25, wild))
	assert.Equal(t, map[string]float64{"calm.wav": 0.875, "wild.wav": 0.125}, plays(0.125, calm), "it comes back")
	assert.Len(t, plays(1, wild), 1)
	assert.Empty(t, plays(1, nil))
}

func TestSoundsInAGame(t *testing.T) {
	click, tune := silence(t, "click.wav", 1), silence(t, "tune.wav", 1)
	h := newHand(t,
		withScript(part(t, "menu", "", &scene.Theme{ButtonSound: api.RefTo[api.SoundRef](click)}), "Menu"),
		part(t, "Play", "menu", button(20, 10)),
		part(t, "music", "", &scene.Music{File: api.RefTo[api.SoundRef](tune), Volume: 0.5}),
	)
	h.g.sounds.stop()
	h.g.sounds.pause(false)
	h.moves(0, 0)
	assert.Equal(t, tune, h.g.music.File.String())
	h.presses(0, 0)
	h.releases(0, 0)
	require.Len(t, h.g.sounds.voices, 1)
	assert.Equal(t, click, h.g.sounds.voices[0].sound.File.String())

	logs := logged(t)
	add(t, h.g, touchable("clock", "Clock", 50, 50))
	h.sets("clock", "Sound", textValue("missing.wav"))
	h.g.step(0.1)
	h.g.step(0.1)
	assert.Equal(t, 1, bytes.Count(logs.Bytes(), []byte("sound not played")), logs.String())
	assert.Empty(t, h.g.ScriptProblem())

	for wrong, music := range map[string]*scene.Music{
		"load sound": {File: api.RefTo[api.SoundRef]("missing.ogg"), Volume: 1},
		"Volume":     {Volume: 2},
	} {
		assert.ErrorContains(t, h.g.Apply(atTheEnd(h.g.current.scene, []scene.EntityData{part(t, "wrong", "", music)})), wrong)
	}
}
