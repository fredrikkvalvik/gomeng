package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/camera"
)

func init() {
	script.Register(func() script.Script { return &Map{} })
}

// Map moves the camera when the user drags it.
type Map struct{}

func (m *Map) ScriptName() string { return "Map" }

func (m *Map) Handlers() []script.Handler { return []script.Handler{script.On(m.Pan)} }

func (m *Map) Update(ctx script.Context, dt float64) {}

// Pan moves the camera the other way, so that the map stays under the pointer.
func (m *Map) Pan(ctx script.Context, dragged script.Dragged) {
	eye, ok := ctx.Find("Camera")
	tiles, there := ctx.Map()
	if !ok || !there {
		return
	}
	at := eye.Position()
	at = script.Vec2{X: at.X - dragged.Move.X, Y: at.Y - dragged.Move.Y}
	eye.SetPosition(camera.Keep(at, ctx.View(), camera.AreaOf(tiles)))
}
