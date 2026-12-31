package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Trap{Touch: 0.55} })
}

// Trap waits for an enemy to step on it, and bursts.
type Trap struct {
	Kind  script.Ref[TowerKind] `optional:"true"` // the game sets this when it puts the trap on the map
	Touch float64               `gizmo:"radius"`  // how close an enemy must come, in units
	Boom  script.SoundRef       // what it sounds like when it bursts

	burst bool
}

func (t *Trap) ScriptName() string { return "Trap" }

func (t *Trap) Handlers() []script.Handler {
	return []script.Handler{script.On(t.Become), script.On(t.Burst)}
}

// Start is for a trap that a scene begins with.
func (t *Trap) Start(ctx script.Context) {
	if t.Kind.IsSet() {
		t.Become(ctx, BeTower{Kind: t.Kind})
	}
}

func (t *Trap) Become(ctx script.Context, be BeTower) {
	t.Kind = be.Kind
	script.Set(ctx, towerOf(t.Kind).Look)
}

func (t *Trap) Update(ctx script.Context, dt float64) {
	ctx.Announce(AimAsked{Who: ctx.Ref(), From: ctx.Position(), Range: t.Touch})
}

func (t *Trap) Burst(ctx script.Context, aimed Aimed) {
	if t.burst {
		return
	}
	t.burst = true
	kind := towerOf(t.Kind)
	sound.Play(ctx, t.Boom)
	ctx.Announce(Blast{At: ctx.Position(), Radius: kind.Splash, Effect: kind.Effect, Hit: Hit{Damage: kind.Damage, Slow: kind.Slow}})
	ctx.Destroy(ctx.Ref())
}
