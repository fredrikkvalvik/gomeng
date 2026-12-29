package scene

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestWholeScreen(t *testing.T) {
	screen := image.Pt(320, 180)
	assert.Equal(t, Look{Middle: api.Vec2{X: 160, Y: 90}, Scale: 3.125}, WholeScreen(screen, image.Pt(1000, 900), false))
	assert.Equal(t, 3.0, WholeScreen(screen, image.Pt(1000, 900), true).Scale)
	assert.Equal(t, 0.5, WholeScreen(screen, image.Pt(160, 900), true).Scale, "or nothing would fit")
}

func TestCorner(t *testing.T) {
	l := Look{Middle: api.Vec2{X: 160, Y: 90}, Scale: 3}
	corner := l.Corner(image.Pt(1001, 540))
	assert.Equal(t, 0.0, corner.Y)
	assert.InDelta(t, -21, 3*corner.X, 1e-9, "a whole pixel, and not 20.5")
}

func TestLookAt(t *testing.T) {
	area := Rect{Min: api.Vec2{X: 100, Y: 20}, Max: api.Vec2{X: 200, Y: 40}}
	assert.Equal(t, Look{Middle: api.Vec2{X: 150, Y: 30}, Scale: 0.85 * 5}, LookAt(area, image.Pt(500, 500)))
}
