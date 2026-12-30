package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Hard{} })
}

// Hard is on what breaks the boat, so that the boat finds it.
type Hard struct{}

func (h *Hard) ScriptName() string { return "Hard" }

func (h *Hard) Update(ctx script.Context, dt float64) {}
