package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct {
	Pause script.ActionRef // opens and closes it
	Leave script.EntityRef // the button for the main menu

	state pauseState
}

type pauseState struct{ Speed float64 } // what it was before the pause

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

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
	p.close(ctx) // or the saved game would begin with a pause
	if pressed.Entity == p.Leave {
		ctx.Announce(LeaveAsked{})
	}
}

func (p *PauseMenu) close(ctx script.Context) {
	ctx.SetSpeed(p.state.Speed)
	ctx.SetHidden(true)
}

func (p *PauseMenu) SaveState() ([]byte, error) { return script.Encode(p.state) }

func (p *PauseMenu) LoadState(data []byte) error { return script.Decode(data, &p.state) }
