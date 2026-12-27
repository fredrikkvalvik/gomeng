package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Status{} })
}

// Status shows how the hero is, and has the buttons at the top of the screen. It
// is only there in scenes with a hero.
type Status struct{}

func (s *Status) ScriptName() string { return "QuestStatus" }

func (s *Status) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Follow), script.On(s.Press)}
}

func (s *Status) Update(ctx script.Context, dt float64) {
	if _, there := ctx.Find(heroName); there == ctx.Hidden() {
		ctx.SetHidden(!there)
	}
}

func (s *Status) Follow(ctx script.Context, changed StoryChanged) {
	tale := changed.Tale
	write(ctx, "Level", fmt.Sprintf("Level %d   %d/%d", tale.Level, tale.Health, tale.MostHealth()))
	if bar, ok := ctx.Child("Health"); ok {
		ctx.Send(bar.ID(), Filled{Part: float64(tale.Health) / float64(tale.MostHealth())})
	}
}

func (s *Status) Press(ctx script.Context, pressed script.Pressed) {
	switch pressed.Button {
	case "Bag":
		ctx.Announce(BagAsked{})
	case "Menu":
		ctx.Announce(PauseAsked{})
	}
}
