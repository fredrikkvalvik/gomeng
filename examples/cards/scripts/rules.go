package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Rules{Most: 3} })
}

// mostTurns is the name of a stored number.
const mostTurns = "most-turns"

// Rules owns the energy, and decides if a card can be played. Nothing else can
// change the energy.
type Rules struct {
	Most   int // the energy at the start of a turn
	Energy int
	Turn   int
}

func (r *Rules) ScriptName() string { return "Rules" }

func (r *Rules) Handlers() []script.Handler {
	return []script.Handler{script.On(r.Play), script.On(r.Pay), script.On(r.NextTurn)}
}

func (r *Rules) Start(ctx script.Context) { r.set(ctx, r.Most) }

func (r *Rules) Update(ctx script.Context, dt float64) {}

// NextTurn also remembers the most turns there have ever been. That is not part
// of a saved game, so a new game does not forget it.
func (r *Rules) NextTurn(ctx script.Context, ended TurnEnded) {
	r.set(ctx, r.Most)
	r.Turn++
	most := 0
	ctx.Recall(mostTurns, &most)
	if r.Turn > most {
		ctx.Store(mostTurns, r.Turn)
	}
}

func (r *Rules) Play(ctx script.Context, asked PlayAsked) {
	if asked.Cost > r.Energy {
		return
	}
	ctx.Announce(BuildAsked{Card: asked}) // Built follows if there is room
}

func (r *Rules) Pay(ctx script.Context, built Built) {
	r.set(ctx, r.Energy-built.Card.Cost)
	ctx.Send(built.Card.Card, Played{Name: built.Card.Name})
	ctx.Send(built.Card.Field, Played{Name: built.Card.Name})
}

func (r *Rules) set(ctx script.Context, energy int) {
	r.Energy = energy
	ctx.Announce(EnergyChanged{Energy: r.Energy, Most: r.Most})
}
