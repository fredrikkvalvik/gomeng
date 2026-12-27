package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu, and shows the best result.
type MainMenu struct{}

func (m *MainMenu) ScriptName() string { return "SwarmMainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	var best Result
	if line, ok := ctx.Child("Best"); ok && ctx.Recall(bestResult, &best) {
		line.SetText("Best: " + best.words())
		line.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Press), script.On(m.Type)}
}

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play":
		ctx.SwitchScene("main")
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}

func (m *MainMenu) Type(ctx script.Context, pressed script.KeyPressed) {
	if pressed.Key == script.KeyEnter {
		ctx.SwitchScene("main")
	}
}
