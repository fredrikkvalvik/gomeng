package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/saves"
)

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct {
	Game script.SceneRef  // the scene that NewGame opens
	Best script.EntityRef // the text with the record

	NewGame, Help, Quit script.EntityRef // the buttons
}

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Press)}
}

func (m *MainMenu) Start(ctx script.Context) {
	best, won := 0, 0
	saves.Recall(ctx, wins, &won)
	if record, ok := ctx.Entity(m.Best); ok && saves.Recall(ctx, bestWave, &best) {
		record.SetText(fmt.Sprintf("Best: wave %d of %d   Won: %d", best, len(waves), won))
		record.SetHidden(false)
	}
}

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case m.NewGame:
		ctx.SwitchScene(m.Game)
	case m.Help:
		ctx.Announce(HelpAsked{})
	case m.Quit:
		ctx.Quit()
	}
}
