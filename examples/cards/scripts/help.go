package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Help{} })
}

// Help is a window that goes away when its button is pressed.
type Help struct{}

func (h *Help) ScriptName() string { return "Help" }

func (h *Help) Update(ctx script.Context, dt float64) {}

func (h *Help) Handlers() []script.Handler { return []script.Handler{script.On(h.Press)} }

func (h *Help) Press(ctx script.Context, pressed script.Pressed) { ctx.SetHidden(true) }
