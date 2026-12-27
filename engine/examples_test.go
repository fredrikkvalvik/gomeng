package engine

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	cards "github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
	crowd "github.com/fredrikkvalvik/gomeng/examples/crowd/scripts"
	family "github.com/fredrikkvalvik/gomeng/examples/family/scripts"
)

func TestFamilyExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/family")
	g, err := newGame(Config{Scripts: family.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	parent, child, grandchild := named(g, "Parent"), named(g, "Child"), named(g, "Grandchild")
	before := []api.Vec2{parent.Transform.Position, child.Transform.Position, grandchild.Transform.Position}
	for range 60 {
		g.step(1. / 60)
	}
	assert.NotEqual(t, before[0], parent.Transform.Position)
	assert.NotEqual(t, before[1], child.Transform.Position)
	assert.Equal(t, before[2], grandchild.Transform.Position, "it only follows")
	assert.Empty(t, logs.String())
}

func TestCrowdExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/crowd")
	g, err := newGame(Config{Scripts: crowd.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	for range 3 {
		g.step(1. / 60)
	}
	assert.Len(t, g.entities(), 1001)
	assert.Empty(t, logs.String())
}

// Plays a turn of the cards example with the pointer.
func TestCardsExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/cards")
	g, err := newGame(Config{Width: 640, Height: 480, Scripts: cards.Host(), Scene: "scenes/main.toml"})
	require.NoError(t, err)
	h := &hand{t: t, g: g}
	on := func(e *scene.Entity) api.Vec2 { return g.View(e).Mul(e.World()).Apply(api.Vec2{}) }
	card := func(name string) *scene.Entity {
		return g.find(func(e *scene.Entity) bool {
			label, ok := scriptEntity{e, g}.Child("Name")
			return e.Name == "Card" && ok && label.Text() == name
		})
	}
	words := func(e *scene.Entity) string { return scriptEntity{e, g}.Text() }
	drag := func(from, to api.Vec2) {
		h.moves(from.X, from.Y)
		h.presses(from.X, from.Y)
		h.moves((from.X+to.X)/2, (from.Y+to.Y)/2)
		h.moves(to.X, to.Y)
		h.releases(to.X, to.Y)
	}
	h.moves(5, 200)
	assert.Equal(t, "Energy: 3 of 3", words(named(g, "Energy")))
	cannon := card("Cannon")
	require.NotNil(t, cannon)
	home := cannon.Transform.Position

	h.moves(on(cannon).X, on(cannon).Y)
	assert.Less(t, cannon.Transform.Position.Y, home.Y, "it rises")
	h.moves(5, 200)
	assert.Equal(t, home, cannon.Transform.Position)

	drag(on(cannon), api.Vec2{X: 320, Y: 300})
	h.moves(5, 200)
	assert.Equal(t, home, cannon.Transform.Position, "nothing is there but the map")

	camera, field := named(g, "Camera"), named(g, "Field")
	before := on(field)
	drag(api.Vec2{X: 320, Y: 300}, api.Vec2{X: 350, Y: 330})
	assert.Equal(t, api.Vec2{X: 610, Y: 450}, camera.Transform.Position)
	assert.Equal(t, api.Vec2{X: before.X + 30, Y: before.Y + 30}, on(field), "the map follows the pointer")

	drag(on(cannon), on(field))
	assert.Nil(t, g.Entity(cannon.ID()), "it has been played")
	assert.Equal(t, "Energy: 1 of 3", words(named(g, "Energy")))
	label, _ := scriptEntity{field, g}.Child("Name")
	assert.Equal(t, "Cannon", label.Text())

	wizard := card("Wizard")
	free := g.find(func(e *scene.Entity) bool { return e.Name == "Field" && e != field })
	drag(on(wizard), on(free))
	assert.NotNil(t, g.Entity(wizard.ID()), "it costs too much")
	archer := card("Archer")
	drag(on(archer), on(field))
	assert.NotNil(t, g.Entity(archer.ID()), "the field is taken")

	button := on(named(g, "End turn"))
	h.presses(button.X, button.Y)
	h.releases(button.X, button.Y)
	assert.Equal(t, "Energy: 3 of 3", words(named(g, "Energy")))
	assert.Nil(t, g.Entity(archer.ID()), "there are new cards")
	count := 0
	for _, e := range g.entities() {
		if e.Name == "Card" {
			count++
		}
	}
	assert.Equal(t, 5, count)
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

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
