package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Rules{Most: 3} })
}

// Rules owns the energy, and decides if a card can be played. Nothing else can
// change the energy.
type Rules struct {
	Most   int // the energy at the start of a turn
	Energy int
}

func (r *Rules) ScriptName() string { return "Rules" }

func (r *Rules) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Play), script.On(r.NextTurn)}
}

func (r *Rules) Start(ctx script.Context) { r.set(ctx, r.Most) }

func (r *Rules) Update(ctx script.Context, dt float64) {}

func (r *Rules) NextTurn(ctx script.Context, ended TurnEnded) { r.set(ctx, r.Most) }

func (r *Rules) Play(ctx script.Context, asked PlayAsked) {
	if asked.Cost > r.Energy {
		return
	}
	r.set(ctx, r.Energy-asked.Cost)
	ctx.Send(asked.Card, Played{Name: asked.Name})
	ctx.Send(asked.Field, Played{Name: asked.Name})
}

func (r *Rules) set(ctx script.Context, energy int) {
	r.Energy = energy
	ctx.Announce(EnergyChanged{Energy: r.Energy, Most: r.Most})
}
