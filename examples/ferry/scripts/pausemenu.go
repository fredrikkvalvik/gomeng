package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct {
	Menu  script.SceneRef  // the main menu
	Pause script.ActionRef // opens and closes it

	Resume, Leave script.EntityRef // the buttons
}

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case ctx.Hidden() && pressed.Is(p.Pause):
		ctx.SetSpeed(0)
		open(ctx)
	case !ctx.Hidden() && (pressed.Is(p.Pause) || pressed.Is(script.ActionBack)):
		p.resume(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case p.Resume:
		p.resume(ctx)
	case p.Leave:
		p.resume(ctx) // or the curtain would stand still
		ctx.Announce(SceneAsked{Scene: p.Menu})
	}
}

func (p *PauseMenu) resume(ctx script.Context) {
	ctx.SetSpeed(1)
	ctx.SetHidden(true)
}
