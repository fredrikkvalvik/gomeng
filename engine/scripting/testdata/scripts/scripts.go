// Package scripts holds scripts for the tests, which run them in both modes.
package scripts

import (
	"errors"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func Host() *script.Host { return script.NewHost() }

func init() {
	script.Register(func() script.Script { return &Counter{Step: 1, Tags: []string{"a"}} })
	script.Register(func() script.Script { return &Faulty{} })
	script.Register(func() script.Script { return &Plain{} })
}

// Counter uses every optional interface.
type Counter struct {
	Step   int
	Offset script.Vec2
	Tags   []string

	state counterState
}

type counterState struct {
	Total   int
	ByName  map[string]int
	History []step
}

type step struct{ At, By int }

func (c *Counter) ScriptName() string { return "Counter" }

func (c *Counter) Start(ctx script.Context) {
	c.state.ByName = map[string]int{}
	ctx.Log("started")
}

func (c *Counter) Update(ctx script.Context, dt float64) {
	c.state.Total += c.Step
	c.state.ByName["updates"]++
	c.state.History = append(c.state.History, step{c.state.Total, c.Step})
	p := ctx.Position()
	ctx.SetPosition(script.Vec2{X: p.X + float64(c.state.Total)*dt + c.Offset.X, Y: float64(len(c.state.History)*100 + c.state.ByName["updates"])})
}

func (c *Counter) SaveState() ([]byte, error)  { return script.Encode(c.state) }
func (c *Counter) LoadState(data []byte) error { return script.Decode(data, &c.state) }

// Plain has no optional methods.
type Plain struct{ Note string }

func (p *Plain) ScriptName() string                    { return "Plain" }
func (p *Plain) Update(ctx script.Context, dt float64) { ctx.Log("plain " + p.Note) }

// Faulty misbehaves in the way Mode says.
type Faulty struct{ Mode string }

func (f *Faulty) ScriptName() string { return "Faulty" }

func (f *Faulty) Update(ctx script.Context, dt float64) {
	switch f.Mode {
	case "panic":
		panic("boom")
	case "error":
		panic(errors.New("bad thing"))
	case "nil":
		var p *Plain
		ctx.Log(p.Note)
	case "index":
		var s []int
		ctx.Log(string(rune(s[len(f.Mode)])))
	case "loop":
		for {
		}
	}
}
