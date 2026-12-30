// Package scripts holds scripts for the engine's tests.
package scripts

import (
	"strings"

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
	script.Register(func() script.Script { return &Keeper{} })
	script.Register(func() script.Script { return &Typist{} })
	script.Register(func() script.Script { return &Actor{} })
	script.Register(func() script.Script { return &Walker{} })
	script.Register(func() script.Script { return &Climber{} })
	script.Register(func() script.Script { return &Explorer{} })
	script.Register(func() script.Script { return &Surveyor{} })
	script.Register(func() script.Script { return &Switch{} })
	script.Register(func() script.Script { return &Line{} })
	script.Register(func() script.Script { return &Looker{} })
	script.Register(func() script.Script { return &Band{} })
	script.Register(func() script.Script { return &Painter{} })
	script.Register(func() script.Script { return &Tile{} })
	script.Register(func() script.Script { return &Matcher{} })
}

// Greeting is sent to new entities.
type Greeting struct{ From string }

// Born is announced by new entities.
type Born struct{ Entity script.EntityRef }

// Doer does what Do says in its first update.
type Doer struct {
	Do      string             // a verb, and for some of them what it is about
	Made    script.TemplateRef // what to spawn
	Next    script.SceneRef    // where to go
	Gone    script.EntityRef   // nobody
	Heard   string             // who greeted it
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
	verb, what, _ := strings.Cut(d.Do, " ")
	switch verb {
	case "spawn":
		made := ctx.Spawn(d.Made, script.Vec2{X: 10, Y: 20})
		if _, there := ctx.Entity(made); there {
			panic("the entity is there too soon")
		}
		ctx.Send(made, Greeting{From: ctx.Name()})
	case "destroy":
		e, ok := ctx.Find(what)
		if !ok {
			panic("there is no " + what)
		}
		ctx.Destroy(e.Ref())
		e.SetPosition(script.Vec2{X: -1})
		ctx.Send(e.Ref(), Greeting{From: ctx.Name()})
	case "adopt":
		second, _ := ctx.Find("Second")
		ctx.SpawnUnder(second.Ref(), d.Made, script.Vec2{X: 10, Y: 20})
	case "orphan":
		ctx.SpawnUnder(d.Gone, d.Made, script.Vec2{})
	case "dress":
		e, _ := ctx.Find(what)
		e.SetRotation(e.Rotation() + 90)
		e.SetScale(script.Vec2{X: e.Scale().X * 2, Y: e.Scale().Y * 3})
		e.SetLayer(e.Layer() + 4)
		label, ok := e.Child("Label")
		if !ok {
			panic("no label")
		}
		label.SetText(label.Text() + "!")
		if _, ok := label.Child("Label"); ok {
			panic("nothing is its own child")
		}
		e.SetText("nowhere to go")
	case "switch":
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

func (c *Counter) Update(ctx script.Context, dt float64) {}
