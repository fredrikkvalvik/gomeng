package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &EndTurn{} })
}

// EndTurn ends the turn when the user clicks its entity.
type EndTurn struct{}

func (e *EndTurn) ScriptName() string { return "EndTurn" }

func (e *EndTurn) Handlers() []script.Handler {
	return []script.Handler{script.On(e.Click), script.On(e.Enter), script.On(e.Leave)}
}

func (e *EndTurn) Update(ctx script.Context, dt float64) {}

func (e *EndTurn) Click(ctx script.Context, clicked script.Clicked) { ctx.Announce(TurnEnded{}) }

func (e *EndTurn) Enter(ctx script.Context, entered script.PointerEntered) {
	ctx.SetScale(script.Vec2{X: 1.08, Y: 1.08})
}

func (e *EndTurn) Leave(ctx script.Context, left script.PointerLeft) {
	ctx.SetScale(script.Vec2{X: 1, Y: 1})
}
