package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Trap{Touch: 9} })
}

// Trap waits for an enemy to step on it, and bursts.
type Trap struct {
	Card  string  // the name of its card
	Touch float64 // how close an enemy must come, in pixels

	burst bool
}

func (t *Trap) ScriptName() string { return "DefenseTrap" }

func (t *Trap) Handlers() []script.Handler {
	return []script.Handler{script.On(t.Become), script.On(t.Burst)}
}

func (t *Trap) Become(ctx script.Context, be BeTower) {
	t.Card = be.Card
	show(ctx, cardNamed(t.Card).Look)
}

func (t *Trap) Update(ctx script.Context, dt float64) {
	ctx.Announce(AimAsked{Who: ctx.ID(), From: ctx.Position(), Range: t.Touch})
}

func (t *Trap) Burst(ctx script.Context, aimed Aimed) {
	if t.burst {
		return
	}
	t.burst = true
	card := cardNamed(t.Card)
	ctx.Play("assets/boom.wav")
	ctx.Announce(Blast{At: ctx.Position(), Radius: card.Splash, Hit: Hit{Damage: card.Damage, Slow: card.Slow}})
	ctx.Destroy(ctx.ID())
}
