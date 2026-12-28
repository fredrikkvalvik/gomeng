package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine"
	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// pixelArt is the config of looks-pixel.
var pixelArt = engine.Config{Width: 320, Height: 180, UnitPixels: 16, PixelArt: true, Scripts: config.Scripts, Scene: config.Scene}

// place is where something is, in units.
type place struct {
	Position script.Vec2
	Rotation float64
}

// walk plays a game for a while and returns where everything was on the way. The
// camera is left out, because in pixel art it stays on whole pixels.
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
	smooth := walk(t, config)
	t.Chdir("../looks-pixel")
	pixels := walk(t, pixelArt)
	require.Contains(t, smooth[0], "Hero")
	assert.Greater(t, smooth[0]["Hero"].Position.X, 8., "the hero walks")
	assert.Equal(t, smooth, pixels)
}
