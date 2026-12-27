package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct {
	Sure bool // the player knows that a new game replaces the saved one
}

func (m *MainMenu) ScriptName() string { return "QuestMainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	if button, ok := ctx.Child("Continue"); ok {
		button.SetDisabled(!ctx.HasGame(savedGame))
	}
	ctx.Announce(TuneAsked{Name: "village"})
	open(ctx)
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler { return []script.Handler{script.On(m.Press)} }

func (m *MainMenu) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Continue":
		ctx.LoadGame(savedGame)
	case "New game":
		if ctx.HasGame(savedGame) && !m.Sure {
			m.Sure = true
			write(ctx, "New game", "Replace old game?")
			return
		}
		ctx.Announce(StoryBegan{})
		ctx.Announce(TravelAsked{Scene: "village", Entrance: "Start"})
	case "How to play":
		ctx.Announce(HelpAsked{})
	}
}
