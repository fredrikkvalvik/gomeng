package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/testdata/world/breeze"
)

// Kite lets the wind carry itself, or something else.
type Kite struct {
	Way   script.Vec2      // in a second
	Pulls script.EntityRef `optional:"true"` // what is carried instead
	Moves int              // how often the wind has moved it
	Far   float64
	Blown float64 // seconds, as the wind says
	Load  float64 // how much heavier its Sail gets in every update
}

func (k *Kite) ScriptName() string { return "Kite" }

func (k *Kite) Handlers() []script.Handler { return []script.Handler{script.On(k.move)} }

func (k *Kite) Start(ctx script.Context) {
	if other, ok := ctx.Entity(k.Pulls); ok {
		breeze.Carry(other, k.Way)
		return
	}
	breeze.Carry(ctx, k.Way)
}

func (k *Kite) move(ctx script.Context, m breeze.Moved) {
	k.Moves++
	k.Far += m.Distance
}

func (k *Kite) Update(ctx script.Context, dt float64) {
	k.Blown = breeze.Blown(ctx)
	if breeze.Blown(ctx.Game()) != k.Blown {
		panic("the wind of the game is another one")
	}
	if sail, ok := script.Get[breeze.Sail](ctx); ok {
		k.Far = sail.Far
		sail.Weight += k.Load
		script.Set(ctx, sail)
	}
}
