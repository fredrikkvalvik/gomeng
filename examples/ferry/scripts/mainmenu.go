package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct{ Play script.SceneRef }

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	best := 0.0
	if label, ok := ctx.Child("Best"); ok && ctx.Recall(bestTime, &best) {
		label.SetText("Best: " + clock(best) + " left")
		label.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler { return []script.Handler{script.On(m.Press)} }

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Play":
		ctx.Announce(SceneAsked{Scene: m.Play})
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}
