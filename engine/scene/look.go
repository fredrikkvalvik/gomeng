package scene

import (
	"image"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Look is the part of the game's screen that a picture for the editor shows. It can go
// beyond the screen, and the 3D world goes on there too.
type Look struct {
	Middle api.Vec2 // the place on the game's screen in the middle of the picture
	Scale  float64  // how many pixels of the picture there are for each of the game's screen
}

// LookAt returns the look that shows an area on the game's screen, with some space around
// it, in a picture of a size.
func LookAt(area Rect, size image.Point) Look {
	const share = 0.85 // of the picture that the area takes
	w, h := max(area.Max.X-area.Min.X, 1), max(area.Max.Y-area.Min.Y, 1)
	return Look{
		Middle: api.Vec2{X: (area.Min.X + area.Max.X) / 2, Y: (area.Min.Y + area.Max.Y) / 2},
		Scale:  share * min(float64(size.X)/w, float64(size.Y)/h),
	}
}

// LookAll returns how a preview looks at what it began with: at the 3D world if there is
// something in it, and else at the area of the game's screen. The sizes are those of the
// screen and of the picture. If whole is set, nothing 2D is enlarged by less than a whole
// number.
func (e Extent) LookAll(screen, size image.Point, whole bool) (Look, *Eye) {
	if e.World != nil {
		eye := Eye{Turn: 30, Tilt: 25}.Seeing(*e.World)
		look := WholeScreen(screen, size, false)
		// The eye sees all from the top to the bottom of the screen, and as much to the sides.
		look.Scale = float64(min(size.X, size.Y)) / float64(screen.Y)
		return look, &eye
	}
	look := LookAt(e.Screen, size)
	if whole && look.Scale > 1 {
		look.Scale = math.Floor(look.Scale)
	}
	return look, nil
}

// Extent is how far a scene goes, without what is hidden.
type Extent struct {
	Screen Rect // the game's screen, with everything that is 2D
	World  *Box // everything in the 3D world; nil if there is nothing
}

// WholeScreen returns the look that shows all of a screen as large as fits in a space, in
// pixels. If whole is set, it is enlarged by a whole number.
func WholeScreen(screen, space image.Point, whole bool) Look {
	scale := min(float64(space.X)/float64(screen.X), float64(space.Y)/float64(screen.Y))
	if whole && scale > 1 {
		scale = math.Floor(scale)
	}
	return Look{Middle: api.Vec2{X: float64(screen.X) / 2, Y: float64(screen.Y) / 2}, Scale: scale}
}

// Corner returns the place on the game's screen in the corner of a picture of a size. It
// is a whole number of the picture's pixels from the corner of the screen, so that pixel
// art stays sharp.
func (l Look) Corner(size image.Point) api.Vec2 {
	corner := func(middle float64, side int) float64 { return math.Round(middle*l.Scale-float64(side)/2) / l.Scale }
	return api.Vec2{X: corner(l.Middle.X, size.X), Y: corner(l.Middle.Y, size.Y)}
}
