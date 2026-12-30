package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
)

// Typist writes down which keys are pressed, and counts how often it sees Left
// held. It also looks for others.
type Typist struct {
	Heard []string
	Held  int
	Wrong bool
	Look  bool
	Found []script.EntityRef // all with a Feeler, the one with it, the first with an Area, and the Counter
}

func (y *Typist) ScriptName() string { return "Typist" }

func (y *Typist) Handlers() []script.Handler { return []script.Handler{script.On(y.Hear)} }

func (y *Typist) Hear(ctx script.Context, pressed script.KeyPressed) {
	y.Heard = append(y.Heard, string(pressed.Key))
	if pressed.Key == script.KeyEscape {
		ctx.SetSpeed(1 - ctx.Speed())
	}
}

func (y *Typist) Update(ctx script.Context, dt float64) {
	if input.KeyHeld(ctx, script.KeyLeft) {
		y.Held++
	}
	if y.Wrong {
		input.KeyHeld(ctx, "Left")
	}
	if !y.Look {
		return
	}
	found := []script.EntityRef{}
	for e, feeler := range script.All[Feeler](ctx) {
		if feeler != nil {
			panic("a script can reach into another one")
		}
		found = append(found, e.Ref())
	}
	if first, ok := script.Find[Feeler](ctx); ok {
		found = append(found, first.Ref())
	}
	for e, area := range script.All[script.Area](ctx) {
		if area.Size.X == 20 {
			found = append(found, e.Ref())
			break
		}
	}
	if _, ok := script.Find[Climber](ctx); ok {
		panic("there is no Climber")
	}
	if counter, ok := script.Find[Counter](ctx); ok {
		found = append(found, counter.Ref())
	}
	y.Found = found
}
