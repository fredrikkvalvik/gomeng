package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &After{Seconds: 3, Scene: "main"} })
}

// After goes to a scene when some time has passed.
type After struct {
	Seconds float64
	Scene   script.SceneName
}

func (a *After) ScriptName() string { return "After" }

func (a *After) Handlers() []script.Handler { return []script.Handler{script.On(a.Leave)} }

func (a *After) Start(ctx script.Context) { ctx.After(a.Seconds, TimeIsUp{}) }

func (a *After) Update(ctx script.Context, dt float64) {}

func (a *After) Leave(ctx script.Context, up TimeIsUp) { ctx.SwitchScene(a.Scene) }
