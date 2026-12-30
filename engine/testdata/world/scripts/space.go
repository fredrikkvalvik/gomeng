package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/view"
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

// Explorer writes down where in the 3D world the pointer does something with it.
type Explorer struct {
	Heard []string
	Ask   string             // something to do, once
	Crate script.TemplateRef `optional:"true"`
	Enemy script.TemplateRef `optional:"true"`
}

func (e *Explorer) ScriptName() string { return "Explorer" }

func (e *Explorer) hear(what ...any) { e.Heard = append(e.Heard, fmt.Sprint(what...)) }

func (e *Explorer) Handlers() []script.Handler {
	return []script.Handler{
		script.On(e.enter), script.On(e.click), script.On(e.start), script.On(e.drag), script.On(e.end), script.On(e.drop),
	}
}

func (e *Explorer) enter(ctx script.Context, m script.PointerEntered) {
	e.hear("entered ", at(m.Position), " ", whole(m.Place))
}

func (e *Explorer) click(ctx script.Context, m script.Clicked) {
	e.hear("clicked ", at(m.Position), " ", whole(m.Place))
}

func (e *Explorer) start(ctx script.Context, m script.DragStarted) {
	e.hear("started ", whole(m.Place))
}

func (e *Explorer) drag(ctx script.Context, m script.Dragged) {
	e.hear("dragged ", whole(m.Place), " by ", at(m.Move), " over ", m.Over)
}

func (e *Explorer) end(ctx script.Context, m script.DragEnded) {
	e.hear("ended ", whole(m.Place), " over ", m.Over)
}

func (e *Explorer) drop(ctx script.Context, m script.Dropped) {
	e.hear("got ", m.Entity, " at ", whole(m.Place))
}

// whole rounds as at does.
func whole(p script.Vec3) script.Vec3 {
	flat := at(script.Vec2{X: p.X, Y: p.Y})
	return script.Vec3{X: flat.X, Y: flat.Y, Z: at(script.Vec2{X: p.Z}).X}
}

func (e *Explorer) Update(ctx script.Context, dt float64) {
	ask := e.Ask
	e.Ask = ""
	switch ask {
	case "look":
		mouse := input.Pointer(ctx)
		e.hear("mouse ", at(mouse.Position), " ", whole(mouse.Ray.At(1).Sub(mouse.Ray.From)))
		place, ok := view.OnScreen(ctx, script.Vec3{X: 1, Y: 2})
		e.hear("screen ", at(place), " ", ok)
		ray, ok := view.Ray(ctx, place)
		e.hear("ray ", whole(ray.From), " ", ok)
		for _, hit := range view.Hits(ctx, ray) {
			e.hear("hit ", hit.Entity.Ref(), " ", whole(hit.Place), " ", hit.Distance)
		}
		e.hear("down ", len(view.Hits(ctx, script.Ray{From: script.Vec3{X: 1, Y: 9}, Way: script.Vec3{Y: -5}})))
		for _, there := range view.At(ctx, mouse.Position) {
			e.hear("there ", there.Ref())
		}
		first, last := ctx.Covers3D()
		e.hear("covers ", whole(first), " ", whole(last))
	case "spawn":
		e.hear("made ", ctx.Spawn3D(e.Crate, script.Vec3{X: 1, Y: 2, Z: 3}).IsSet())
		e.hear("under ", ctx.SpawnUnder3D(ctx.Ref(), e.Crate, script.Vec3{X: 1}).IsSet())
		e.hear("wrong ", ctx.Spawn(e.Crate, script.Vec2{}), ctx.Spawn3D(e.Enemy, script.Vec3{}))
	}
}
