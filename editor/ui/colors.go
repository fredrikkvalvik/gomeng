package ui

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file shows colors in a row of the inspector and in a cell of a table. The picker for one
// is in colorpicker.go.

const (
	swatchWide, swatchHigh = 28, 16
	swatchCheck            = 4 // the side of a square that shows through a color
	swatchRound            = 3
)

// The squares behind a color that is see-through.
var checkLight, checkDark = color.NRGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}, color.NRGBA{R: 0x9c, G: 0x9c, B: 0x9c, A: 0xff}

// rgbaOf returns a color as FluidUI has it. It is false if none is set, or if it is no color.
func rgbaOf(h api.HexColor) (color.NRGBA, bool) {
	c, err := api.ParseColor(string(h))
	part := func(v float64) uint8 { return uint8(math.Round(v * 255)) }
	return color.NRGBA{R: part(c.R), G: part(c.G), B: part(c.B), A: part(c.A)}, err == nil
}

// hexOf is the reverse of rgbaOf.
func hexOf(c color.NRGBA) api.HexColor {
	part := func(v uint8) float64 { return float64(v) / 255 }
	return api.Color{R: part(c.R), G: part(c.G), B: part(c.B), A: part(c.A)}.Hex()
}

// paintSwatch shows a color. A line across an empty box says that none is set.
func paintSwatch(r *fluidui.Renderer, box fluidui.Rect, of api.HexColor) {
	c, set := rgbaOf(of)
	inside := box.Inset(1)
	r.Clip(inside, swatchRound, func() {
		if !set {
			r.Stroke([][2]float64{{inside.X, inside.Y + inside.H}, {inside.X + inside.W, inside.Y}}, 1.5, r.Theme.Destructive)
			return
		}
		if c.A < 0xff {
			paintChecks(r, inside)
		}
		r.Fill(inside, 0, c)
	})
	r.Border(box, swatchRound, 1, r.Theme.Border)
}

func paintChecks(r *fluidui.Renderer, box fluidui.Rect) {
	r.Fill(box, 0, checkLight)
	for row := 0; float64(row*swatchCheck) < box.H; row++ {
		for column := row % 2; float64(column*swatchCheck) < box.W; column += 2 {
			at := fluidui.Rect{X: box.X + float64(column*swatchCheck), Y: box.Y + float64(row*swatchCheck)}
			at.W, at.H = min(swatchCheck, box.X+box.W-at.X), min(swatchCheck, box.Y+box.H-at.Y)
			r.Fill(at, 0, checkDark)
		}
	}
}

// swatchIn returns where the swatch is in a cell of a table.
func swatchIn(cell fluidui.Rect) fluidui.Rect {
	const right = 6
	return fluidui.Rect{X: cell.X + cell.W - right - swatchWide, Y: cell.Y + (cell.H-swatchHigh)/2, W: swatchWide, H: swatchHigh}
}

// shownColor returns the color that the user sees in a colorRow: the one that is typed, if it is
// one already. faint says that it is only what the field starts with.
func (f *field) shownColor() (shown api.HexColor, faint bool) {
	typed, err := api.NewHexColor(f.inputs[0].text.Get())
	if err != nil {
		f.mu.Lock()
		defer f.mu.Unlock()
		return colorOf(f.current()), false
	}
	if typed.IsSet() {
		return typed, false
	}
	start, _ := api.NewHexColor(f.inputs[0].hint.Get())
	return start, start.IsSet()
}

// colorOf returns the color in a value. It is not set if there is none, or if it is no color.
func colorOf(v api.Value) api.HexColor {
	h, _ := api.NewHexColor(v.String)
	return h
}

// colorElement shows a color and its text. A click on the color opens the picker.
func colorElement(m *workbench, r row, f *field) fluidui.Element {
	in, id := f.inputs[0], r.key+"/swatch"
	swatch := fluidui.NewCustom(func(renderer *fluidui.Renderer, bounds fluidui.Rect) {
		shown, faint := f.shownColor()
		if faint {
			renderer.WithOpacity(0.5, func() { paintSwatch(renderer, bounds, shown) })
		} else {
			paintSwatch(renderer, bounds, shown)
		}
		if focusedIn(m.ui.Load()) == id { // the button that shows it is below this
			renderer.Border(bounds, swatchRound, 2, renderer.Theme.Ring)
		}
	}).Size(swatchWide, swatchHigh)
	// It only has to be painted again.
	for name, text := range map[string]fluidui.Ref[string]{"color": in.text, "start": in.hint} {
		swatch = bind(swatch, text, fluidui.Target[string]{
			Name: name, OneWay: true,
			Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil },
		})
	}
	button := describedAs(wideButton(id, "Pick "+r.label, func() { m.colors.askField(f, id) }), r.comment).Disabled(r.readOnly)
	parts := []fluidui.Element{rowLabel(m, r), fluidui.FlexRow(button, swatch).Align(fluidui.AlignCenter).NoShrink()}
	if r.readOnly {
		text := fluidui.Computed2(in.text, in.hint, func(text, hint string) string {
			if text == "" {
				return hint
			}
			return text
		})
		parts = append(parts, faded(fluidui.Text("").ID(string(r.key+valuePart)).BindText(text).Truncate().Grow(1), f.missing))
	} else {
		parts = append(parts, textField(m, r, f, 0))
	}
	if r.template.IsSet() {
		parts = append(parts, followButton(r, f))
	}
	return lineOf(r, parts...)
}

// shade is a color with its hue, from 0 to 360, and its saturation and lightness, from 0 to 1.
// Gray has no hue, and black and white have no saturation, so there these are what the user had
// before.
type shade struct {
	color   color.NRGBA
	h, s, l float64
}

// to returns the shade for another color.
func (t shade) to(c color.NRGBA) shade {
	h, s, l := hslOf(c)
	if like := colorOfHSL(t.h, t.s, l, c.A); isNear(like, c) {
		h, s = t.h, t.s // the others only differ because a color has whole numbers
	} else if s == 0 {
		h = t.h
	}
	return shade{c, h, s, l}
}

// isNear says if two colors look the same.
func isNear(a, b color.NRGBA) bool {
	near := func(a, b uint8) bool { return max(a, b)-min(a, b) <= 1 }
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B)
}

// numbers returns what the picker writes: red, green and blue up to 255, or the hue in degrees
// and saturation and lightness in percent, and the opacity in percent.
func (t shade) numbers(asHSLA bool) [4]int {
	percent := func(v float64) int { return int(math.Round(v * 100)) }
	opacity := percent(float64(t.color.A) / 255)
	if asHSLA {
		return [4]int{int(math.Round(t.h)), percent(t.s), percent(t.l), opacity}
	}
	return [4]int{int(t.color.R), int(t.color.G), int(t.color.B), opacity}
}

// with returns the shade with another one of its numbers.
func (t shade) with(asHSLA bool, at, number int) shade {
	switch part := float64(number) / 100; {
	case at == 3:
		t.color.A = uint8(math.Round(part * 255))
		return t
	case !asHSLA:
		c := t.color
		*[]*uint8{&c.R, &c.G, &c.B}[at] = uint8(number)
		return t.to(c)
	case at == 0:
		t.h = float64(number)
	case at == 1:
		t.s = part
	default:
		t.l = part
	}
	t.color = colorOfHSL(t.h, t.s, t.l, t.color.A)
	return t
}

// mostOf returns the largest value of each of the numbers.
func mostOf(asHSLA bool) [4]int {
	if asHSLA {
		return [4]int{360, 100, 100, 100}
	}
	return [4]int{255, 255, 255, 100}
}

func hslOf(c color.NRGBA) (h, s, l float64) {
	r, g, b := float64(c.R)/255, float64(c.G)/255, float64(c.B)/255
	most, least := max(r, g, b), min(r, g, b)
	l = (most + least) / 2
	far := most - least
	if far == 0 {
		return 0, 0, l
	}
	s = far / (1 - math.Abs(2*l-1))
	switch most {
	case r:
		h = math.Mod((g-b)/far+6, 6)
	case g:
		h = (b-r)/far + 2
	default:
		h = (r-g)/far + 4
	}
	return h * 60, s, l
}

func colorOfHSL(h, s, l float64, a uint8) color.NRGBA {
	far := s * min(l, 1-l)
	part := func(n float64) uint8 {
		k := math.Mod(n+h/30, 12)
		return uint8(math.Round(255 * (l - far*max(-1, min(k-3, 9-k, 1)))))
	}
	return color.NRGBA{R: part(0), G: part(8), B: part(4), A: a}
}
