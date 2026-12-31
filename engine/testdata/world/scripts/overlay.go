package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Ranger shows how far it reaches.
type Ranger struct {
	Reach   float64
	Does    string // something that an overlay cannot do
	Whom    script.EntityRef
	Started bool
}

func (r *Ranger) ScriptName() string { return "Ranger" }

func (r *Ranger) Handlers() []script.Handler { return []script.Handler{script.On(r.hear)} }

func (r *Ranger) hear(ctx script.Context, m Greeting) {}

func (r *Ranger) Start(ctx script.Context) { r.Started = true }

func (r *Ranger) Overlay(ctx script.Context, lines script.Lines) {
	at := ctx.Position()
	lines.Color(script.Color{R: 1, A: 1})
	lines.Circle(at, r.Reach)
	switch r.Does {
	case "move":
		ctx.SetPosition(script.Vec2{})
	case "spawn":
		ctx.Spawn(script.TemplateRef{}, script.Vec2{})
	case "send":
		ctx.Announce(Greeting{})
	case "after":
		ctx.After(1, Greeting{})
	case "other":
		if other, ok := ctx.Entity(r.Whom); ok && lines.About(other) {
			lines.Path(other.Position(), at)
		}
	}
	lines.Color(script.Color{G: 1, A: 1})
	lines.Path(at, at.Add(script.Vec2{X: r.Reach}))
}
