package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &MainMenu{} })
}

// MainMenu handles the buttons of the main menu.
type MainMenu struct {
	Tune  script.Ref[Tune]
	First script.SceneRef // where a new game begins
	Sure  bool            // the player knows that a new game replaces the saved one
}

func (m *MainMenu) ScriptName() string { return "MainMenu" }

func (m *MainMenu) Start(ctx script.Context) {
	if button, ok := ctx.Child("Continue"); ok {
		button.SetDisabled(!ctx.HasGame(savedGame))
	}
	ctx.Announce(TuneAsked{Tune: m.Tune})
	open(ctx)
}

func (m *MainMenu) Update(ctx script.Context, dt float64) {}

func (m *MainMenu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Press), script.On(m.Refuse)}
}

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
		ctx.Announce(TravelAsked{Scene: m.First, Entrance: "Start"})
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
