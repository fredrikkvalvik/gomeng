package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct {
	Pause script.ActionRef // what the player does to open and close this menu
	Leave script.EntityRef // the button for the main menu
	Menu  script.SceneRef  // the main menu

	state pauseState
}

type pauseState struct{ Speed float64 } // what it was before the pause

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) {
	p.state.Speed = ctx.Speed()
	ctx.SetSpeed(0)
	open(ctx)
}

// Type opens and closes the menu.
func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case ctx.Hidden() && pressed.Is(p.Pause):
		p.Open(ctx, PauseAsked{})
	case !ctx.Hidden() && (pressed.Is(p.Pause) || pressed.Is(script.ActionBack)):
		p.close(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	p.close(ctx)
	if pressed.Entity == p.Leave {
		ctx.SwitchScene(p.Menu)
	}
}

func (p *PauseMenu) close(ctx script.Context) {
	ctx.SetSpeed(p.state.Speed)
	ctx.SetHidden(true)
}

func (p *PauseMenu) SaveState() ([]byte, error) { return script.Encode(p.state) }

func (p *PauseMenu) LoadState(data []byte) error { return script.Decode(data, &p.state) }
