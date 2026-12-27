package engine

import (
	"fmt"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// tintOf returns what the pixels of an entity are multiplied with: its own Tint
// and those of its parents.
func tintOf(e *scene.Entity) ebiten.ColorScale {
	var tint ebiten.ColorScale // white
	for ; e != nil; e = e.Parent() {
		if e.Transform.Tint == "" {
			continue
		}
		if c, err := parseColor(e.Transform.Tint); err == nil {
			tint.ScaleWithColor(c)
		}
	}
	return tint
}

// colorOf turns a color as text into one for scripts. Empty is white.
func colorOf(text string) api.Color {
	c, err := parseColor(text)
	if err != nil {
		return api.Color{R: 1, G: 1, B: 1, A: 1}
	}
	return api.Color{R: float64(c.R) / 255, G: float64(c.G) / 255, B: float64(c.B) / 255, A: float64(c.A) / 255}
}

// textOf does the opposite.
func textOf(c api.Color) string {
	if c == (api.Color{R: 1, G: 1, B: 1, A: 1}) {
		return ""
	}
	part := func(v float64) uint8 { return uint8(math.Round(min(max(v, 0), 1) * 255)) }
	return fmt.Sprintf("#%02x%02x%02x%02x", part(c.R), part(c.G), part(c.B), part(c.A))
}
