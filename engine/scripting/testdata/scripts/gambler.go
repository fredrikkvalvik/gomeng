package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/random"
)

// Gambler calculates with everything there is for it, and keeps its luck.
type Gambler struct {
	Shown random.Source // a field has to be saved too
	Break string        // what to do wrong

	state gamblerState
}

type gamblerState struct{ Luck random.Source }

func (g *Gambler) ScriptName() string { return "Gambler" }

func (g *Gambler) Start(ctx script.Context) {
	g.Shown = random.New(2, "shown")
	g.state.Luck = random.New(1, "deck")
	g.vectors(ctx)
	g.numbers(ctx)
}

func (g *Gambler) vectors(ctx script.Context) {
	at, to := script.Vec2{X: 1, Y: 1}, script.Vec2{X: 4, Y: 5}
	ctx.Log(fmt.Sprint("vec2 ", at.Add(to), to.Sub(at), at.Mul(3), at.Dot(to), at.Distance(to), at.Mix(to, 0.5), to.Limit(0), script.Vec2{}.Unit()))
	ctx.Log(fmt.Sprint("toward ", at.Toward(to, 2.5), at.Toward(to, 5) == to))
	ctx.Log(fmt.Sprintf("angle %.0f %.0f %.0f", script.Vec2{Y: 2}.Angle(), script.FromAngle(30).Angle(), at.Rotated(90).Angle()))
	place := script.Transform3D{Rotation: script.Vec3{Y: 180}}
	ctx.Log(fmt.Sprintf("front %.0f", place.Front().Z))
	ctx.Log(fmt.Sprint("color ", script.White().Mix(script.Color{}, 0.5)))
}

func (g *Gambler) numbers(ctx script.Context) {
	ctx.Log(fmt.Sprint("clamp ", script.Clamp(7, 0, 3), " ", script.Clamp(0.5, 0, 1), " ", script.Clamp(meters(9), 0, 2)))
	ctx.Log(fmt.Sprint("wrap ", script.Wrap(-1, 0, 3), " ", script.Wrap(370.0, 0, 360)))
	ctx.Log(fmt.Sprint("turn ", script.ShortestTurn(350, 10), " ", script.RotateToward(350, 20, 12), " ", script.Toward(1, 9, 2)))
	ctx.Log(fmt.Sprint("part ", script.Part(0, 4, 3), " ", script.Closer(5, 0)))
}

func (g *Gambler) Update(ctx script.Context, dt float64) {
	switch luck := &g.state.Luck; g.Break {
	case "pick":
		luck.Pick([]item{})
	case "weights":
		luck.PickWeighted([]int{1}, func(int) float64 { return 0 })
	case "int":
		luck.Int(0)
	default:
		weapons := []script.Ref[weapon]{"axe", "bow", "club"}
		ctx.Log(fmt.Sprint(
			g.Shown.Int(100), " ", luck.Int(100), " ", luck.Pick(weapons), " ", luck.Shuffle(weapons), " ",
			luck.PickWeighted([]item{{"fire", 3}, {"ice", 0}}, func(i item) float64 { return float64(i.Cost) }).Name,
		))
	}
}

func (g *Gambler) SaveState() ([]byte, error)  { return script.Encode(g.state) }
func (g *Gambler) LoadState(data []byte) error { return script.Decode(data, &g.state) }
