// Package letters makes images of the letters of a text and says where they go. It
// decides nothing about how large a text is or where its lines break.
//
// The letters of a font from a file are found by shaping, which also moves pairs of
// letters closer and joins some, and handles text that is written from the right. That,
// and how letters are placed between two pixels, is based on the package text/v2 of
// Ebitengine; see the notice in outline.go.
package letters

import (
	"strings"

	"golang.org/x/image/math/fixed"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
)

// Align is on which side of its place a line is.
type Align int

// A line begins at its place, has its middle there or ends there.
const (
	Start Align = iota
	Center
	End
)

// Letter is an image, and where its corner goes in whole pixels. Its image is white.
type Letter struct {
	Image *graphics.Image
	At    api.Vec2
}

// Face is a font in one size.
type Face interface {
	// height returns how far letters go above and below their base line.
	height() (above, below float64)
	// width returns how far the next letter would be from the start of a line.
	width(line string) float64
	// lay adds the letters of a line whose base line starts at a place.
	lay(letters []Letter, line string, x, y float64) []Letter
}

// Width returns how wide a text of one line is.
func Width(line string, face Face) float64 { return face.width(line) }

// Measure returns how large a text is, with its lines some distance apart.
func Measure(text string, face Face, spacing float64) (width, height float64) {
	if text == "" {
		return 0, 0
	}
	count := 0
	for line := range strings.Lines(text) {
		width = max(width, face.width(unbroken(line)))
		count++
	}
	above, below := face.height()
	return width, float64(count-1)*spacing + above + below
}

// Lay returns the letters of a text. The top of its first line is at the origin.
func Lay(text string, face Face, align Align, spacing float64) (letters []Letter) {
	y, _ := face.height()
	for line := range strings.Lines(text) {
		line = unbroken(line)
		x := 0.
		switch align {
		case Center:
			x = -face.width(line) / 2
		case End:
			x = -face.width(line)
		case Start: // as it is
		}
		letters = face.lay(letters, line, x, y)
		y += spacing
	}
	return letters
}

func unbroken(line string) string {
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
}

func toFixed(f float64) fixed.Int26_6   { return fixed.Int26_6(f * 64) }
func fromFixed(f fixed.Int26_6) float64 { return float64(f) / 64 }
