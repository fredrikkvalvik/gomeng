package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu, and shows the best result.
type MainMenu struct{ Game script.SceneRef }

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	var best Result
	if line, ok := ctx.Child("Best"); ok && ctx.Recall(bestResult, &best) {
		line.SetText("Best: " + best.words())
		line.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler { return []script.Handler{script.On(m.Press)} }

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play":
		ctx.SwitchScene(m.Game)
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}
