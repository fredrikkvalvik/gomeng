package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Circle{Speed: 1, Radius: 40} })
}

// Circle moves its entity around the place it started, as seen from its parent.
// Everything that has the entity as its parent comes along.
type Circle struct {
	Speed  float64 // radians per second
	Radius float64 `gizmo:"radius"` // pixels, before the parent's scale

	state circleState
}

type circleState struct {
	Middle script.Vec2
	Angle  float64
}

func (c *Circle) ScriptName() string { return "Circle" }

func (c *Circle) Start(ctx script.Context) { c.state.Middle = ctx.Position() }

func (c *Circle) Update(ctx script.Context, dt float64) {
	c.state.Angle += c.Speed * dt
	ctx.SetPosition(script.Vec2{
		X: c.state.Middle.X + math.Cos(c.state.Angle)*c.Radius,
		Y: c.state.Middle.Y + math.Sin(c.state.Angle)*c.Radius,
	})
}

func (c *Circle) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Circle) LoadState(data []byte) error { return script.Decode(data, &c.state) }
