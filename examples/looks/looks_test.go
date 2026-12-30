package main

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/examples/looks/scripts"
)

// place is where something is, in units.
type place struct {
	Position script.Vec2
	Rotation float64
}

// walk plays a game for a while and returns where everything was on the way. The
// camera is left out, because on a small screen it stays on whole
// pixels.
func walk(t *testing.T, change func(*api.GameSettings)) (places []map[string]place) {
	g := gametest.StartWith(t, scripts.Host(), change)
	for _, keys := range [][]script.Key{
		{script.KeyRight}, {script.KeyRight, script.KeyDown}, {script.KeyDown}, {}, {script.KeyLeft}, {script.KeyUp, "D"},
	} {
		g.Hold(keys...)
		g.Wait(1)
		now := map[string]place{}
		for _, e := range g.Entities() {
			if name := e.Name(); name != "Camera" && name != "Help" && name != "Zoom" && name != "View" { // all but the first are laid out in pixels
				now[e.Name()] = place{e.Position(), e.Rotation()}
			}
		}
		places = append(places, now)
	}
	g.Click("Zoom")
	g.Wait(1)
	zoom, ok := script.Get[script.Camera](g.Find("Camera"))
	require.True(t, ok)
	assert.Equal(t, 2., zoom.Zoom)
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())
	return places
}

// What happens does not depend on what it looks like.
func TestLooksPlayAlike(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	first := walk(t, nil)
	require.Contains(t, first[0], "Hero")
	assert.Greater(t, first[0]["Hero"].Position.X, 8., "the hero walks")
	for _, filter := range []script.Filter{script.Crisp, script.Smooth} {
		for _, small := range []bool{false, true} {
			for _, whole := range []bool{false, true} {
				look := func(s *api.GameSettings) { s.Filter, s.SmallScreen, s.WholeSteps = filter, small, whole }
				assert.Equal(t, first, walk(t, look), "%s, small screen %v, whole steps %v", filter, small, whole)
			}
		}
	}
}

func TestTreesAreInTheWay(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	trees, ok := g.Find("Trees").Map()
	require.True(t, ok)
	require.True(t, trees.InGroup(script.Cell{X: 13, Y: 7}, "solid"))
	g.Find("Hero").SetPosition(script.Vec2{X: 13.5, Y: 5.5})
	g.Hold(script.KeyDown)
	g.Wait(1)
	assert.InDelta(t, 6.55, g.Find("Hero").Position().Y, 0.01, "behind the crown, at the trunk")
}

func TestTheIsometricScene(t *testing.T) {
	g := gametest.Start(t, scripts.Host())
	g.Click("View")
	g.Wait(0.1)
	hero := g.Find("Hero")
	start := hero.Position()
	g.Hold(script.KeyRight)
	g.Wait(0.25)
	at := hero.Position()
	assert.InDelta(t, start.X-at.X, at.Y-start.Y, 1e-9, "right on the screen is right and up on the grid")
	assert.Greater(t, at.X, start.X+0.5)
	assert.InDelta(t, 1, math.Hypot(at.X-start.X, at.Y-start.Y), 0.1, "as fast as in the flat scene")

	hero.SetPosition(script.Vec2{X: 6.5, Y: 6.5}) // in the ruin
	g.Hold(script.KeyUp)
	g.Wait(3)
	assert.InDelta(t, 3.25, hero.Position().X, 0.01, "the walls stop it in the corner")
	assert.InDelta(t, 3.175, hero.Position().Y, 0.01)

	g.Click("View")
	g.Wait(0.1)
	assert.Empty(t, g.Problem())
	assert.Empty(t, g.Logs())
	assert.Equal(t, "main", g.Scene())
}
