package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Bar{} })
}

// Bar handles the buttons at the top of the screen.
type Bar struct{}

func (b *Bar) ScriptName() string { return "Bar" }

func (b *Bar) Update(ctx script.Context, dt float64) {}

func (b *Bar) Handlers() []script.Handler { return []script.Handler{script.On(b.Press)} }

func (b *Bar) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Menu":
		ctx.Announce(PauseAsked{})
	case "End turn":
		ctx.Announce(TurnEnded{})
	}
}
