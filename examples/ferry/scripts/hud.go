package scripts

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Hud{Track: 88} })
}

// Hud shows how the day is going, on top of the 3D world.
type Hud struct {
	Track       float64            // how far the picture of the sun goes, in pixels
	Sun         script.EntityRef   // the picture of the sun
	Count       script.EntityRef   // the text that says how many people are home
	Hint, Words script.EntityRef   // a window with advice, and the text in it
	Hearts      []script.EntityRef // the pictures of the hearts, from the first to the last
	Goals       []script.EntityRef // for each seat, a picture of where somebody goes

	Hints int // how much of the advice has been shown
}

// hints are what a new player has to know, one after the other.
func hints() []string {
	return []string{
		"Fetch the people who wave. Slow down at their jetty.",
		"Now take them to the place that was in their bubble.",
		"Bring everybody home before the sun sets!",
	}
}

func (h *Hud) ScriptName() string { return "Hud" }

func (h *Hud) Start(ctx script.Context) { h.hint(ctx, 0) }

func (h *Hud) Handlers() []script.Handler {
	return []script.Handler{script.On(h.Day), script.On(h.Hull), script.On(h.Riders), script.On(h.Land), script.On(h.Read)}
}

func (h *Hud) Day(ctx script.Context, day DayChanged) {
	write(ctx, h.Count, fmt.Sprintf("%d of %d home", day.Landed, day.All))
	if sun, ok := ctx.Entity(h.Sun); ok {
		// It goes up and down again, as the real one does.
		sun.SetPosition(script.Vec2{
			X: math.Round(h.Track * (day.Part - 0.5)),
			Y: math.Round(5 - 11*math.Sin(math.Pi*day.Part)),
		})
	}
}

func (h *Hud) Hull(ctx script.Context, hull HullChanged) {
	for i, heart := range h.Hearts {
		full := 1
		if i < hull.Hearts {
			full = 0
		}
		frame(ctx, heart, full)
	}
}

func (h *Hud) Riders(ctx script.Context, riders RidersChanged) {
	for i, goal := range h.Goals {
		if e, ok := ctx.Entity(goal); ok {
			e.SetHidden(i >= len(riders.Trips))
		}
		if i < len(riders.Trips) {
			frame(ctx, goal, iconOf(riders.Trips[i]))
		}
	}
	if len(riders.Trips) > 0 {
		h.hint(ctx, 1)
	}
}

func (h *Hud) Land(ctx script.Context, landed Landed) { h.hint(ctx, 2) }

// hint shows one that has not been shown yet.
func (h *Hud) hint(ctx script.Context, number int) {
	label, ok := ctx.Entity(h.Hint)
	if number != h.Hints || !ok {
		return
	}
	h.Hints++
	write(ctx, h.Words, hints()[number])
	label.SetHidden(false)
	ctx.Cancel(HintDue{})
	ctx.After(6, HintDue{})
}

func (h *Hud) Read(ctx script.Context, due HintDue) {
	if label, ok := ctx.Entity(h.Hint); ok {
		label.SetHidden(true)
	}
}
