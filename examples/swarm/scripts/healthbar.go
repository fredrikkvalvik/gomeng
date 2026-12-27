package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &HealthBar{Width: 60} })
}

// HealthBar shows how much health the hero has.
type HealthBar struct{ Width float64 } // of the full bar, in pixels

func (h *HealthBar) ScriptName() string { return "SwarmHealthBar" }

func (h *HealthBar) Handlers() []script.Handler { return []script.Handler{script.On(h.Show)} }

func (h *HealthBar) Update(ctx script.Context, dt float64) {}

func (h *HealthBar) Show(ctx script.Context, changed HealthChanged) {
	fill(ctx, changed.Health/changed.Most, h.Width)
}
