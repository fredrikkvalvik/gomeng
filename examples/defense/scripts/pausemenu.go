package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct{ state pauseState }

type pauseState struct {
	Speed float64 // what it was before the pause
	Over  bool    // the run has ended, and there is nothing to pause
}

func (p *PauseMenu) ScriptName() string { return "DefensePauseMenu" }

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Type), script.On(p.Press), script.On(p.End)}
}

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) {
	p.state.Speed = ctx.Speed()
	ctx.SetSpeed(0)
	open(ctx)
}

// Type opens and closes the menu with Escape.
func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key != script.KeyEscape || p.state.Over {
		return
	}
	if ctx.Hidden() {
		p.Open(ctx, PauseAsked{})
	} else {
		p.close(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	p.close(ctx) // or the saved game would begin with a pause
	if pressed.Button == "Main menu" {
		ctx.Announce(LeaveAsked{})
	}
}

func (p *PauseMenu) End(ctx script.Context, ended RunEnded) { p.state.Over = true }

func (p *PauseMenu) close(ctx script.Context) {
	ctx.SetSpeed(p.state.Speed)
	ctx.SetHidden(true)
}

func (p *PauseMenu) SaveState() ([]byte, error) { return script.Encode(p.state) }

func (p *PauseMenu) LoadState(data []byte) error { return script.Decode(data, &p.state) }
