package engine

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image/color"
	"io/fs"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/pixelfont"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// lineSpacing is the distance between two lines, for a size of 1.
const lineSpacing = 1.25

// typeface is a font, which draws letters in the size that suits it.
type typeface interface {
	// letters returns what to draw a text of a size with, if it ends up stretched
	// by some factor. own is how large those letters are, and size how large they
	// must become before they are stretched.
	letters(wanted, stretch float64) (face text.Face, own, size float64)
}

// smoothFont is from a TTF or OTF file.
type smoothFont struct{ source *text.GoTextFaceSource }

// largestFace is the largest size in which letters are drawn. Larger ones are
// stretched, because every size takes memory.
const largestFace = 400

func (f smoothFont) letters(wanted, stretch float64) (face text.Face, own, size float64) {
	// Letters are only sharp if they are drawn in the size they end up with.
	own = min(max(math.Round(wanted*stretch), 1), largestFace)
	return &text.GoTextFace{Source: f.source, Size: own}, own, wanted
}

// pixelFont has letters in a few sizes, which are enlarged.
type pixelFont struct {
	letterings []pixelLetters
	whole      bool // only by whole numbers, for a SmallScreen
}

type pixelLetters struct {
	face text.Face
	size float64
}

func newPixelFont(whole bool) (pixelFont, error) {
	f := pixelFont{whole: whole}
	for _, load := range []func() (*pixelfont.Face, error){pixelfont.Small, pixelfont.Large} {
		face, err := load()
		if err != nil {
			return pixelFont{}, err
		}
		f.letterings = append(f.letterings, pixelLetters{text.NewGoXFace(face), float64(face.Height())})
	}
	return f, nil
}

func (f pixelFont) letters(wanted, _ float64) (face text.Face, own, size float64) {
	best := math.Inf(1)
	for _, l := range f.letterings {
		enlarged := l.size * max(math.Round(wanted/l.size), 1)
		if off := math.Abs(enlarged - wanted); off < best {
			best, face, own, size = off, l.face, l.size, enlarged
		}
	}
	if !f.whole {
		size = wanted
	}
	return face, own, size
}

// fonts holds the fonts of a game by path, each loaded once. Those of the engine have
// an empty path, or scene.PixelFont.
type fonts struct {
	source      fs.FS // the files of the game
	smallScreen bool
	loaded      map[string]typeface
	wrapped     map[wrapping]string // texts with their lines broken
}

// wrapping is what decides where the lines of a text break.
type wrapping struct {
	text, font  string
	size, width float64
}

// maxWrapped is how many wrapped texts are remembered. Texts that change all the
// time would fill the memory.
const maxWrapped = 1000

func newFonts(source fs.FS, smallScreen bool) fonts {
	return fonts{source: source, smallScreen: smallScreen, loaded: map[string]typeface{}, wrapped: map[wrapping]string{}}
}

// check loads what a text needs, and says what is wrong with it.
func (f fonts) check(t *scene.Text) error {
	if t.Size < 0 || t.Width < 0 {
		return fmt.Errorf("the size and width of a text cannot be less than 0")
	}
	if err := checkColors(t.Color); err != nil {
		return err
	}
	if _, err := parseAlign(t.Align); err != nil {
		return err
	}
	return f.load(t.Font)
}

// load makes sure the font at path is there.
func (f fonts) load(path string) error {
	if _, ok := f.loaded[path]; ok {
		return nil
	}
	if path == scene.PixelFont {
		own, err := newPixelFont(f.smallScreen)
		if err != nil {
			return err
		}
		f.loaded[path] = own
		return nil
	}
	data := goregular.TTF
	if path != "" {
		var err error
		if data, err = fs.ReadFile(f.source, path); err != nil {
			return fmt.Errorf("load font: %w", err)
		}
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("load font %s: %w", path, err)
	}
	f.loaded[path] = smoothFont{source}
	return nil
}

// visual returns how a text looks, or nil if there is nothing to see. The Theme
// must have been filled in. strength is how much of its color it has, from 0 to
// 1.
func (f fonts) visual(t *scene.Text, strength float64) visual {
	font := f.loaded[t.Font]
	ink, colorErr := parseColor(t.Color)
	align, alignErr := parseAlign(t.Align)
	if font == nil || t.Text == "" || colorErr != nil || alignErr != nil {
		return nil
	}
	ink.A = uint8(float64(ink.A) * strength)
	style := draw.Smooth
	if f.smallScreen {
		style = draw.Pixels
	} else if t.Font == scene.PixelFont {
		style = draw.Crisp
	}
	return textVisual{text: f.wrap(t, font), font: font, size: t.Size, color: ink, align: align, style: style}
}

// wrap breaks the lines of a text that are too wide. A word that is too wide by
// itself stays whole.
func (f fonts) wrap(t *scene.Text, font typeface) string {
	if t.Width == 0 {
		return t.Text
	}
	key := wrapping{t.Text, t.Font, t.Size, t.Width}
	if done, ok := f.wrapped[key]; ok {
		return done
	}
	face, own, size := font.letters(t.Size, 1)
	var lines []string
	for _, paragraph := range strings.Split(t.Text, "\n") {
		line := ""
		for i, word := range strings.Split(paragraph, " ") {
			longer := line + " " + word
			switch {
			case i == 0:
				line = word
			case text.Advance(longer, face)*size/own <= t.Width:
				line = longer
			default:
				lines = append(lines, line)
				line = word
			}
		}
		lines = append(lines, line)
	}
	if len(f.wrapped) >= maxWrapped {
		clear(f.wrapped)
	}
	f.wrapped[key] = strings.Join(lines, "\n")
	return f.wrapped[key]
}

// textVisual is one or more lines of text.
type textVisual struct {
	text  string
	font  typeface
	size  float64
	color color.Color
	align text.Align
	style draw.Style
}

func (v textVisual) area() scene.Rect {
	face, own, size := v.font.letters(v.size, 1)
	width, height := text.Measure(v.text, face, math.Round(own*lineSpacing))
	width, height = width*size/own, height*size/own
	area := around(api.Vec2{X: width, Y: height})
	switch v.align {
	case text.AlignStart:
		area.Min.X, area.Max.X = 0, width
	case text.AlignEnd:
		area.Min.X, area.Max.X = -width, 0
	}
	return area
}

func (v textVisual) draw(target *ebiten.Image, place ebiten.GeoM, tint ebiten.ColorScale) {
	stretch := math.Sqrt(math.Abs(place.Element(0, 0)*place.Element(1, 1) - place.Element(0, 1)*place.Element(1, 0)))
	face, own, size := v.font.letters(v.size, stretch)
	var op text.DrawOptions
	op.PrimaryAlign = text.AlignStart
	op.LineSpacing = math.Round(own * lineSpacing)
	op.ColorScale = tint
	op.ColorScale.ScaleWithColor(v.color)
	op.GeoM.Scale(size/own, size/own)
	corner := v.area().Min
	if v.align == text.AlignCenter || v.align == text.AlignEnd {
		op.PrimaryAlign, corner.X = v.align, 0
	}
	op.GeoM.Translate(corner.X, corner.Y)
	op.GeoM.Concat(place)
	switch v.style {
	case draw.Crisp:
		for _, letter := range text.AppendGlyphs(nil, v.text, face, &op.LayoutOptions) {
			if letter.Image != nil {
				draw.Image(target, letter.Image, from(api.Vec2{X: letter.X, Y: letter.Y}, op.GeoM), op.ColorScale, draw.Crisp, draw.Whole(letter.Image)...)
			}
		}
		return
	case draw.Pixels:
		draw.Snap(&op.GeoM)
	default:
		op.Filter = ebiten.FilterLinear
	}
	text.Draw(target, v.text, face, &op)
}

func parseAlign(name string) (text.Align, error) {
	switch name {
	case scene.AlignLeft:
		return text.AlignStart, nil
	case scene.AlignCenter:
		return text.AlignCenter, nil
	case scene.AlignRight:
		return text.AlignEnd, nil
	}
	return 0, fmt.Errorf("the align of a text must be %s, %s or %s, not %q", scene.AlignLeft, scene.AlignCenter, scene.AlignRight, name)
}

func parseColor(s string) (color.NRGBA, error) {
	digits, marked := strings.CutPrefix(s, "#")
	parts, err := hex.DecodeString(digits)
	if !marked || err != nil || len(parts) != 3 && len(parts) != 4 {
		return color.NRGBA{}, fmt.Errorf("a color must look like #ffcc00, not %q", s)
	}
	parts = append(parts, 0xff)
	return color.NRGBA{R: parts[0], G: parts[1], B: parts[2], A: parts[3]}, nil
}
