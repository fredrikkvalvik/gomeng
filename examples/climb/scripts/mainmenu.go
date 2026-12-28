package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct{}

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	if button, ok := ctx.Child("Continue"); ok {
		button.SetDisabled(!ctx.HasGame(savedRun))
	}
	best := 0.0
	if label, ok := ctx.Child("Best"); ok && ctx.Recall(bestTime, &best) {
		label.SetText("Best time: " + clock(best))
		label.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Press), script.On(m.Refuse)}
}

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Continue":
		ctx.LoadGame(savedRun)
	case "Play":
		ctx.Announce(RunBegun{})
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}

// Refuse tells the player that the saved game cannot go on.
func (m *MainMenu) Refuse(ctx script.Context, lost script.GameNotLoaded) {
	if button, ok := ctx.Child("Continue"); ok {
		button.SetText("Cannot load")
		button.SetDisabled(true)
	}
}
