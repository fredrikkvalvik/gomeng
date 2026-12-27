package engine

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestAt(t *testing.T) {
	g := &game{current: &world{scene: scene.New()}, images: images{"wide.png": ebiten.NewImage(40, 20)}}
	add := func(name string, x float64, parent *scene.Entity) *scene.Entity {
		e := g.current.scene.Add(name)
		e.Transform.Position.X = x
		e.Components = []*scene.Component{{Type: "Sprite", Data: &scene.Sprite{Image: "wide.png"}}}
		if parent != nil {
			require.NoError(t, e.SetParent(parent))
		}
		return e
	}
	below := add("Below", 100, nil)
	above := add("Above", 130, nil)
	turned := add("Turned", 300, nil)
	turned.Transform.Rotation = 90
	child := add("Child", 100, turned) // 100 to the right is now 100 down
	add("Flat", 500, nil).Transform.Scale.X = 0
	g.current.scene.Add("Empty").Transform.Position.X = 700
	add("Not chosen yet", 800, nil).Components[0].Data = &scene.Sprite{}

	for _, test := range []struct {
		x, y float64
		want *scene.Entity
	}{
		{85, 0, below},
		{115, 0, above}, // both are here
		{100, 11, nil},
		{300, 15, turned},
		{315, 0, nil},
		{300, 115, child},
		{500, 0, nil},
		{700, 0, nil},
		{800, 0, nil},
	} {
		assert.Same(t, test.want, g.At(api.Vec2{X: test.x, Y: test.y}), "at %v, %v", test.x, test.y)
	}
	assert.Equal(t, []scene.Rect{{Min: api.Vec2{X: -20, Y: -10}, Max: api.Vec2{X: 20, Y: 10}}}, g.Areas(below))
}
