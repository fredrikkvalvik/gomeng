package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &After{Seconds: 3, Scene: "main"} })
}

// After goes to a scene when some time has passed.
type After struct {
	Seconds float64
	Scene   string
}

func (a *After) ScriptName() string { return "After" }

func (a *After) Update(ctx script.Context, dt float64) {
	a.Seconds -= dt
	if a.Seconds <= 0 {
		ctx.SwitchScene(a.Scene)
	}
}
