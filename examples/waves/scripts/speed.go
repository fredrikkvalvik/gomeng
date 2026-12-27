package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Speed{Fast: 2} })
}

// Speed is a button that lets the game go faster, and back to normal. The Text
// of its entity says how fast it goes.
type Speed struct{ Fast float64 }

func (s *Speed) ScriptName() string { return "Speed" }

func (s *Speed) Handlers() []script.Handler { return []script.Handler{script.On(s.Press)} }

func (s *Speed) Update(ctx script.Context, dt float64) {}

func (s *Speed) Press(ctx script.Context, pressed script.Pressed) {
	if ctx.Speed() == 1 {
		ctx.SetSpeed(s.Fast)
	} else {
		ctx.SetSpeed(1)
	}
	ctx.SetText(fmt.Sprintf("Speed: %v", ctx.Speed()))
}
