package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Goblin{Speed: 25, Side: -1, Bounce: 190} })
}

// Goblin walks back and forth, and turns where there is a wall or no floor. It
// hurts the hero, unless that jumps on it.
type Goblin struct {
	Speed  float64 // pixels per second
	Side   float64 // where it walks to: -1 is left and 1 is right
	Bounce float64 // how fast it throws up who jumps on it
	Beaten bool
}

func (g *Goblin) ScriptName() string { return "ClimbGoblin" }

func (g *Goblin) Handlers() []script.Handler { return []script.Handler{script.On(g.Meet)} }

func (g *Goblin) Update(ctx script.Context, dt float64) {
	ground, ok := ctx.Find("Map")
	if !ok || g.Beaten {
		return
	}
	tiles, ok := ground.Map()
	if !ok {
		return
	}
	at := ctx.Position()
	ahead := tiles.CellAt(script.Vec2{X: at.X + g.Side*(half(tiles)-2), Y: at.Y})
	below := script.Cell{X: ahead.X, Y: ahead.Y + 1}
	if isWall(tiles, ahead) || tiles.In(ahead, spikes) || !isWall(tiles, below) && !tiles.In(below, ledge) {
		g.Side = -g.Side
	}
	face(ctx, g.Side)
	at.X += g.Side * g.Speed * dt
	ctx.SetPosition(at)
}

func (g *Goblin) Meet(ctx script.Context, touched Touched) {
	if g.Beaten {
		return
	}
	if !touched.OnTop {
		ctx.Send(touched.Hero, Hurt{})
		return
	}
	g.Beaten = true
	ctx.Send(touched.Hero, Bounced{Speed: g.Bounce})
	ctx.Play("assets/stomp.wav")
	ctx.SetScale(script.Vec2{X: g.Side, Y: 0.5})
	vanish(ctx, script.Vec2{Y: 6}, 0.4)
}
