package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/examples/waves/scripts"
)

// Plays the waves example, where scripts do everything they can do together.
func TestWavesExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/waves")
	g, err := newGame(Config{Width: 640, Height: 480, Scripts: scripts.Host(), Scene: "scenes/main.toml", Global: "scenes/global.toml"})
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
	gold := func() string { return scene.ComponentsOf[scene.Text](named(g, "Purse"))[0].Text }
	playUntil("a shot", func() bool { return named(g, "Shot") != nil })
	playUntil("gold", func() bool { return gold() == "Gold: 1" })
	playUntil("the star", in("scenes/won.toml"))
	assert.EqualValues(t, 5, field(t, g, named(g, "Bank"), "Gold").Int)
	g.step(1. / 60)
	assert.Equal(t, "Gold: 5", gold(), "it is still there")
	playUntil("the next wave", in("scenes/main.toml"))
	h := &hand{t: t, g: g}
	h.moves(560, 446)
	h.presses(560, 446)
	h.releases(560, 446)
	assert.Equal(t, 2.0, g.speed)
	assert.Equal(t, "Speed: 2", scene.ComponentsOf[scene.Text](named(g, "Speed"))[0].Text)
	playUntil("the star again", in("scenes/won.toml"))
	assert.EqualValues(t, 10, field(t, g, named(g, "Bank"), "Gold").Int)
	assert.Empty(t, g.ScriptProblem())
	assert.Empty(t, logs.String())
}
