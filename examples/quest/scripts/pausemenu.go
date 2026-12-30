package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &PauseMenu{} })
}

// PauseMenu covers the game until the player goes on.
type PauseMenu struct{ Menu script.SceneRef } // the main menu

func (p *PauseMenu) ScriptName() string { return "PauseMenu" }

func (p *PauseMenu) Update(ctx script.Context, dt float64) {}

func (p *PauseMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(p.Open), script.On(p.Press), script.On(p.Type)}
}

func (p *PauseMenu) Open(ctx script.Context, asked PauseAsked) {
	p.showSound(ctx)
	open(ctx)
}

func (p *PauseMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	if goesBack(ctx, pressed) {
		shut(ctx)
	}
}

func (p *PauseMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Resume":
		shut(ctx)
	case "Save":
		shut(ctx) // or the saved game would begin with this menu
		ctx.Announce(SaveAsked{})
	case "How to play":
		ctx.Announce(HelpAsked{})
	case "Sound":
		if sounds, _ := ctx.Volume(); sounds > 0 {
			ctx.SetVolume(0, 0)
		} else {
			ctx.SetVolume(1, 1)
		}
		p.showSound(ctx)
	case "Main menu":
		shut(ctx)
		ctx.SaveGame(savedGame)
		ctx.SwitchScene(p.Menu)
	}
}

func (p *PauseMenu) showSound(ctx script.Context) {
	if sounds, _ := ctx.Volume(); sounds > 0 {
		write(ctx, "Sound", "Sound: on")
	} else {
		write(ctx, "Sound", "Sound: off")
	}
}
