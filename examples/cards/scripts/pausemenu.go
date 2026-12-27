package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game until the player goes on.
type PauseMenu struct{}

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Press)}
}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) { ctx.SetHidden(false) }

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Resume":
		ctx.SetHidden(true)
	case "Main menu":
		ctx.SwitchScene("menu")
	}
}
