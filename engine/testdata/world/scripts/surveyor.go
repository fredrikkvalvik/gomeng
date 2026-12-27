package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Surveyor writes down what the camera shows and where a place is, and changes
// the panel and the music of its own entity.
type Surveyor struct {
	From, To string // IDs
	At       script.Vec2
	Width    float64 // of the panel; -1 to leave it
	Tune     string  // empty to leave it

	Place               script.Vec2
	Found               bool
	Center, Size, Shown script.Vec2
	Pixel               float64
}

func (s *Surveyor) ScriptName() string { return "Surveyor" }

func (s *Surveyor) Update(ctx script.Context, dt float64) {
	s.Place, s.Found = ctx.Convert(s.At, s.From, s.To)
	view := ctx.View()
	s.Center, s.Size, s.Pixel = view.Center, view.Size, view.Pixel
	if s.Width != -1 {
		panel := ctx.Panel()
		panel.Size.X = s.Width
		ctx.SetPanel(panel)
	}
	s.Shown = ctx.Panel().Size
	if s.Tune != "" {
		music := ctx.Music()
		music.File = s.Tune
		ctx.SetMusic(music)
	}
}
