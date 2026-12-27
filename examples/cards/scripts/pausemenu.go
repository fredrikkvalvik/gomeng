package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct{}

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Press)}
}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) {
	ctx.SetSpeed(0)
	open(ctx)
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Resume":
		ctx.SetSpeed(1)
		ctx.SetHidden(true)
	case "Main menu":
		ctx.SetSpeed(1) // or the saved game would begin with a pause
		ctx.SetHidden(true)
		ctx.SaveGame(savedRun)
		ctx.SwitchScene("menu")
	}
}
