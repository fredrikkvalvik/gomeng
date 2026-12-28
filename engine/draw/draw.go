// Package draw draws images made of pieces: a sprite is one piece, a tile map has one for
// each tile, and a panel has nine.
package draw

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Style is how the pixels of an image become those of the target.
type Style int

const (
	// Smooth blends them, for detailed pictures.
	Smooth Style = iota
	// Sharp keeps them, for plain colors.
	Sharp
	// Pixels keeps them and moves the drawing to a whole pixel of the target, for
	// pixel art.
	Pixels
)

// OfPlain returns the style for a plain color with a border in a game of this style.
// Its image is tiny, and blending that would blur the border.
func (s Style) OfPlain() Style {
	if s == Smooth {
		return Sharp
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
func Whole(img *ebiten.Image) []Piece {
	all := img.Bounds()
	to := scene.Rect{}
	to.Max.X, to.Max.Y = float64(all.Dx()), float64(all.Dy())
	return []Piece{{Picture: all, From: all, To: to}}
}

// Image draws pieces of img with their origin at that of place, and their colors
// multiplied with tint.
func Image(target, img *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale, style Style, pieces ...Piece) {
	switch style {
	case Smooth:
		smooth(target, img, place, tint, pieces)
	case Pixels:
		Snap(&place)
		sharp(target, img, place, tint, pieces)
	default:
		sharp(target, img, place, tint, pieces)
	}
}

// Snap moves what is drawn to a whole pixel, so that its own pixels fall on
// those of the target.
func Snap(place *ebiten.GeoM) {
	x, y := place.Element(0, 2), place.Element(1, 2)
	place.Translate(Round(x)-x, Round(y)-y)
}

// Round returns the closest whole pixel, always the same way for halves.
func Round(at float64) float64 { return math.Floor(at + 0.5) }

func sharp(target, img *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale, pieces []Piece) {
	parts := map[image.Rectangle]*ebiten.Image{img.Bounds(): img}
	for _, p := range pieces {
		if p.From.Empty() {
			continue
		}
		if parts[p.From] == nil {
			parts[p.From] = img.SubImage(p.From).(*ebiten.Image)
		}
		var op ebiten.DrawImageOptions
		op.GeoM.Scale((p.To.Max.X-p.To.Min.X)/float64(p.From.Dx()), (p.To.Max.Y-p.To.Min.Y)/float64(p.From.Dy()))
		op.GeoM.Translate(p.To.Min.X, p.To.Min.Y)
		op.GeoM.Concat(place)
		op.ColorScale = tint
		target.DrawImage(parts[p.From], &op)
	}
}
