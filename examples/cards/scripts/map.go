package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Map{} })
}

// Half the size of the screen, in units. A tile is one unit.
const (
	halfWidth  = 10
	halfHeight = 5.625
)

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
	at := camera.Position()
	camera.SetPosition(script.Vec2{
		X: min(max(at.X-dragged.Move.X, halfWidth), float64(columns)-halfWidth),
		Y: min(max(at.Y-dragged.Move.Y, halfHeight), float64(rows)-halfHeight),
	})
}
