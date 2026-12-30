package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Piles{} })
}

// Piles shows how many cards are in the draw pile and the discard pile.
type Piles struct{ Draw, Discard script.EntityRef }

func (p *Piles) ScriptName() string { return "Piles" }

func (p *Piles) Handlers() []script.Handler { return []script.Handler{script.On(p.Show)} }

func (p *Piles) Update(ctx script.Context, dt float64) {}

func (p *Piles) Show(ctx script.Context, changed PilesChanged) {
	write(ctx, p.Draw, strconv.Itoa(changed.Draw))
	write(ctx, p.Discard, strconv.Itoa(changed.Discard))
}
