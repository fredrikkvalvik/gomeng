package camera_test

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

type vec = script.Vec2

// view is a screen of 320 by 180 pixels, with 16 of them to a unit.
var view = script.View{Size: vec{X: 20, Y: 11.25}, Pixel: 1. / 16}

type tiles struct {
	script.Map
	size float64
}

func (m tiles) Size() (columns, rows int) { return 40, 5 }

func (m tiles) Center(at script.Cell) vec {
	return vec{X: (float64(at.X) + 0.5) * m.size, Y: (float64(at.Y) + 0.5) * m.size}
}

func TestAreaOf(t *testing.T) {
	assert.Equal(t, camera.Area{Max: vec{X: 40, Y: 5}}, camera.AreaOf(tiles{size: 1}))
	assert.Equal(t, camera.Area{Max: vec{X: 80, Y: 10}}, camera.AreaOf(tiles{size: 2}))
}

func TestKeep(t *testing.T) {
	area := camera.Area{Max: vec{X: 40, Y: 30}}
	assert.Equal(t, vec{X: 15, Y: 15}, camera.Keep(vec{X: 15, Y: 15}, view, area))
	assert.Equal(t, vec{X: 10, Y: 5.625}, camera.Keep(vec{X: -3, Y: 2}, view, area))
	assert.Equal(t, vec{X: 30, Y: 24.375}, camera.Keep(vec{X: 99, Y: 99}, view, area))
	assert.Equal(t, vec{X: 30, Y: 2.5}, camera.Keep(vec{X: 99, Y: 99}, view, camera.AreaOf(tiles{size: 1})), "a low map is in the middle")
}

func TestFollow(t *testing.T) {
	to := vec{X: 10, Y: -4}
	once := camera.Follow(vec{}, to, 3, 0.5)
	many := vec{}
	for range 50 {
		many = camera.Follow(many, to, 3, 0.01)
	}
	assert.InDelta(t, once.X, many.X, 1e-9, "it does not matter how often it is called")
	assert.InDelta(t, once.Y, many.Y, 1e-9)
	assert.InDelta(t, 7.77, once.X, 0.01)
}

func TestSnap(t *testing.T) {
	assert.Equal(t, vec{X: 3.0625, Y: 7}, camera.Snap(vec{X: 3.07, Y: 6.98}, view))
	odd := script.View{Size: vec{X: 321. / 16, Y: 181. / 16}, Pixel: 1. / 16}
	at := camera.Snap(vec{X: 3.07, Y: 6.98}, odd)
	assert.Equal(t, vec{X: 3.07}, camera.Snap(vec{X: 3.07}, script.View{Size: view.Size}), "nothing to snap to")
	corner := (at.X - odd.Size.X/2) * 16
	assert.InDelta(t, math.Round(corner), corner, 1e-9)
}
