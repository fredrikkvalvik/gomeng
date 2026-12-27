package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Purse{PerRow: 20, Gap: 24} })
}

// Purse shows the gold as rows of coins, from where it is to the right and up.
type Purse struct {
	PerRow int
	Gap    float64 // pixels from one coin to the next
	Shown  int     // coins so far
}

func (p *Purse) ScriptName() string { return "Purse" }

func (p *Purse) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Show)}
}

func (p *Purse) Start(ctx script.Context) { ctx.Announce(GoldAsked{}) }

func (p *Purse) Update(ctx script.Context, dt float64) {}

func (p *Purse) Show(ctx script.Context, changed GoldChanged) {
	corner := ctx.Position()
	for p.Shown < changed.Gold {
		column, row := p.Shown%p.PerRow, p.Shown/p.PerRow
		ctx.Spawn("coin", script.Vec2{X: corner.X + float64(column)*p.Gap, Y: corner.Y - float64(row)*p.Gap})
		p.Shown++
	}
}
