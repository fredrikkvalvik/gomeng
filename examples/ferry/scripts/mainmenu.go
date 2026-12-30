package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/saves"
)

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct {
	Day        script.SceneRef  // what Play opens
	Play, Help script.EntityRef // the buttons
	Best       script.EntityRef // a text, hidden until there is something to say
}

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	best := 0.0
	if label, ok := ctx.Entity(m.Best); ok && saves.Recall(ctx, bestTime, &best) {
		label.SetText("Best: " + clock(best) + " left")
		label.SetHidden(false)
	}
}

func (m *MainMenu) Handlers() []script.Handler { return []script.Handler{script.On(m.Press)} }

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case m.Play:
		ctx.Announce(SceneAsked{Scene: m.Day})
	case m.Help:
		ctx.Announce(HelpAsked{})
	}
}
