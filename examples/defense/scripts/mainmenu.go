package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct {
	Game script.SceneRef
	Best script.EntityRef // the text with the record

	Continue, NewGame, Help, Quit script.EntityRef // the buttons
}

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Press), script.On(m.Refuse)}
}

func (m *MainMenu) Start(ctx script.Context) {
	if button, ok := ctx.Entity(m.Continue); ok {
		button.SetDisabled(!ctx.HasGame(savedRun))
	}
	best, won := 0, 0
	ctx.Recall(wins, &won)
	if record, ok := ctx.Entity(m.Best); ok && ctx.Recall(bestWave, &best) {
		record.SetText(fmt.Sprintf("Best: wave %d of %d   Won: %d", best, len(waves), won))
		record.SetHidden(false)
	}
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Entity {
	case m.Continue:
		ctx.LoadGame(savedRun)
	case m.NewGame:
		ctx.SwitchScene(m.Game)
	case m.Help:
		ctx.Announce(HelpAsked{})
	case m.Quit:
		ctx.Quit()
	}
}

// Refuse tells the player that the saved game cannot go on.
func (m *MainMenu) Refuse(ctx script.Context, lost script.GameNotLoaded) {
	if button, ok := ctx.Entity(m.Continue); ok {
		button.SetText("Cannot load")
		button.SetDisabled(true)
	}
}
