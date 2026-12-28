package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Climber moves its entity in the 3D world, and tries to do it in 2D as well.
type Climber struct {
	Step  script.Vec3
	Steps []script.Vec3
	Heard []string
}

func (c *Climber) ScriptName() string { return "Climber" }

func (c *Climber) hear(what ...any) { c.Heard = append(c.Heard, fmt.Sprint(what...)) }

func (c *Climber) Update(ctx script.Context, dt float64) {
	place, ok := script.Get[script.Transform3D](ctx)
	if !ok {
		c.hear("no place")
		return
	}
	place.Position = place.Position.Add(c.Step)
	place.TurnTo(place.Position.Add(script.Vec3{X: 1}))
	script.Set(ctx, place)
	c.Steps = append(c.Steps, place.Position)
	ctx.SetPosition(script.Vec2{X: 5})
	ctx.SetScale(script.Vec2{X: 5})
	ctx.SetRotation(5)
}
