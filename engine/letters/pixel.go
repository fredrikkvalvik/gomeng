package letters

import (
	"image"
	"image/draw"
	"math"

	"golang.org/x/image/math/fixed"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/pixelfont"
)

// pixelFace is a font made of whole pixels.
type pixelFace struct {
	font   *pixelfont.Face
	images map[rune]*graphics.Image
}

// Pixel returns the only size of a font made of whole pixels.
func Pixel(font *pixelfont.Face) Face {
	return pixelFace{font, map[rune]*graphics.Image{}}
}

func (f pixelFace) height() (above, below float64) {
	m := f.font.Metrics()
	return fromFixed(m.Ascent), fromFixed(m.Descent)
}

func (f pixelFace) width(line string) (width float64) {
	for _, r := range line {
		width += f.advance(r)
	}
	return width
}

func (f pixelFace) advance(r rune) float64 {
	advance, _ := f.font.GlyphAdvance(r)
	return fromFixed(advance)
}

func (f pixelFace) lay(letters []Letter, line string, x, y float64) []Letter {
	for _, r := range line {
		box, mask, from, _, _ := f.font.Glyph(fixed.Point26_6{}, r)
		if r != ' ' && !box.Empty() {
			if f.images[r] == nil {
				pixels := image.NewRGBA(image.Rectangle{Max: box.Size()})
				draw.DrawMask(pixels, pixels.Rect, image.White, image.Point{}, mask, from, draw.Src)
				f.images[r] = graphics.NewImage(pixels)
			}
			letters = append(letters, Letter{f.images[r], api.Vec2{X: math.Floor(x) + float64(box.Min.X), Y: math.Floor(y) + float64(box.Min.Y)}})
		}
		x += f.advance(r)
	}
	return letters
}
