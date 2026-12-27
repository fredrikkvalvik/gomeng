package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time when the player presses Escape.
// Its entity is Realtime, or it could not fade in.
type PauseMenu struct{}

func (p *PauseMenu) ScriptName() string { return "SwarmPauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case pressed.Key != script.KeyEscape:
	case !ctx.Hidden():
		p.resume(ctx)
	case ctx.Speed() > 0: // or another window is open, which would then lose its pause
		ctx.SetSpeed(0)
		open(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Resume":
		p.resume(ctx)
	case "Start over":
		ctx.SwitchScene("main")
	case "Main menu":
		ctx.SwitchScene("menu")
	}
}

func (p *PauseMenu) resume(ctx script.Context) {
	ctx.SetSpeed(1)
	ctx.SetHidden(true)
}
