package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Tally{} })
}

// Tally shows how many enemies are beaten, in the Text of its entity.
type Tally struct{}

func (t *Tally) ScriptName() string { return "SwarmTally" }

func (t *Tally) Handlers() []script.Handler { return []script.Handler{script.On(t.Show)} }

func (t *Tally) Update(ctx script.Context, dt float64) {}

func (t *Tally) Show(ctx script.Context, changed TallyChanged) {
	ctx.SetText(strconv.Itoa(changed.Beaten))
}
