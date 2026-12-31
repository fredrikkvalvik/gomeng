package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/physics2d"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
)

func init() {
	script.Register(func() script.Script { return &Bird{Flap: 270, Rest: 1.5} })
}

// Bird flies up when the player says so. Its Body does the falling.
type Bird struct {
	Action script.ActionRef // what the player does to flap once
	Flap   float64          // how fast the bird goes up after a flap, in units per second
	Rest   float64          // how long it takes from a crash to the next game, in seconds
	Next   script.SceneRef  // the scene to open after a crash
	Wings  script.SoundRef  // what a flap sounds like
	Bump   script.SoundRef  // what a crash sounds like

	state birdState
}

type birdState struct{ Flying, Down bool }

func (b *Bird) ScriptName() string { return "Bird" }

func (b *Bird) Handlers() []script.Handler {
	return []script.Handler{script.On(b.press), script.On(b.touch), script.On(b.again)}
}

func (b *Bird) press(ctx script.Context, pressed script.KeyPressed) {
	if b.state.Down || !pressed.Is(b.Action) {
		return
	}
	if !b.state.Flying {
		b.state.Flying = true
		body, _ := script.Get[physics2d.Body](ctx)
		body.Gravity = 1
		script.Set(ctx, body)
		ctx.Announce(Started{})
	}
	physics2d.SetVelocity(ctx, script.Vec2{Y: -b.Flap}) // every flap is the same
	sound.Play(ctx, b.Wings)
}

func (b *Bird) touch(ctx script.Context, touched physics2d.Touched) {
	if b.state.Down || touched.Way == (script.Vec2{}) { // it goes through a sensor, such as a gap
		return
	}
	b.state.Down = true
	body, _ := script.Get[physics2d.Body](ctx)
	body.Upright = false
	body.Spin = 200
	script.Set(ctx, body)
	sound.Play(ctx, b.Bump)
	ctx.Announce(Crashed{})
	ctx.After(b.Rest, Again{})
}

func (b *Bird) again(ctx script.Context, _ Again) { ctx.SwitchScene(b.Next) }

func (b *Bird) SaveState() ([]byte, error)  { return script.Encode(b.state) }
func (b *Bird) LoadState(data []byte) error { return script.Decode(data, &b.state) }
