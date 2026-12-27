package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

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
	most := 0
	if best, ok := ctx.Child("Best"); ok && ctx.Recall(mostTurns, &most) {
		best.SetText(fmt.Sprintf("Most turns: %d", most))
		best.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler { return []script.Handler{script.On(m.Press)} }

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Continue":
		ctx.LoadGame(savedRun)
	case "Play":
		ctx.SwitchScene("main")
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}
