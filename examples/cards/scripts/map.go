package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Map{Width: 1280, Height: 960} })
}

// Map moves the camera when the user drags it.
type Map struct {
	Width  float64 // pixels
	Height float64
}

func (m *Map) ScriptName() string { return "Map" }

func (m *Map) Handlers() []script.Handler { return []script.Handler{script.On(m.Pan)} }

func (m *Map) Update(ctx script.Context, dt float64) {}

// Pan moves the camera the other way, so that the map stays under the pointer.
func (m *Map) Pan(ctx script.Context, dragged script.Dragged) {
	camera, ok := ctx.Find("Camera")
	if !ok {
		return
	}
	at := camera.Position()
	camera.SetPosition(script.Vec2{
		X: min(max(at.X-dragged.Move.X, 320), m.Width-320), // half a screen from the edge
		Y: min(max(at.Y-dragged.Move.Y, 240), m.Height-240),
	})
}
