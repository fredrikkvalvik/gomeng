package graphics

import (
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Sheet keeps what is drawn on it instead of showing it, so that it can be put on a plane
// in a World.
type Sheet struct{ Drawings []Drawing }

// Drawing is what one Draw does.
type Drawing struct {
	Image    *Image
	Quads    []Quad
	Place    scene.Matrix
	Tint     Tint
	Blending Blending
}

// endless is larger than anything that is drawn.
const endless = 1 << 30

// Target returns a target to draw on the sheet, which has no sides. Only Draw works there.
func (s *Sheet) Target() *Target {
	return &Target{part: image.Rect(-endless, -endless, endless, endless), sheet: s}
}
