package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// Card writes down everything the pointer does with it.
type Card struct{ Heard []string }

func (c *Card) ScriptName() string { return "Card" }

func (c *Card) Update(ctx script.Context, dt float64) {}

func (c *Card) Handlers() []script.Handler {
	return []script.Handler{
		script.On(c.enter), script.On(c.leave), script.On(c.click),
		script.On(c.start), script.On(c.drag), script.On(c.end), script.On(c.drop),
	}
}

func (c *Card) hear(what string, details ...any) {
	c.Heard = append(c.Heard, what+fmt.Sprint(details...))
}

func (c *Card) enter(ctx script.Context, e script.PointerEntered) { c.hear("entered ", at(e.Position)) }
func (c *Card) leave(ctx script.Context, e script.PointerLeft)    { c.hear("left") }
func (c *Card) click(ctx script.Context, e script.Clicked)        { c.hear("clicked ", at(e.Position)) }
func (c *Card) start(ctx script.Context, e script.DragStarted)    { c.hear("started ", at(e.Position)) }
func (c *Card) drag(ctx script.Context, e script.Dragged) {
	c.hear("dragged ", at(e.Position), " by ", at(e.Move), " over ", e.Over)
}
func (c *Card) end(ctx script.Context, e script.DragEnded) {
	c.hear("ended ", at(e.Position), " over ", e.Over)
}
func (c *Card) drop(ctx script.Context, e script.Dropped) {
	c.hear("got ", e.Entity, " at ", at(e.Position))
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
