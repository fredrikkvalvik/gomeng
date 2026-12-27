package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Ping and Pong look the same on purpose: only their type tells them apart.
type Ping struct{ From string }

type Pong struct{ From string }

// Unheard has no handler anywhere.
type Unheard struct{}

// Talker sends the messages that Say names, and logs what it gets.
type Talker struct {
	Say string
	To  string // the ID of an entity
}

func (t *Talker) ScriptName() string { return "Talker" }

func (t *Talker) Handlers() []script.Handler {
	return []script.Handler{script.On(t.OnPing), script.On(t.OnPong), script.On(t.OnClick), script.On(t.OnDrop)}
}

func (t *Talker) Update(ctx script.Context, dt float64) {
	switch t.Say {
	case "forever":
		ctx.Send(ctx.ID(), Pong{From: ctx.ID()})
	case "ping":
		ctx.Send(t.To, Ping{From: ctx.ID()})
	case "ping all":
		ctx.Announce(Ping{From: ctx.ID()})
	case "unheard":
		ctx.Send(t.To, Unheard{})
		ctx.Announce(Unheard{})
	}
	ctx.Log("updated")
}

func (t *Talker) OnPing(ctx script.Context, ping Ping) {
	if t.Say == "panic" {
		panic("no pings")
	}
	ctx.Log("ping from " + ping.From)
	ctx.Send(ping.From, Pong{From: ctx.ID()})
}

func (t *Talker) OnPong(ctx script.Context, pong Pong) {
	ctx.Log(fmt.Sprintf("pong from %s", pong.From))
	if t.Say == "forever" {
		ctx.Send(ctx.ID(), pong)
	}
}

func (t *Talker) OnClick(ctx script.Context, click script.Clicked) {
	ctx.Log(fmt.Sprintf("clicked at %v", click.Position))
}

func (t *Talker) OnDrop(ctx script.Context, drop script.Dropped) { ctx.Log("got " + drop.Entity) }
