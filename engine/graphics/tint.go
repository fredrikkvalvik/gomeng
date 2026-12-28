package graphics

import "image/color"

// Tint is what the colors of an image are multiplied with. R, G and B are multiplied
// with A already, as the pixels are. The empty one makes everything invisible.
type Tint struct{ R, G, B, A float32 }

// White keeps the colors as they are.
var White = Tint{1, 1, 1, 1}

// Times returns the tint for what gets both this one and a color.
func (t Tint) Times(c color.Color) Tint {
	r, g, b, a := c.RGBA()
	return Tint{t.R * float32(r) / 0xffff, t.G * float32(g) / 0xffff, t.B * float32(b) / 0xffff, t.A * float32(a) / 0xffff}
}

// Mul returns the tint for what gets both.
func (t Tint) Mul(o Tint) Tint { return Tint{t.R * o.R, t.G * o.G, t.B * o.B, t.A * o.A} }

// Fade returns the tint with only a part of it left to see, from 0 to 1.
func (t Tint) Fade(left float32) Tint {
	return Tint{t.R * left, t.G * left, t.B * left, t.A * left}
}
