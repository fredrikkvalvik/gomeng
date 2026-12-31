package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Tower{} })
}

// lookAgain is how many seconds a tower waits if nobody is in range.
const lookAgain = 0.1

// Tower is what a card builds. It shoots at the first enemy in range, or just
// stands there if it is a wall.
type Tower struct {
	Kind script.Ref[TowerKind] `optional:"true"` // the game sets this when it puts the tower on the map
	Shot script.SoundRef       // what a shot sounds like

	state towerState
}

type towerState struct{ Wait float64 } // seconds until it can shoot

func (t *Tower) ScriptName() string { return "Tower" }

func (t *Tower) Handlers() []script.Handler {
	return []script.Handler{script.On(t.Become), script.On(t.Shoot)}
}

// Start is for a tower that a scene begins with.
func (t *Tower) Start(ctx script.Context) {
	if t.Kind.IsSet() {
		t.Become(ctx, BeTower{Kind: t.Kind})
	}
}

func (t *Tower) Become(ctx script.Context, be BeTower) {
	t.Kind = be.Kind
	script.Set(ctx, towerOf(t.Kind).Look)
}

func (t *Tower) Update(ctx script.Context, dt float64) {
	if t.state.Wait -= dt; t.state.Wait > 0 {
		return
	}
	t.state.Wait = lookAgain
	if kind := towerOf(t.Kind); kind.Does == shoots {
		ctx.Announce(AimAsked{Who: ctx.Ref(), From: ctx.Position(), Range: kind.Range})
	}
}

func (t *Tower) Shoot(ctx script.Context, aimed Aimed) {
	horde, ok := script.Find[Horde](ctx) // on the map
	if !ok {
		return
	}
	kind := towerOf(t.Kind)
	t.state.Wait = kind.Pause
	sound.Play(ctx, t.Shot)
	shot := ctx.SpawnUnder(horde.Ref(), kind.Projectile, ctx.Position())
	ctx.Send(shot, Fly{Kind: t.Kind, Enemy: aimed.Enemy})
}

func (t *Tower) SaveState() ([]byte, error) { return script.Encode(t.state) }

func (t *Tower) LoadState(data []byte) error { return script.Decode(data, &t.state) }
