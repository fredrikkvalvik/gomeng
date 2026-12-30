package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

// Surveyor writes down what the camera shows and where a place is, and changes
// the panel of its own entity.
type Surveyor struct {
	From, To script.EntityRef `optional:"true"`
	At       script.Vec2
	Width    float64 // of the panel; -1 to leave it

	Place               script.Vec2
	Found               bool
	Center, Size, Shown script.Vec2
	Pixel               float64
}

func (s *Surveyor) ScriptName() string { return "Surveyor" }

func (s *Surveyor) Update(ctx script.Context, dt float64) {
	s.Place, s.Found = view.Convert(ctx, s.At, s.From, s.To)
	shown := view.Shown(ctx)
	s.Center, s.Size, s.Pixel = shown.Center, shown.Size, shown.Pixel
	if s.Width != -1 {
		panel, _ := script.Get[script.Panel](ctx)
		panel.Size.X = s.Width
		script.Set(ctx, panel)
	}
	if panel, ok := script.Get[script.Panel](ctx); ok {
		s.Shown = panel.Size
	}
}
