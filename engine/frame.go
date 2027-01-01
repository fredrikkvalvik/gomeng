package engine

import (
	"image"
	"image/color"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// What panels and buttons look like if nothing says how.
const (
	panelColor  api.HexColor = "#262b44"
	buttonColor api.HexColor = "#3a4466"
	borderColor api.HexColor = "#8b9bb4"
)

// markGap is how many pixels a mark is outside of what it is around.
const markGap = 2

// The mark around a selected button whose look does not change. The button shows through it.
const (
	markFill  api.HexColor = "#00000000"
	markColor              = api.HexWhite
)

// faint is how much is left to see of what is disabled.
const faint = 0.5

// frame is an image that can be stretched without its edges.
type frame struct {
	image *graphics.Image
	edge  int // in pixels; zero for a third of the image
	faint bool
}

// frameVisual is a frame in some size, centred on the entity.
type frameVisual struct {
	frame
	size  api.Vec2
	style draw.Style
	mark  *frame // drawn around it, if there is one
}

func (v frameVisual) area() scene.Rect { return around(v.size) }

// draw draws the frame in nine parts: the corners as they are, the sides
// stretched in one direction and the middle in both.
func (v frameVisual) draw(target *graphics.Target, place scene.Matrix, tint graphics.Tint) {
	if v.mark != nil {
		around := api.Vec2{X: v.size.X + 2*markGap, Y: v.size.Y + 2*markGap}
		frameVisual{frame: *v.mark, size: around, style: v.style.OfPlain()}.draw(target, place, tint)
	}
	bounds := v.image.Bounds()
	edge := v.edge
	if edge <= 0 {
		edge = min(bounds.Dx(), bounds.Dy()) / 3
	}
	edge = min(edge, (bounds.Dx()-1)/2, (bounds.Dy()-1)/2)
	var pieces []draw.Piece
	for _, row := range cut(bounds.Min.Y, bounds.Dy(), edge, v.size.Y) {
		for _, column := range cut(bounds.Min.X, bounds.Dx(), edge, v.size.X) {
			if column.length <= 0 || row.length <= 0 {
				continue
			}
			pieces = append(pieces, draw.Piece{
				Picture: bounds,
				From:    image.Rect(column.from, row.from, column.to, row.to),
				To: scene.Rect{
					Min: api.Vec2{X: column.at, Y: row.at},
					Max: api.Vec2{X: column.at + column.length, Y: row.at + row.length},
				},
			})
		}
	}
	if v.faint {
		tint = tint.Fade(faint)
	}
	draw.Image(target, v.image, from(v.area().Min, place), tint, v.style, pieces...)
}

// strip is a part of an image in one direction, and where it is drawn.
type strip struct {
	from, to   int
	at, length float64
}

// cut divides one direction of an image in an edge, a middle and an edge.
func cut(from, length, edge int, drawn float64) [3]strip {
	drawnEdge := min(float64(edge), drawn/2)
	parts := [3]strip{
		{from, from + edge, 0, drawnEdge},
		{from + edge, from + length - edge, drawnEdge, drawn - 2*drawnEdge},
		{from + length - edge, from + length, drawn - drawnEdge, drawnEdge},
	}
	if edge == 0 {
		parts[0].length, parts[2].length = 0, 0
	}
	return parts
}

// plainFrames holds frames that are only a color with a border, by those two.
type plainFrames map[[2]color.NRGBA]*graphics.Image

// mostPlainFrames is how many are kept. A script can change a color in every
// update, and would otherwise fill the memory.
const mostPlainFrames = 500

// frame returns a frame with these colors, changed by shade. border can be empty.
func (p plainFrames) frame(fill, border api.HexColor, shade func(color.NRGBA) color.NRGBA) (frame, bool) {
	inside, err := parseColor(fill)
	if err != nil {
		return frame{}, false
	}
	inside = shade(inside)
	outside := inside
	if border.IsSet() {
		if outside, err = parseColor(border); err != nil {
			return frame{}, false
		}
	}
	key := [2]color.NRGBA{inside, outside}
	img := p[key]
	if img == nil {
		pixels := image.NewNRGBA(image.Rect(0, 0, 3, 3))
		for y := range 3 {
			for x := range 3 {
				pixels.SetNRGBA(x, y, outside)
			}
		}
		pixels.SetNRGBA(1, 1, inside)
		img = graphics.NewImage(pixels)
		if len(p) >= mostPlainFrames {
			clear(p)
		}
		p[key] = img
	}
	return frame{image: img, edge: 1}, true
}

func unchanged(c color.NRGBA) color.NRGBA { return c }

// towards returns a shade that is closer to a level of gray, with 0 for black.
func towards(gray float64) func(color.NRGBA) color.NRGBA {
	mix := func(c uint8) uint8 { return uint8(float64(c)*0.8 + gray*0.2) }
	return func(c color.NRGBA) color.NRGBA { return color.NRGBA{R: mix(c.R), G: mix(c.G), B: mix(c.B), A: c.A} }
}

// panelVisual returns how a panel looks, or nil if there is nothing to see.
func (g *game) panelVisual(e *scene.Entity, p *scene.Panel) visual {
	path, edge := p.Image, p.Edge
	fill, border := p.Color, p.Border
	if !path.IsSet() && !fill.IsSet() {
		if theme := g.theme(e, func(t *scene.Theme) bool { return t.PanelImage.IsSet() }); theme != nil {
			path, edge = theme.PanelImage, theme.PanelEdge
		} else {
			fill, border = panelColor, borderColor
		}
	}
	size := p.Size
	if stacked, ok := g.stacked[e]; ok && size == (api.Vec2{}) {
		size = stacked
	}
	if path.IsSet() {
		return g.imageFrame(path, edge, size)
	}
	f, ok := g.plain.frame(fill, border, unchanged)
	if !ok || size == (api.Vec2{}) {
		return nil
	}
	return frameVisual{frame: f, size: size, style: g.style(api.NoFilter).OfPlain()}
}

// imageFrame returns an image as a frame, in its own size if size is zero.
func (g *game) imageFrame(path api.ImageRef, edge int, size api.Vec2) visual {
	img := g.images[path]
	if img == nil {
		return nil
	}
	if size == (api.Vec2{}) {
		size = api.Vec2{X: float64(img.Bounds().Dx()), Y: float64(img.Bounds().Dy())}
	}
	return frameVisual{image: img, edge: edge, size: size, style: g.style(api.NoFilter)}
}

// buttonVisual returns how a button looks now, or nil if there is nothing to
// see.
func (g *game) buttonVisual(e *scene.Entity, b *scene.Button) visual {
	look := scene.Theme{ButtonImage: b.Image, ButtonPointed: b.Pointed, ButtonHeld: b.Held, ButtonOff: b.Off, ButtonEdge: b.Edge}
	fill, border := b.Color, b.Border
	if !b.Image.IsSet() && !fill.IsSet() {
		if theme := g.theme(e, func(t *scene.Theme) bool { return t.ButtonImage.IsSet() }); theme != nil {
			look = *theme
		} else {
			fill, border = buttonColor, borderColor
		}
	}
	first := func(paths ...api.ImageRef) api.ImageRef {
		for _, path := range paths {
			if path.IsSet() {
				return path
			}
		}
		return api.ImageRef{}
	}
	path, shade, dim := look.ButtonImage, unchanged, false
	over := g.pointer.over == e.ID() && !g.pointer.dragging
	pointed := over && !g.pointer.held.IsSet()
	var mark *frame
	if g.inMenu(e) { // only one button is lit, whatever else the pointer is on
		if pointed = g.selected() == e.ID(); pointed && !look.ButtonPointed.IsSet() {
			if f, ok := g.plain.frame(markFill, markColor, unchanged); ok {
				mark = &f
			}
		}
	}
	switch {
	case b.Disabled:
		path, dim = first(look.ButtonOff, path), !look.ButtonOff.IsSet()
	case over && g.pointer.held == e.ID():
		path, shade = first(look.ButtonHeld, look.ButtonPointed, path), towards(0)
	case pointed:
		path, shade = first(look.ButtonPointed, path), towards(255)
	}
	if look.ButtonImage.IsSet() {
		v, ok := g.imageFrame(path, look.ButtonEdge, b.Size).(frameVisual)
		if !ok {
			return nil
		}
		v.faint, v.mark = dim, mark
		return v
	}
	f, ok := g.plain.frame(fill, border, shade)
	if !ok || b.Size == (api.Vec2{}) {
		return nil
	}
	f.faint = dim
	return frameVisual{f, b.Size, g.style(api.NoFilter).OfPlain(), mark}
}

// theme returns the closest Theme for an entity that says what is asked for, or
// nil.
func (g *game) theme(e *scene.Entity, says func(*scene.Theme) bool) *scene.Theme {
	for ; e != nil; e = e.Parent() {
		for _, c := range e.Components {
			if t, ok := c.Data.(*scene.Theme); ok && says(t) {
				return t
			}
		}
	}
	for _, t := range g.themes {
		if says(t) {
			return t
		}
	}
	return nil
}

// themed returns a text with what it leaves empty filled in.
func (g *game) themed(e *scene.Entity, words *scene.Text) *scene.Text {
	full := *words
	if !full.Font.IsSet() {
		if t := g.theme(e, func(t *scene.Theme) bool { return t.Font.IsSet() }); t != nil {
			full.Font = t.Font
		}
	}
	if full.Size == 0 {
		full.Size = 24
		if full.Font == api.PixelFont {
			full.Size = 10
		}
		if t := g.theme(e, func(t *scene.Theme) bool { return t.TextSize != 0 }); t != nil {
			full.Size = t.TextSize
		}
	}
	if !full.Color.IsSet() {
		full.Color = api.HexWhite
		if t := g.theme(e, func(t *scene.Theme) bool { return t.TextColor.IsSet() }); t != nil {
			full.Color = t.TextColor
		}
	}
	return &full
}
