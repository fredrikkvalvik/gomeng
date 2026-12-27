package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Help{} })
}

// Help is a window that opens when somebody asks for it, and goes away when its
// button or Escape is pressed.
type Help struct{}

func (h *Help) ScriptName() string { return "ClimbHelp" }

func (h *Help) Update(ctx script.Context, dt float64) {}

func (h *Help) Handlers() []script.Handler {
	return []script.Handler{script.On(h.Open), script.On(h.Press), script.On(h.Type)}
}

func (h *Help) Open(ctx script.Context, asked HelpAsked) { open(ctx) }

func (h *Help) Press(ctx script.Context, pressed script.Pressed) { ctx.SetHidden(true) }

func (h *Help) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == script.KeyEscape {
		ctx.SetHidden(true)
	}
}
