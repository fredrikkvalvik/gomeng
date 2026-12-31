package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Bob{} })
}

// Bob lets something lie on the waves. It can also turn slowly, to be seen from all sides.
type Bob struct {
	Turn float64 // how fast it turns, in degrees per second
	Time float64 // how long it has moved, in seconds; another start makes it move apart from others
}

func (b *Bob) ScriptName() string { return "Bob" }

func (b *Bob) Update(ctx script.Context, dt float64) {
	b.Time += dt
	place, _ := script.Get[script.Transform3D](ctx)
	place.Position.Y = 0.05 * math.Sin(2.1*b.Time)
	place.Rotation = script.Vec3{
		X: 1.5 * math.Sin(1.7*b.Time),
		Y: script.Wrap(place.Rotation.Y+b.Turn*dt, -180, 180),
		Z: 2.5 * math.Sin(1.3*b.Time),
	}
	script.Set(ctx, place)
}
