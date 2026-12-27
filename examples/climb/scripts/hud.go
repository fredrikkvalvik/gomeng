package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Hud{} })
}

// Hud shows how the run is going, at the top of the screen.
type Hud struct{}

func (h *Hud) ScriptName() string { return "ClimbHud" }

func (h *Hud) Handlers() []script.Handler { return []script.Handler{script.On(h.Show)} }

func (h *Hud) Start(ctx script.Context) { ctx.Announce(RunAsked{}) }

func (h *Hud) Update(ctx script.Context, dt float64) {}

func (h *Hud) Show(ctx script.Context, run RunChanged) {
	write(ctx, "Lives", fmt.Sprint(run.Lives))
	write(ctx, "Coins", fmt.Sprint(run.Coins))
	write(ctx, "Time", clock(run.Seconds))
}

// write changes the text of something that moves with an entity.
func write(ctx script.Context, name, words string) {
	if label, ok := ctx.Child(name); ok {
		label.SetText(words)
	}
}

// clock writes seconds the way a clock does.
func clock(seconds float64) string {
	return fmt.Sprintf("%d:%02d", int(seconds)/60, int(seconds)%60)
}
