package engine

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// tintOf returns what the pixels of an entity are multiplied with: its own Tint
// and those of its parents.
func tintOf(e *scene.Entity) graphics.Tint {
	tint := graphics.White
	for ; e != nil; e = e.Parent() {
		if e.Transform.Tint == "" {
			continue
		}
		if c, err := parseColor(e.Transform.Tint); err == nil {
			tint = tint.Times(c)
		}
	}
	return tint
}

// colorOf turns a color as text into one for scripts. Empty is white.
func colorOf(text string) api.Color {
	c, err := api.ParseColor(text)
	if err != nil {
		return api.Color{R: 1, G: 1, B: 1, A: 1}
	}
	return c
}

// tinted returns the tint for what gets both this one and a color of scripts. One that glows
// adds its light: what is behind it stays.
func tinted(tint graphics.Tint, c api.Color, glow bool) graphics.Tint {
	part := func(v float64) float32 { return float32(min(max(v, 0), 1)) }
	a := part(c.A)
	tint = tint.Mul(graphics.Tint{R: part(c.R) * a, G: part(c.G) * a, B: part(c.B) * a, A: a})
	if glow {
		tint.A = 0
	}
	return tint
}

// textOf does the opposite.
func textOf(c api.Color) string {
	if c == (api.Color{R: 1, G: 1, B: 1, A: 1}) {
		return ""
	}
	part := func(v float64) uint8 { return uint8(math.Round(min(max(v, 0), 1) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x%02x", part(c.R), part(c.G), part(c.B), part(c.A))
}
