package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Purse{} })
}

// Purse shows the gold in the Text of its entity.
type Purse struct{}

func (p *Purse) ScriptName() string { return "Purse" }

func (p *Purse) Handlers() []script.Handler { return []script.Handler{script.On(p.Show)} }

func (p *Purse) Start(ctx script.Context) { ctx.Announce(GoldAsked{}) }

func (p *Purse) Update(ctx script.Context, dt float64) {}

func (p *Purse) Show(ctx script.Context, changed GoldChanged) {
	ctx.SetText(fmt.Sprintf("Gold: %d", changed.Gold))
}
