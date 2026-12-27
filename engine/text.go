package engine

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"image/color"
	"math"
	"os"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	// lineSpacing is the distance between two lines, for a size of 1.
	lineSpacing = 1.25
	// largestFace is the largest size in which letters are drawn. Larger ones are
	// stretched, because every size takes memory.
	largestFace = 400
)

// fonts holds the fonts of a game by path, each loaded once. The engine's own
// has an empty path.
type fonts map[string]*text.GoTextFaceSource

// check loads what a text needs, and says what is wrong with it.
func (f fonts) check(t *scene.Text) error {
	if t.Size <= 0 {
		return fmt.Errorf("the size of a text must be more than 0")
	}
	if _, err := parseColor(t.Color); err != nil {
		return err
	}
	if _, err := parseAlign(t.Align); err != nil {
		return err
	}
	return f.load(t.Font)
}

// load makes sure the font at path is there.
func (f fonts) load(path string) error {
	if _, ok := f[path]; ok {
		return nil
	}
	data := goregular.TTF
	if path != "" {
		var err error
		if data, err = os.ReadFile(path); err != nil {
			return fmt.Errorf("load font: %w", err)
		}
	}
	source, err := text.NewGoTextFaceSource(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("load font %s: %w", path, err)
	}
	f[path] = source
	return nil
}

// visual returns how a text looks, or nil if there is nothing to see.
func (f fonts) visual(t *scene.Text) visual {
	source := f[t.Font]
	ink, colorErr := parseColor(t.Color)
	align, alignErr := parseAlign(t.Align)
	if source == nil || t.Text == "" || colorErr != nil || alignErr != nil {
		return nil
	}
	return textVisual{text: t.Text, source: source, size: t.Size, color: ink, align: align}
}

// textVisual is one or more lines of text.
type textVisual struct {
	text   string
	source *text.GoTextFaceSource
	size   float64
	color  color.Color
	align  text.Align
}

func (v textVisual) area() scene.Rect {
	width, height := text.Measure(v.text, &text.GoTextFace{Source: v.source, Size: v.size}, v.size*lineSpacing)
	area := around(api.Vec2{X: width, Y: height})
	switch v.align {
	case text.AlignStart:
		area.Min.X, area.Max.X = 0, width
	case text.AlignEnd:
		area.Min.X, area.Max.X = -width, 0
	}
	return area
}

func (v textVisual) draw(target *ebiten.Image, place ebiten.GeoM) {
	// Letters are only sharp if they are drawn in the size they end up with.
	stretch := math.Sqrt(math.Abs(place.Element(0, 0)*place.Element(1, 1) - place.Element(0, 1)*place.Element(1, 0)))
	size := min(max(math.Round(v.size*stretch), 1), largestFace)
	var op text.DrawOptions
	op.PrimaryAlign = v.align
	op.LineSpacing = size * lineSpacing
	op.Filter = ebiten.FilterLinear
	op.ColorScale.ScaleWithColor(v.color)
	op.GeoM.Scale(v.size/size, v.size/size)
	op.GeoM.Translate(0, v.area().Min.Y)
	op.GeoM.Concat(place)
	text.Draw(target, v.text, &text.GoTextFace{Source: v.source, Size: size}, &op)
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
