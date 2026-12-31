package draw

import (
	"image"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Lines are straight lines, all of the same color and as wide everywhere.
type Lines struct {
	Width float64 // in pixels of the target
	quads []graphics.Quad
}

// Clear takes all lines away.
func (l *Lines) Clear() { l.quads = l.quads[:0] }

// Add adds a line between two places on a target, if any of it is in the part that seen is.
// It reaches half its width further, so that lines that meet have a corner.
func (l *Lines) Add(from, to api.Vec2, seen image.Rectangle) {
	half := l.Width / 2
	reach := half + 1
	if max(from.X, to.X)+reach < float64(seen.Min.X) || min(from.X, to.X)-reach > float64(seen.Max.X) ||
		max(from.Y, to.Y)+reach < float64(seen.Min.Y) || min(from.Y, to.Y)-reach > float64(seen.Max.Y) {
		return
	}
	along := to.Sub(from).Unit()
	if along == (api.Vec2{}) {
		along.X = 1
	}
	aside := api.Vec2{X: -along.Y, Y: along.X}
	// It shows one pixel of an image, and its edges reach a pixel of the target further, where
	// they fade out.
	length := from.Distance(to) + 2*half
	outX, outY := 1/length, 1/l.Width
	corner := func(at api.Vec2, ahead, side float64) graphics.Corner {
		x, y := 0.5+ahead*(0.5+outX), 0.5+side*(0.5+outY)
		return graphics.Corner{
			At:    at.Add(along.Mul(ahead * reach)).Add(aside.Mul(side * reach)),
			From:  api.Vec2{X: x, Y: y},
			Sides: [4]float64{x, y, 1 - x, 1 - y},
		}
	}
	l.quads = append(l.quads, graphics.Quad{corner(from, -1, -1), corner(to, 1, -1), corner(from, -1, 1), corner(to, 1, 1)})
}

// Draw draws the lines. Their color is that of a pixel of a plain image, multiplied with tint.
func (l *Lines) Draw(target *graphics.Target, plain *graphics.Image, tint graphics.Tint) {
	target.Draw(plain, l.quads, scene.NewTransform().Matrix(), tint, graphics.Kept)
}
