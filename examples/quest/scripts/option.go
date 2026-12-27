package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Option{} })
}

// Option is on every button of a Menu, and tells it when the mouse is there.
type Option struct{}

func (o *Option) ScriptName() string { return "QuestOption" }

func (o *Option) Handlers() []script.Handler { return []script.Handler{script.On(o.Point)} }

func (o *Option) Update(ctx script.Context, dt float64) {}

func (o *Option) Point(ctx script.Context, entered script.PointerEntered) {
	ctx.Announce(OptionPointed{Option: ctx.ID()})
}
