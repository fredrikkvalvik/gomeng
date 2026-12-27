package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Bank{} })
}

// Bank owns the player's gold. It is in the global scene, so the gold stays when
// the scene switches. Nothing else can change it.
type Bank struct{ Gold int }

func (b *Bank) ScriptName() string { return "Bank" }

func (b *Bank) Handlers() []script.Handler {
	return []script.Handler{script.On(b.TakeReward), script.On(b.Tell)}
}

func (b *Bank) Update(ctx script.Context, dt float64) {}

func (b *Bank) TakeReward(ctx script.Context, died EnemyDied) {
	b.Gold += died.Reward
	ctx.Announce(GoldChanged{Gold: b.Gold})
}

func (b *Bank) Tell(ctx script.Context, asked GoldAsked) {
	ctx.Announce(GoldChanged{Gold: b.Gold})
}
