package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/examples/waves/scripts"
)

// Plays the waves example, where scripts do everything they can do together.
func TestWavesExample(t *testing.T) {
	logs := logged(t)
	t.Chdir("../examples/waves")
	g, err := newGame(Config{Scripts: scripts.Host(), Scene: "scenes/main.toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	playUntil := func(what string, done func() bool) {
		t.Helper()
		for range 60 * 60 {
			g.step(1. / 60)
			if done() {
				return
			}
		}
		require.Fail(t, "it never happened: "+what)
	}
	in := func(file string) func() bool { return func() bool { return g.current.file == file } }
	coins := func() (n int) {
		for _, e := range g.entities() {
			if e.Name == "Coin" {
				n++
			}
		}
		return n
	}
	playUntil("a shot", func() bool { return named(g, "Shot") != nil })
	playUntil("a coin", func() bool { return coins() == 1 })
	playUntil("the star", in("scenes/won.toml"))
	assert.EqualValues(t, 5, field(t, g, named(g, "Bank"), "Gold").Int)
	g.step(1. / 60)
	assert.Equal(t, 5, coins(), "the gold is still there")
	playUntil("the next wave", in("scenes/main.toml"))
	playUntil("the star again", in("scenes/won.toml"))
	assert.EqualValues(t, 10, field(t, g, named(g, "Bank"), "Gold").Int)
	assert.Empty(t, g.ScriptProblem())
	assert.Empty(t, logs.String())
}

// The files must look like the editor writes them, so that saving one shows only
// the user's own changes in git.
func TestExampleFilesAreAsSaved(t *testing.T) {
	files, err := filepath.Glob("../examples/*/*/*.toml")
	require.NoError(t, err)
	require.NotEmpty(t, files)
	for _, path := range files {
		file, err := os.ReadFile(path)
		require.NoError(t, err)
		s, warnings, err := scene.Decode(file)
		require.NoError(t, err)
		assert.Empty(t, warnings, path)
		saved, err := s.Encode()
		require.NoError(t, err)
		assert.Equal(t, string(saved), string(file), path)
	}
}
