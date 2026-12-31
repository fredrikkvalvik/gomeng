// Package scripts holds the scripts for the tests of particles.
package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/particles"
)

// Host returns the scripts of the game.
func Host() *script.Host { return script.NewHost(particles.New()) }

func init() {
	script.Register(func() script.Script { return &Rocket{} })
	script.Register(func() script.Script { return &Boss{Speed: 1} })
}

// Rocket goes off when it is Lit, and is gone.
type Rocket struct {
	Boom particles.EffectRef
	Lit  bool
}

func (r *Rocket) ScriptName() string { return "Rocket" }

func (r *Rocket) Update(ctx script.Context, dt float64) {
	if r.Lit {
		particles.Play(ctx, r.Boom)
		ctx.Destroy(ctx.Ref())
	}
}

// Boss does what its fields say, also in a pause.
type Boss struct {
	Speed float64          // of the game
	Gone  script.EntityRef `optional:"true"` // to destroy
	Next  script.SceneRef  `optional:"true"` // to go to
}

func (b *Boss) ScriptName() string { return "Boss" }

func (b *Boss) Update(ctx script.Context, dt float64) {
	ctx.SetSpeed(b.Speed)
	if b.Gone.IsSet() {
		ctx.Destroy(b.Gone)
	}
	if b.Next.IsSet() {
		ctx.SwitchScene(b.Next)
	}
}
