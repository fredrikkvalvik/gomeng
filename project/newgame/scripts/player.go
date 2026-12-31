package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
)

func init() {
	script.Register(func() script.Script { return &Player{Speed: 200} })
}

// Player moves its entity to where the player of the game wants. The keys for that are in
// data/actions.toml.
type Player struct {
	Speed float64 // how fast it moves, in units per second
}

func (p *Player) ScriptName() string { return "Player" }

func (p *Player) Update(ctx script.Context, dt float64) {
	way := input.Direction(ctx, script.ActionLeft, script.ActionRight, script.ActionUp, script.ActionDown)
	ctx.SetPosition(ctx.Position().Add(way.Mul(p.Speed * dt)))
}
