package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/collision"
)

func init() {
	script.Register(func() script.Script {
		return &Foe{Kind: "slime", Speed: 1.6, Chase: 2.8, Range: 1.5, Sight: 3.75}
	})
}

// caught is how close a foe comes to the hero before the fight begins.
const caught = 0.75

// Foe walks up and down on the map until it sees the hero. Its ID is a fact in
// the story when it has been beaten.
type Foe struct {
	Kind  string  // in foes.go
	Speed float64 // units per second; 0 to stand still
	Chase float64 // the speed when it sees the hero
	Range float64 // how far it walks to each side
	Sight float64 // how far it sees

	state foeState
}

type foeState struct {
	Home  script.Vec2
	Back  bool // it walks to the left
	Dazed bool // the hero has just fled from it
}

func (f *Foe) ScriptName() string { return "Foe" }

func (f *Foe) Handlers() []script.Handler {
	return []script.Handler{script.On(f.Follow), script.On(f.Daze), script.On(f.Wake)}
}

func (f *Foe) Start(ctx script.Context) {
	f.state.Home = ctx.Position()
	stand(ctx, ctx.Position())
	ctx.Announce(StoryAsked{From: ctx.ID()})
}

func (f *Foe) Follow(ctx script.Context, changed StoryChanged) {
	if changed.Tale.Knows(ctx.ID()) {
		ctx.Destroy(ctx.ID())
	}
}

func (f *Foe) Daze(ctx script.Context, escaped Escaped) {
	f.state.Dazed = true
	ctx.SetTint(script.Color{R: 1, G: 1, B: 1, A: 0.5})
	ctx.After(3, Awake{})
}

func (f *Foe) Wake(ctx script.Context, awake Awake) {
	f.state.Dazed = false
	ctx.SetTint(script.White())
}

func (f *Foe) Update(ctx script.Context, dt float64) {
	hero, there := ctx.Find(heroName)
	place, ok := ctx.Find(mapName)
	if !there || !ok || f.state.Dazed {
		return
	}
	tiles, ok := place.Map()
	if !ok {
		return
	}
	at, to := ctx.Position(), hero.Position()
	away := math.Hypot(to.X-at.X, to.Y-at.Y)
	switch {
	case away < caught:
		ctx.Announce(FightAsked{Foe: ctx.ID(), Kind: f.Kind})
	case away < f.Sight:
		step := min(f.Chase*dt/away, 1)
		f.move(ctx, tiles, script.Vec2{X: (to.X - at.X) * step, Y: (to.Y - at.Y) * step})
	default:
		f.stroll(ctx, tiles, dt)
	}
}

func (f *Foe) stroll(ctx script.Context, tiles script.Map, dt float64) {
	step := f.Speed * dt
	if f.state.Back {
		step = -step
	}
	at := ctx.Position()
	if off := at.X + step - f.state.Home.X; off > f.Range {
		f.state.Back = true
	} else if off < -f.Range {
		f.state.Back = false
	} else if hit := f.move(ctx, tiles, script.Vec2{X: step}); hit.Left || hit.Right {
		f.state.Back = !f.state.Back
	}
}

// move goes as far as the ground allows.
func (f *Foe) move(ctx script.Context, tiles script.Map, by script.Vec2) collision.Hit {
	hit := collision.Move(ground(tiles), feet, ctx.Position(), by)
	stand(ctx, hit.Position)
	return hit
}

func (f *Foe) SaveState() ([]byte, error) { return script.Encode(f.state) }

func (f *Foe) LoadState(data []byte) error { return script.Decode(data, &f.state) }
