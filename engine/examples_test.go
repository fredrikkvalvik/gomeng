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

// Plays the cards example with the pointer, from the main menu and back.
func TestCardsExample(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/cards")
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: cards.Host(), Scene: "scenes/menu.toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	g.saves = &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	h := &hand{t: t, g: g}
	on := func(e *scene.Entity) api.Vec2 {
		require.NotNil(t, e)
		return g.View(e).Mul(e.World()).Apply(api.Vec2{})
	}
	words := func(e *scene.Entity) string { return scriptEntity{e, g}.Text() }
	labelled := func(kind, name string) *scene.Entity {
		return g.find(func(e *scene.Entity) bool {
			label, ok := scriptEntity{e, g}.Child("Name")
			return e.Name == kind && ok && label.Text() == name
		})
	}
	wait := func() {
		for range 60 {
			g.step(1. / 60)
		}
	}
	card := func(name string) *scene.Entity { return labelled("Card", name) }
	shown := func(name string) bool { return !named(g, name).IsHidden() }
	click := func(e *scene.Entity) {
		h.moves(on(e).X, on(e).Y)
		h.presses(on(e).X, on(e).Y)
		h.releases(on(e).X, on(e).Y)
	}
	drag := func(from, to api.Vec2) {
		h.moves(from.X, from.Y)
		h.presses(from.X, from.Y)
		h.moves((from.X+to.X)/2, (from.Y+to.Y)/2)
		h.moves(to.X, to.Y)
		h.releases(to.X, to.Y)
	}

	h.moves(5, 5)
	click(named(g, "Continue"))
	assert.NotNil(t, named(g, "Continue"), "there is no saved game")
	assert.False(t, shown("Best"))
	assert.Less(t, on(named(g, "Play")).Y, on(named(g, "How to play")).Y)
	click(named(g, "How to play"))
	assert.True(t, shown("Help"))
	click(named(g, "Play"))
	assert.NotNil(t, named(g, "Help"), "the window covers the button")
	click(named(g, "Got it"))
	assert.False(t, shown("Help"))
	click(named(g, "Play"))

	h.moves(5, 80)
	wait()
	assert.Equal(t, "Energy: 3 of 3", words(named(g, "Energy")))
	cannon := card("Cannon")
	require.NotNil(t, cannon)
	home := cannon.Transform.Position
	h.moves(on(cannon).X, on(cannon).Y)
	wait()
	assert.Equal(t, home.Y-14, cannon.Transform.Position.Y, "it rises")
	h.moves(5, 80)
	wait()
	assert.Equal(t, home, cannon.Transform.Position)
	drag(on(cannon), api.Vec2{X: 160, Y: 90})
	h.moves(5, 80)
	assert.NotEqual(t, home, cannon.Transform.Position, "it glides")
	wait()
	assert.Equal(t, home, cannon.Transform.Position, "nothing is there but the map")

	camera, field := named(g, "Camera"), named(g, "Field")
	before := on(field)
	drag(api.Vec2{X: 160, Y: 90}, api.Vec2{X: 170, Y: 100})
	assert.Equal(t, api.Vec2{X: 310, Y: 170}, camera.Transform.Position)
	assert.Equal(t, api.Vec2{X: before.X + 10, Y: before.Y + 10}, on(field), "the map follows the pointer")

	drag(on(cannon), on(field))
	assert.Nil(t, g.Entity(cannon.ID()), "it has been played")
	assert.Equal(t, "Energy: 1 of 3", words(named(g, "Energy")))
	label, _ := scriptEntity{field, g}.Child("Name")
	assert.Equal(t, "Cannon", label.Text())
	wizard := card("Wizard")
	free := g.find(func(e *scene.Entity) bool { return e.Name == "Field" && e != field })
	drag(on(wizard), on(free))
	assert.NotNil(t, g.Entity(wizard.ID()), "it costs too much")
	wait()
	archer := card("Archer")
	drag(on(archer), on(field))
	assert.NotNil(t, g.Entity(archer.ID()), "the field is taken")

	click(named(g, "End turn"))
	assert.Nil(t, g.Entity(archer.ID()))
	assert.True(t, shown("Choice"))
	click(named(g, "End turn"))
	click(named(g, "Menu"))
	assert.False(t, shown("Pause menu"), "nothing behind the window reacts")
	click(labelled("2", "Moat"))
	assert.False(t, shown("Choice"))
	assert.NotNil(t, card("Moat"), "it is in the new hand")
	assert.Equal(t, "Energy: 3 of 3", words(named(g, "Energy")))
	count := 0
	for _, e := range g.entities() {
		if e.Name == "Card" {
			count++
		}
	}
	assert.Equal(t, 5, count)

	click(named(g, "Menu"))
	wait()
	assert.True(t, shown("Pause menu"))
	assert.Empty(t, named(g, "Pause menu").Transform.Tint, "it has faded in")
	assert.NotEqual(t, card("Moat").Transform.Position.Y, 0., "the cards stand still")
	assert.Equal(t, "assets/music.wav", g.music.File)
	click(named(g, "Resume"))
	assert.False(t, shown("Pause menu"))
	wait()
	assert.Zero(t, card("Moat").Transform.Position.Y)
	click(named(g, "Menu"))
	goblin, field := named(g, "Goblin"), named(g, "Field")
	require.NotNil(t, goblin)
	id, at := goblin.ID(), goblin.Transform.Position
	click(named(g, "Main menu"))
	h.moves(5, 5)
	assert.Nil(t, g.Entity(id))
	assert.Equal(t, "Most turns: 1", words(named(g, "Best")))
	assert.True(t, shown("Best"))

	click(named(g, "Continue"))
	h.moves(5, 80)
	require.NotNil(t, g.Entity(id), "it is the same game")
	assert.InDelta(t, at.X, g.Entity(id).Transform.Position.X, 5)
	label, _ = scriptEntity{g.Entity(field.ID()), g}.Child("Name")
	assert.Equal(t, "Cannon", label.Text())
	assert.NotNil(t, card("Moat"))
	assert.False(t, shown("Pause menu"))
	wait()
	assert.Greater(t, g.Entity(id).Transform.Position.X, at.X+10, "it walks on")
	assert.Empty(t, g.ScriptProblem())
	assert.Empty(t, logs.String())
}

// Goblins walk around the cards, so the last way cannot be closed.
func TestCardsKeepTheRoadOpen(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/cards")
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: cards.Host(), Scene: "scenes/main.toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	g.saves = &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	field := g.find(func(e *scene.Entity) bool { return e.Name == "Field" })
	tiles, ok := scriptEntity{named(g, "Map"), g}.Map()
	require.True(t, ok)
	gap := tiles.CellAt(field.Transform.Position)
	_, rows := tiles.Size()
	for y := range rows {
		if y != gap.Y && y != gap.Y-1 {
			tiles.SetTile(api.Cell{X: gap.X, Y: y}, 6)
		}
	}
	h := &hand{t: t, g: g}
	play := func(name string) *scene.Entity {
		for range 60 {
			g.step(1. / 60)
		}
		card := g.find(func(e *scene.Entity) bool {
			label, ok := scriptEntity{e, g}.Child("Name")
			return e.Name == "Card" && ok && label.Text() == name
		})
		require.NotNil(t, card)
		from := g.View(card).Mul(card.World()).Apply(api.Vec2{})
		to := g.View(field).Mul(field.World()).Apply(api.Vec2{})
		h.moves(from.X, from.Y)
		h.presses(from.X, from.Y)
		h.moves(to.X, to.Y)
		h.releases(to.X, to.Y)
		for range 3 {
			g.step(1. / 60)
		}
		return g.Entity(card.ID())
	}
	assert.NotNil(t, play("Cannon"), "it would close the only way")
	tiles.SetTile(api.Cell{X: gap.X, Y: 2}, 1)
	assert.Nil(t, play("Cannon"))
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
