package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game and stops its time until the player goes on. Its
// entity is Realtime, or it could not fade in.
type PauseMenu struct{ Menu script.SceneRef } // the main menu

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Type), script.On(p.Press)}
}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) {
	ctx.SetSpeed(0)
	open(ctx)
}

// Type opens and closes the menu.
func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case ctx.Hidden() && pressed.Is("pause"):
		p.Open(ctx, PauseAsked{})
	case !ctx.Hidden() && (pressed.Is("pause") || pressed.Is("back")):
		p.close(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	p.close(ctx) // or the saved game would begin with a pause
	if pressed.Button == "Main menu" {
		ctx.SaveGame(savedRun)
		ctx.SwitchScene(p.Menu)
	}
}

func (p *PauseMenu) close(ctx script.Context) {
	ctx.SetSpeed(1)
	ctx.SetHidden(true)
}
