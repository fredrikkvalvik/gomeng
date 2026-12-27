package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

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
	camera, ok := ctx.Find("Camera")
	tiles, there := ctx.Map()
	if !ok || !there {
		return
	}
	columns, rows := tiles.Size()
	first, beyond := tiles.Center(script.Cell{}), tiles.Center(script.Cell{X: columns, Y: rows})
	width, height := beyond.X-first.X, beyond.Y-first.Y
	at := camera.Position()
	camera.SetPosition(script.Vec2{
		X: min(max(at.X-dragged.Move.X, 160), width-160), // half a screen from the edge
		Y: min(max(at.Y-dragged.Move.Y, 90), height-90),
	})
}
