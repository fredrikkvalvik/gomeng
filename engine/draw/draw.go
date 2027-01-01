// Package draw draws images made of pieces: a sprite is one piece, a tile map has one for
// each tile, and a panel has nine.
package draw

import (
	"image"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Style is how the pixels of an image become those of the target.
type Style int

const (
	// Crisp keeps them, and blends only over one pixel of the target where two meet.
	// So they look the same at every place, size and angle.
	Crisp Style = iota
	// Smooth blends them, for detailed pictures.
	Smooth
	// Pixels copies them and moves the drawing to a whole pixel of the target, for
	// a target with the size of the pixels of the art.
	Pixels
)

// OfPlain returns the style for a plain color with a border in a game of this style.
// Its image is tiny, and blending that would blur the border.
func (s Style) OfPlain() Style {
	if s == Smooth {
		return Crisp
	}
	return s
}

// Piece is a part of an image and where it goes.
type Piece struct {
	Picture image.Rectangle // the picture that the piece belongs to; the image may have others next to it
	From    image.Rectangle // the part of the picture that is drawn
	To      scene.Rect      // where it goes, before it is placed
	Joined  Sides           // where the picture goes on in another piece
}

// Sides are sides of a rectangle.
type Sides struct{ Left, Top, Right, Bottom bool }

// Whole returns the only piece of an image, with its corner at the origin.
func Whole(img *graphics.Image) []Piece {
	all := img.Bounds()
	to := scene.Rect{Max: api.Vec2{X: float64(all.Dx()), Y: float64(all.Dy())}}
	return []Piece{{Picture: all, From: all, To: to}}
}

// Image draws pieces of img with their origin at that of place, and their colors
// multiplied with tint.
func Image(target *graphics.Target, img *graphics.Image, place scene.Matrix, tint graphics.Tint, style Style, pieces ...Piece) {
	if style == Pixels {
		place = Snap(place)
	}
	Snapped(target, img, place, tint, style, pieces...)
}

// Snapped is Image for something with more than one image, which must move together: in
// the style Pixels, place is from Snap.
func Snapped(target *graphics.Target, img *graphics.Image, place scene.Matrix, tint graphics.Tint, style Style, pieces ...Piece) {
	area := math.Abs(place.A*place.D - place.B*place.C)
	if area == 0 {
		return // it is flat
	}
	// The edges of a picture reach a pixel further, where they fade out.
	out := api.Vec2{X: math.Hypot(place.C, place.D) / area, Y: math.Hypot(place.A, place.B) / area}
	blending := graphics.Kept
	switch style {
	case Smooth:
		blending = graphics.Mixed
	case Pixels:
		blending, out = graphics.Copied, api.Vec2{}
	case Crisp: // as it is
	}
	quads := make([]graphics.Quad, 0, len(pieces))
	for _, p := range pieces {
		if p.From.Empty() || !p.Picture.In(img.Bounds()) || p.To.Max.X <= p.To.Min.X || p.To.Max.Y <= p.To.Min.Y {
			continue
		}
		quads = append(quads, quad(p, out))
	}
	target.Draw(img, quads, place, tint, blending)
}

// Snap moves what is drawn to a whole pixel, so that its own pixels fall on
// those of the target.
func Snap(place scene.Matrix) scene.Matrix {
	place.X, place.Y = Round(place.X), Round(place.Y)
	return place
}

// Round returns the closest whole pixel, always the same way for halves.
func Round(at float64) float64 { return math.Floor(at + 0.5) }

// quad returns the corners of a piece. Where the edge of its picture is not joined, they
// are a bit further out.
func quad(p Piece, out api.Vec2) graphics.Quad {
	from, picture := p.From, p.Picture
	scaleX := float64(from.Dx()) / (p.To.Max.X - p.To.Min.X)
	scaleY := float64(from.Dy()) / (p.To.Max.Y - p.To.Min.Y)
	reach := func(edge, joined bool, out float64) float64 {
		if edge && !joined {
			return out
		}
		return 0
	}
	left := -reach(from.Min.X == picture.Min.X, p.Joined.Left, out.X)
	right := reach(from.Max.X == picture.Max.X, p.Joined.Right, out.X)
	top := -reach(from.Min.Y == picture.Min.Y, p.Joined.Top, out.Y)
	bottom := reach(from.Max.Y == picture.Max.Y, p.Joined.Bottom, out.Y)

	side := func(distance float64, joined bool) float64 {
		if joined {
			distance += graphics.Joined
		}
		return distance
	}
	corner := func(toX float64, fromX int, moreX, toY float64, fromY int, moreY float64) graphics.Corner {
		at := api.Vec2{X: float64(fromX) + moreX*scaleX, Y: float64(fromY) + moreY*scaleY}
		return graphics.Corner{
			At:   api.Vec2{X: toX + moreX, Y: toY + moreY},
			From: at,
			Sides: [4]float64{
				side(at.X-float64(picture.Min.X), p.Joined.Left), side(at.Y-float64(picture.Min.Y), p.Joined.Top),
				side(float64(picture.Max.X)-at.X, p.Joined.Right), side(float64(picture.Max.Y)-at.Y, p.Joined.Bottom),
			},
		}
	}
	return graphics.Quad{
		corner(p.To.Min.X, from.Min.X, left, p.To.Min.Y, from.Min.Y, top),
		corner(p.To.Max.X, from.Max.X, right, p.To.Min.Y, from.Min.Y, top),
		corner(p.To.Min.X, from.Min.X, left, p.To.Max.Y, from.Max.Y, bottom),
		corner(p.To.Max.X, from.Max.X, right, p.To.Max.Y, from.Max.Y, bottom),
	}
}
