// Package scripts holds scripts for the engine's tests.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

func Host() *script.Host { return script.NewHost(breeze.New(breeze.Settings{Strength: 2})) }

func init() {
	script.Register(func() script.Script { return &Kite{} })
	script.Register(func() script.Script { return &Doer{} })
	script.Register(func() script.Script { return &Counter{} })
	script.Register(func() script.Script { return &Feeler{} })
	script.Register(func() script.Script { return &Button{} })
	script.Register(func() script.Script { return &Menu{} })
	script.Register(func() script.Script { return &Clock{} })
	script.Register(func() script.Script { return &Typist{} })
	script.Register(func() script.Script { return &Actor{} })
	script.Register(func() script.Script { return &Walker{} })
	script.Register(func() script.Script { return &Climber{} })
	script.Register(func() script.Script { return &Explorer{} })
	script.Register(func() script.Script { return &Surveyor{} })
	script.Register(func() script.Script { return &Switch{} })
	script.Register(func() script.Script { return &Line{} })
	script.Register(func() script.Script { return &Looker{} })
	script.Register(func() script.Script { return &Painter{} })
	script.Register(func() script.Script { return &Tile{} })
	script.Register(func() script.Script { return &Mason{} })
	script.Register(func() script.Script { return &BoardView{} })
	script.Register(func() script.Script { return &Patch{} })
	script.Register(func() script.Script { return &Matcher{} })
	script.Register(func() script.Script { return &Ranger{} })
}

// Greeting is sent to new entities.
type Greeting struct{ From script.EntityRef }

// Born is announced by new entities.
type Born struct{ Entity script.EntityRef }

// Doer does what Do says in its first update.
type Doer struct {
	Do      string
	Made    script.TemplateRef `optional:"true"` // what to spawn
	Next    script.SceneRef    `optional:"true"` // where to go
	Whom    script.EntityRef   `optional:"true"` // who to do it to
	Label   script.EntityRef   `optional:"true"`
	Heard   script.EntityRef   `optional:"true"` // who greeted it
	Started bool

	done bool
}

func (d *Doer) ScriptName() string { return "Doer" }

func (d *Doer) Handlers() []script.Handler { return []script.Handler{script.On(d.Greet)} }

func (d *Doer) Greet(ctx script.Context, g Greeting) {
	if d.Started {
		d.Heard = g.From
	}
}

func (d *Doer) Start(ctx script.Context) {
	d.Started = true
	ctx.Announce(Born{Entity: ctx.Ref()})
}

func (d *Doer) Update(ctx script.Context, dt float64) {
	at := ctx.Position()
	ctx.SetPosition(script.Vec2{X: at.X + 1, Y: at.Y})
	if d.done {
		return
	}
	d.done = true
	switch d.Do {
	case "spawn":
		made := ctx.Spawn(d.Made, script.Vec2{X: 10, Y: 20})
		if _, there := ctx.Entity(made); there {
			panic("the entity is there too soon")
		}
		ctx.Send(made, Greeting{From: ctx.Ref()})
	case "destroy":
		e, _ := ctx.Entity(d.Whom)
		ctx.Destroy(d.Whom)
		e.SetPosition(script.Vec2{X: -1})
		ctx.Send(d.Whom, Greeting{From: ctx.Ref()})
	case "adopt":
		ctx.SpawnUnder(d.Whom, d.Made, script.Vec2{X: 10, Y: 20})
	case "dress":
		e, _ := ctx.Entity(d.Whom)
		e.SetRotation(e.Rotation() + 90)
		e.SetScale(script.Vec2{X: e.Scale().X * 2, Y: e.Scale().Y * 3})
		e.SetLayer(e.Layer() + 4)
		label, _ := ctx.Entity(d.Label)
		label.SetText(label.Text() + "!")
		e.SetText("nowhere to go")
	case "switch":
		ctx.SwitchScene(d.Next)
	case "send": // so late that it waits when the scene changes
		breeze.WhenBlown(ctx, func() {
			ctx.Send(ctx.Ref(), Greeting{From: ctx.Ref()})
			ctx.Send(d.Whom, Born{Entity: ctx.Ref()})
		})
		ctx.SwitchScene(d.Next)
	case "announce": // as late
		breeze.WhenBlown(ctx, func() {
			ctx.Announce(Greeting{From: ctx.Ref()})
			ctx.Announce(Born{Entity: ctx.Ref()})
		})
		ctx.SwitchScene(d.Next)
	case "quit":
		ctx.Quit()
	}
}

func (d *Doer) SaveState() ([]byte, error)  { return script.Encode(d.done) }
func (d *Doer) LoadState(data []byte) error { return script.Decode(data, &d.done) }

// Counter counts the entities that are born.
type Counter struct{ Births int }

func (c *Counter) ScriptName() string { return "Counter" }

func (c *Counter) Handlers() []script.Handler { return []script.Handler{script.On(c.Count)} }

func (c *Counter) Count(ctx script.Context, born Born) { c.Births++ }
