package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// place is where something is, in units.
type place struct {
	Position script.Vec2
	Rotation float64
}

// walk plays a game for a while and returns where everything was on the way. The
// camera is left out, because on a small screen it stays on whole
// pixels.
func walk(t *testing.T, config engine.Config) (places []map[string]place) {
	g := gametest.Start(t, config)
	for _, keys := range [][]script.Key{
		{script.KeyRight}, {script.KeyRight, script.KeyDown}, {script.KeyDown}, {}, {script.KeyLeft}, {script.KeyUp, "D"},
	} {
		g.Hold(keys...)
		g.Wait(1)
		now := map[string]place{}
		for _, e := range g.Entities() {
			if e.Name() != "Camera" && e.Name() != "Help" && e.Name() != "Zoom" { // those two are laid out in pixels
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
	first := walk(t, config)
	require.Contains(t, first[0], "Hero")
	assert.Greater(t, first[0]["Hero"].Position.X, 8., "the hero walks")
	for _, filter := range []engine.Filter{engine.Crisp, engine.Smooth} {
		for _, small := range []bool{false, true} {
			for _, whole := range []bool{false, true} {
				look := config
				look.Filter, look.SmallScreen, look.WholeSteps = filter, small, whole
				assert.Equal(t, first, walk(t, look), "%s, small screen %v, whole steps %v", filter, small, whole)
			}
		}
	}
}

func TestTreesAreInTheWay(t *testing.T) {
	g := gametest.Start(t, config)
	trees, ok := g.Find("Trees").Map()
	require.True(t, ok)
	require.True(t, trees.In(script.Cell{X: 13, Y: 7}, "solid"))
	g.Find("Hero").SetPosition(script.Vec2{X: 13.5, Y: 5.5})
	g.Hold(script.KeyDown)
	g.Wait(1)
	assert.InDelta(t, 6.55, g.Find("Hero").Position().Y, 0.01, "behind the crown, at the trunk")
}
