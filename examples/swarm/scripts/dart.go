package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Dart{Radius: 0.16, Seconds: 4} })
}

// Dart is what enemies shoot. It flies straight on and hurts the hero.
type Dart struct {
	Radius  float64 `gizmo:"radius"` // units
	Seconds float64 // how long it flies

	state dartState
}

type dartState struct{ Flight Flight }

func (d *Dart) ScriptName() string { return "Dart" }

func (d *Dart) Handlers() []script.Handler {
	return []script.Handler{script.On(d.Begin), script.On(d.Vanish)}
}

func (d *Dart) Begin(ctx script.Context, flight Flight) { d.state.Flight = flight }

func (d *Dart) Update(ctx script.Context, dt float64) {
	hero, ok := ctx.Find("Hero")
	if d.Seconds -= dt; d.Seconds <= 0 || !ok {
		ctx.Destroy(ctx.ID())
		return
	}
	at, to := ctx.Position(), hero.Position()
	at = script.Vec2{X: at.X + d.state.Flight.Speed.X*dt, Y: at.Y + d.state.Flight.Speed.Y*dt}
	ctx.SetPosition(at)
	if math.Hypot(to.X-at.X, to.Y-at.Y) < d.Radius+heroRadius {
		ctx.Send(hero.ID(), Hurt{Damage: d.state.Flight.Damage})
		ctx.Destroy(ctx.ID())
	}
}

// Vanish removes it when the boss is beaten, so that nobody dies after winning.
func (d *Dart) Vanish(ctx script.Context, beaten BossBeaten) { ctx.Destroy(ctx.ID()) }

func (d *Dart) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Dart) LoadState(data []byte) error { return script.Decode(data, &d.state) }
