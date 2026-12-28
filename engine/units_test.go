package engine

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// inUnits is a game with 16 pixels to a unit, and an entity with a component.
func inUnits(data ...any) (*game, *scene.Entity) {
	g := &game{config: Config{Width: 320, Height: 180, UnitPixels: 16}, images: images{"tile": ebiten.NewImage(16, 16)}, current: &world{scene: scene.New()}}
	e := g.current.scene.Add("Thing")
	for _, d := range data {
		e.Components = append(e.Components, &scene.Component{Data: d})
	}
	return g, e
}

func TestUnits(t *testing.T) {
	g, e := inUnits(&scene.Sprite{Image: "tile"})
	e.Transform.Position = api.Vec2{X: 2, Y: 3}
	assert.Equal(t, api.Vec2{X: 32, Y: 48}, g.View(e).Apply(api.Vec2{X: 2, Y: 3}))
	assert.Equal(t, e, g.At(api.Vec2{X: 25, Y: 41}), "the image is as large as before")
	assert.Nil(t, g.At(api.Vec2{X: 23, Y: 41}))
	assert.Nil(t, g.At(api.Vec2{X: 41, Y: 48}))

	camera := g.current.scene.Add("Camera")
	camera.Components = []*scene.Component{{Data: &scene.Camera{Zoom: 2}}}
	camera.Transform.Position = api.Vec2{X: 1, Y: 3}
	assert.Equal(t, api.Vec2{X: 192, Y: 90}, g.Look(e).Apply(api.Vec2{}), "one unit is 32 pixels of the screen")
	assert.Equal(t, e, g.At(api.Vec2{X: 207, Y: 90}))
}

func TestUnitsOfWhatIsFixed(t *testing.T) {
	g, e := inUnits(&scene.Sprite{Image: "tile"}, &scene.Fixed{})
	e.Transform.Position = api.Vec2{X: 20, Y: 30}
	assert.Equal(t, api.Vec2{X: 20, Y: 30}, g.Look(e).Apply(api.Vec2{}))
	assert.Equal(t, e, g.At(api.Vec2{X: 27, Y: 30}))
}

func TestUnitsInALayout(t *testing.T) {
	g, e := inUnits(&scene.Stack{Direction: scene.DirectionRow, Gap: 4, Align: scene.AlignCenter})
	var children []*scene.Entity
	for range 2 {
		child := g.current.scene.Add("Child")
		child.Components = []*scene.Component{{Data: &scene.Sprite{Image: "tile"}}}
		require.NoError(t, child.SetParent(e))
		children = append(children, child)
	}
	g.arrange()
	assert.Equal(t, api.Vec2{X: -10. / 16}, children[0].Transform.Position)
	assert.Equal(t, api.Vec2{X: 10. / 16}, children[1].Transform.Position)
}

func TestUnitsOfAMap(t *testing.T) {
	tiles := &scene.Tilemap{CellSize: api.Vec2{X: 16, Y: 8}, Rows: [][]int{{0, 0}, {0, 0}}}
	g, e := inUnits(tiles)
	m := scriptMap{tiles, scriptEntity{e, g}}
	assert.Equal(t, api.Vec2{X: 1.5, Y: 0.75}, m.Center(api.Cell{X: 1, Y: 1}))
	assert.Equal(t, api.Cell{X: 1, Y: 1}, m.CellAt(api.Vec2{X: 1.5, Y: 0.75}))
}

func TestUnitsCannotBeNegative(t *testing.T) {
	_, err := newGame(Config{UnitPixels: -1})
	assert.ErrorContains(t, err, "UnitPixels")
}
