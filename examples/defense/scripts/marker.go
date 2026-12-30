package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Marker{} })
}

// rangeImage is how far the circle in assets/range.png reaches, in units.
const rangeImage = 4

// Marker shows the cell that a card is held over, what will be there, and how far
// it reaches. It is red if the card does not fit.
type Marker struct{ Picture, Range script.EntityRef }

func (m *Marker) ScriptName() string { return "Marker" }

func (m *Marker) Handlers() []script.Handler {
	return []script.Handler{script.On(m.Show), script.On(m.Hide), script.On(m.Forget)}
}

func (m *Marker) Update(ctx script.Context, dt float64) {}

func (m *Marker) Show(ctx script.Context, marked Marked) {
	kind := towerOf(cardOf(marked.Kind).Tower)
	ctx.SetHidden(false)
	ctx.SetPosition(marked.At)
	if marked.Fits {
		ctx.SetTint(script.White())
	} else {
		ctx.SetTint(red)
	}
	if picture, ok := ctx.Entity(m.Picture); ok {
		script.Set(picture, kind.Look)
	}
	if circle, ok := ctx.Entity(m.Range); ok {
		reach := kind.reach()
		circle.SetHidden(reach == 0)
		circle.SetScale(script.Vec2{X: reach / rangeImage, Y: reach / rangeImage})
	}
}

func (m *Marker) Hide(ctx script.Context, unmarked Unmarked) { ctx.SetHidden(true) }

// Forget is for a wave that is started while a card is held.
func (m *Marker) Forget(ctx script.Context, started WaveStarted) { ctx.SetHidden(true) }
