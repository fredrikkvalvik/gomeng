package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Goblin{Speed: 1.9} })
}

// Goblin walks to the end of the road.
type Goblin struct {
	Speed float64 // units per second

	state goblinState
}

type goblinState struct {
	Way  []script.Vec2 // the places it still has to go to
	Gone bool          // it has arrived
}

func (g *Goblin) ScriptName() string { return "Goblin" }

func (g *Goblin) Handlers() []script.Handler {
	return []script.Handler{script.On(g.Follow), script.On(g.LookAgain)}
}

func (g *Goblin) Start(ctx script.Context) { g.LookAgain(ctx, RoadChanged{}) }

// LookAgain asks for the way from where the goblin is now.
func (g *Goblin) LookAgain(ctx script.Context, changed RoadChanged) {
	ctx.Announce(WayAsked{Goblin: ctx.ID(), From: ctx.Position()})
}

func (g *Goblin) Follow(ctx script.Context, found WayFound) { g.state.Way = found.Way }

func (g *Goblin) Update(ctx script.Context, dt float64) {
	if g.state.Gone || len(g.state.Way) == 0 {
		return
	}
	at, to := ctx.Position(), g.state.Way[0]
	left, step := math.Hypot(to.X-at.X, to.Y-at.Y), g.Speed*dt
	if left > step {
		ctx.SetPosition(script.MixVec2(at, to, step/left))
		return
	}
	ctx.SetPosition(to)
	g.state.Way = g.state.Way[1:]
	if len(g.state.Way) == 0 {
		g.leave(ctx)
	}
}

func (g *Goblin) leave(ctx script.Context) {
	g.state.Gone = true
	clear := script.Color{R: 1, G: 1, B: 1}
	ctx.Animate("fade", 0.5, script.Linear, func(ctx script.Context, t float64) {
		ctx.SetTint(script.MixColor(script.White(), clear, t))
		if t == 1 {
			ctx.Destroy(ctx.ID())
		}
	})
}

func (g *Goblin) SaveState() ([]byte, error) { return script.Encode(g.state) }

func (g *Goblin) LoadState(data []byte) error { return script.Decode(data, &g.state) }
