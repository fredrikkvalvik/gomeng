package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Feeler writes down everything the pointer does with it.
type Feeler struct{ Heard []string }

func (f *Feeler) ScriptName() string { return "Feeler" }

func (f *Feeler) Update(ctx script.Context, dt float64) {}

func (f *Feeler) Handlers() []script.Handler {
	return []script.Handler{
		script.On(f.enter), script.On(f.leave), script.On(f.click),
		script.On(f.start), script.On(f.drag), script.On(f.end), script.On(f.drop),
	}
}

func (f *Feeler) hear(what string, details ...any) {
	f.Heard = append(f.Heard, what+fmt.Sprint(details...))
}

func (f *Feeler) enter(ctx script.Context, e script.PointerEntered) {
	f.hear("entered ", at(e.Position))
}
func (f *Feeler) leave(ctx script.Context, e script.PointerLeft) { f.hear("left") }
func (f *Feeler) click(ctx script.Context, e script.Clicked)     { f.hear("clicked ", at(e.Position)) }
func (f *Feeler) start(ctx script.Context, e script.DragStarted) { f.hear("started ", at(e.Position)) }
func (f *Feeler) drag(ctx script.Context, e script.Dragged) {
	f.hear("dragged ", at(e.Position), " by ", at(e.Move), " over ", e.Over)
}
func (f *Feeler) end(ctx script.Context, e script.DragEnded) {
	f.hear("ended ", at(e.Position), " over ", e.Over)
}
func (f *Feeler) drop(ctx script.Context, e script.Dropped) {
	f.hear("got ", e.Entity, " at ", at(e.Position))
}

// at rounds, because turned entities have positions like 27.999999999999996.
func at(p script.Vec2) script.Vec2 {
	return script.Vec2{X: math.Round(p.X*1000) / 1000, Y: math.Round(p.Y*1000) / 1000}
}

// Button counts its clicks. It cannot be dragged.
type Button struct{ Clicks int }

func (b *Button) ScriptName() string { return "Button" }

func (b *Button) Update(ctx script.Context, dt float64) {}

func (b *Button) Handlers() []script.Handler { return []script.Handler{script.On(b.click)} }

func (b *Button) click(ctx script.Context, e script.Clicked) { b.Clicks++ }

// Menu writes down which buttons were pressed and selected.
type Menu struct {
	Heard    []string
	Selected []string
	Choose   script.EntityRef `optional:"true"` // a button to select, once

	Once  script.EntityRef `optional:"true"` // a button that turns itself off and on
	Close script.EntityRef `optional:"true"` // one that hides the menu
}

func (m *Menu) ScriptName() string { return "Menu" }

func (m *Menu) Update(ctx script.Context, dt float64) {
	if m.Choose.IsSet() {
		ctx.SelectButton(m.Choose)
		m.Choose = script.EntityRef{}
	}
}

func (m *Menu) Handlers() []script.Handler {
	return []script.Handler{script.On(m.press), script.On(m.see)}
}

func (m *Menu) see(ctx script.Context, e script.Selected) {
	m.Selected = append(m.Selected, e.Entity.String())
}

func (m *Menu) press(ctx script.Context, e script.Pressed) {
	m.Heard = append(m.Heard, e.Entity.String())
	button, ok := ctx.Entity(e.Entity)
	if !ok {
		return
	}
	switch e.Entity {
	case m.Once:
		button.SetDisabled(!button.Disabled())
	case m.Close:
		ctx.SetHidden(!ctx.Hidden())
	}
}
