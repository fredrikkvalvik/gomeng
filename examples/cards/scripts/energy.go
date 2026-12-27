package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Energy{} })
}

// Energy shows how much energy there is, in the Text of its entity.
type Energy struct{}

func (e *Energy) ScriptName() string { return "Energy" }

func (e *Energy) Handlers() []script.Handler { return []script.Handler{script.On(e.Show)} }

func (e *Energy) Update(ctx script.Context, dt float64) {}

func (e *Energy) Show(ctx script.Context, changed EnergyChanged) {
	ctx.SetText(fmt.Sprintf("Energy: %d of %d", changed.Energy, changed.Most))
}
