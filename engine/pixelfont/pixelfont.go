// Package pixelfont has two small fonts made of whole pixels, for games in pixel
// art. They are the public domain fonts 5x8 and 6x10 from
// https://www.cl.cam.ac.uk/~mgk25/ucs-fonts.html, as they are.
package pixelfont

import (
	"bufio"
	"bytes"
	_ "embed" // for the fonts
	"encoding/hex"
	"fmt"
	"image"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/math/fixed"
)

//go:embed 5x8.bdf
var small []byte

//go:embed 6x10.bdf
var large []byte

// Small returns the font whose lines are 8 pixels high, and Large the one with 10.
var (
	Small = sync.OnceValues(func() (*Face, error) { return parse(small) })
	Large = sync.OnceValues(func() (*Face, error) { return parse(large) })
)

// missing is drawn for what a font does not have.
const missing = '?'

// Face is a font.Face in its one size.
type Face struct {
	ascent, descent int
	glyphs          map[rune]glyph
}

type glyph struct {
	mask    *image.Alpha // relative to the point on the base line where it starts
	advance int
}

// Height is the size of the letters.
func (f *Face) Height() int { return f.ascent + f.descent }

// parse reads a font in the Glyph Bitmap Distribution Format (BDF).
func parse(bdf []byte) (*Face, error) {
	f := &Face{glyphs: map[rune]glyph{}}
	var (
		code int
		g    glyph
		row  = -1 // in the bitmap, or -1 outside of one
	)
	lines := bufio.NewScanner(bytes.NewReader(bdf))
	for n := 1; lines.Scan(); n++ {
		keyword, rest, _ := strings.Cut(lines.Text(), " ")
		numbers, err := []int(nil), error(nil)
		switch keyword {
		case "FONT_ASCENT", "FONT_DESCENT", "ENCODING", "DWIDTH", "BBX":
			numbers, err = ints(rest)
		}
		if err != nil {
			return nil, fmt.Errorf("line %d of a pixel font: %w", n, err)
		}
		switch {
		case keyword == "FONT_ASCENT":
			f.ascent = numbers[0]
		case keyword == "FONT_DESCENT":
			f.descent = numbers[0]
		case keyword == "ENCODING":
			code = numbers[0]
		case keyword == "DWIDTH":
			g.advance = numbers[0]
		case keyword == "BBX" && len(numbers) == 4:
			w, h, x, y := numbers[0], numbers[1], numbers[2], numbers[3]
			g.mask = image.NewAlpha(image.Rect(x, -y-h, x+w, -y))
		case keyword == "BITMAP":
			row = 0
		case keyword == "ENDCHAR":
			f.glyphs[rune(code)] = g
			g, row = glyph{}, -1
		case row >= 0:
			bits, err := hex.DecodeString(keyword)
			if err != nil || g.mask == nil || row >= g.mask.Rect.Dy() || len(bits)*8 < g.mask.Rect.Dx() {
				return nil, fmt.Errorf("line %d of a pixel font: the bitmap is broken", n)
			}
			for x := range g.mask.Rect.Dx() {
				if bits[x/8]>>(7-x%8)&1 != 0 {
					g.mask.Pix[row*g.mask.Stride+x] = 0xff
				}
			}
			row++
		}
	}
	return f, lines.Err()
}

func ints(text string) ([]int, error) {
	var numbers []int
	for field := range strings.FieldsSeq(text) {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, err
		}
		numbers = append(numbers, n)
	}
	if len(numbers) == 0 {
		return nil, fmt.Errorf("a number is missing")
	}
	return numbers, nil
}

func (f *Face) find(r rune) (glyph, bool) {
	if g, ok := f.glyphs[r]; ok {
		return g, true
	}
	g, ok := f.glyphs[missing]
	return g, ok
}

// Glyph implements font.Face.
func (f *Face) Glyph(dot fixed.Point26_6, r rune) (dr image.Rectangle, mask image.Image, maskp image.Point, advance fixed.Int26_6, ok bool) {
	g, ok := f.find(r)
	if !ok {
		return dr, nil, maskp, 0, false
	}
	at := image.Pt(dot.X.Floor(), dot.Y.Floor())
	return g.mask.Rect.Add(at), g.mask, g.mask.Rect.Min, fixed.I(g.advance), true
}

// GlyphBounds implements font.Face.
func (f *Face) GlyphBounds(r rune) (bounds fixed.Rectangle26_6, advance fixed.Int26_6, ok bool) {
	g, ok := f.find(r)
	if !ok {
		return bounds, 0, false
	}
	box := g.mask.Rect
	return fixed.R(box.Min.X, box.Min.Y, box.Max.X, box.Max.Y), fixed.I(g.advance), true
}

// GlyphAdvance implements font.Face.
func (f *Face) GlyphAdvance(r rune) (advance fixed.Int26_6, ok bool) {
	g, ok := f.find(r)
	return fixed.I(g.advance), ok
}

// Kern implements font.Face. All letters are equally wide.
func (f *Face) Kern(_, _ rune) fixed.Int26_6 { return 0 }

// Metrics implements font.Face.
func (f *Face) Metrics() font.Metrics {
	return font.Metrics{Height: fixed.I(f.Height()), Ascent: fixed.I(f.ascent), Descent: fixed.I(f.descent)}
}

// Close implements font.Face.
func (f *Face) Close() error { return nil }
