package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &View{} })
}

// View is a button that goes to another scene.
type View struct{ Scene script.SceneName }

func (v *View) ScriptName() string { return "LooksView" }

func (v *View) Handlers() []script.Handler { return []script.Handler{script.On(v.Press)} }

func (v *View) Update(ctx script.Context, dt float64) {}

func (v *View) Press(ctx script.Context, pressed script.Pressed) { ctx.SwitchScene(v.Scene) }
