package gametest_test

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/scripts"
)

func TestMain(m *testing.M) { gametest.Main(m) }

var host = scripts.Host()

func TestGame(t *testing.T) {
	t.Chdir("../testdata/world")
	g := gametest.Start(t, host)
	assert.Equal(t, "main", g.Scene())
	at := g.Find("First").Position()
	g.Wait(0.5)
	assert.NotEqual(t, at, g.Find("First").Position())
	assert.True(t, g.Shown("First"))
	assert.Empty(t, g.All("nobody"))
	g.Find("Second").SetHidden(true)
	assert.False(t, g.Shown("Child"), "it is in something hidden")
	assert.Equal(t, "Child", g.Name(g.Child(g.Find("Second"), "Child")))
	counter, ok := script.Find[scripts.Counter](g)
	assert.True(t, ok)
	assert.Equal(t, "Counter", g.Name(counter))

	g = gametest.Start(t, host)
	assert.Equal(t, at, g.Find("First").Position(), "it starts over")
	assert.True(t, g.Shown("Child"))
	g.SetField(g.Find("First"), "Next", "other")
	g.SetField(g.Find("First"), "Do", "switch")
	var do string
	g.Field(g.Find("First"), "Do", &do)
	assert.Equal(t, "switch", do)
	g.WaitUntil("the next scene", 1, func() bool { return g.Scene() == "other" })
	assert.Equal(t, 1., g.Speed())
	g.Find("Other").SetRotation(30)
	g.Reload()
	assert.Equal(t, "other", g.Scene(), "it goes on where it was")
	assert.Equal(t, 30., g.Find("Other").Rotation())
	assert.Empty(t, g.Music())
	assert.Empty(t, g.Sounds())
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())

	assert.Equal(t, "other", gametest.StartAt(t, host, "other").Scene())
}

func TestMouseAndMenu(t *testing.T) {
	t.Chdir("../testdata/world")
	g := gametest.StartAt(t, host, "desk")
	g.Step()
	card := g.Find("Card")
	g.Drag(g.OnScreen(card), script.Vec2{X: 90, Y: 20})
	var heard []string
	g.Field(card, "Heard", &heard)
	assert.Equal(t, "started {50 50}", heard[1])
	assert.Equal(t, "ended {90 20} over ", heard[len(heard)-1])

	first, last := g.Covers(g.Find("Go"))
	assert.Equal(t, [2]script.Vec2{{X: 135, Y: 44}, {X: 165, Y: 56}}, [2]script.Vec2{first, last})
	assert.Equal(t, "Go", g.Selected())
	card.SetLayer(3)
	assert.Equal(t, 3, card.Layer())
	g.Restart()
	assert.Equal(t, "main", g.Scene(), "from its beginning")
	assert.Empty(t, g.Selected())
	assert.Empty(t, g.Logs())
}

func TestPicture(t *testing.T) {
	t.Chdir("../testdata/world")
	picture := gametest.Start(t, host).Picture()
	assert.Equal(t, image.Rect(0, 0, 1800, 900), picture.Bounds(), "the screen of 200 by 100, enlarged")
	assert.True(t, picture.(*image.RGBA).Opaque(), "where the game shows nothing, it is black")

	square := gametest.StartWith(t, host, func(s *api.GameSettings) { s.Width = 100 }).Picture()
	assert.Equal(t, image.Rect(0, 0, 1000, 1000), square.Bounds())
	assert.Equal(t, picture.Bounds(), gametest.Start(t, host).Picture().Bounds(), "only that game had other settings")
}
