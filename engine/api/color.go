package api

import (
	"encoding/hex"
	"fmt"
	"math"
	"strings"
)

// Color is a color with how much of it there is to see, each from 0 to 1.
type Color struct{ R, G, B, A float64 }

// HexColor is a color as it is in files, such as #ffcc00, or #ffcc0080 for half of it to see.
// An empty one is not set. Scripts use script.HexColor.
type HexColor string

// NoColor is for a color that is not set.
const NoColor HexColor = ""

// The colors that the engine uses in several places.
const (
	HexWhite HexColor = "#ffffff"
	HexBlack HexColor = "#000000"
)

// NewHexColor returns the color in a text, which can be empty. A text that is no color gives
// NoColor and says what is wrong.
func NewHexColor(text string) (HexColor, error) {
	h := HexColor(text)
	if err := h.Check(); err != nil {
		return NoColor, err
	}
	return h, nil
}

// IsSet says if there is any color.
func (h HexColor) IsSet() bool { return h != NoColor }

// ParseColor reads a color as it is in files, such as #ffcc00, or #ffcc0080 for half of it to
// see. Scripts use script.ParseColor.
func ParseColor(text string) (Color, error) {
	digits, marked := strings.CutPrefix(text, "#")
	parts, err := hex.DecodeString(digits)
	if !marked || err != nil || len(parts) != 3 && len(parts) != 4 {
		return Color{}, fmt.Errorf("a color must look like #ffcc00, not %q", text)
	}
	parts = append(parts, 0xff)
	return Color{float64(parts[0]) / 255, float64(parts[1]) / 255, float64(parts[2]) / 255, float64(parts[3]) / 255}, nil
}

// Check says what is wrong with the text. Nothing is, if it is empty.
func (h HexColor) Check() error {
	if !h.IsSet() {
		return nil
	}
	_, err := ParseColor(string(h))
	return err
}

// Color returns the color to compute with. That is white if it is not set, or no color.
func (h HexColor) Color() Color {
	c, err := ParseColor(string(h))
	if err != nil {
		return Color{1, 1, 1, 1}
	}
	return c
}

// Hex returns the color as files and components have it.
func (c Color) Hex() HexColor {
	part := func(v float64) uint8 { return uint8(math.Round(min(max(v, 0), 1) * 255)) }
	text := fmt.Sprintf("#%02x%02x%02x", part(c.R), part(c.G), part(c.B))
	if a := part(c.A); a < 255 {
		text += fmt.Sprintf("%02x", a)
	}
	return HexColor(text)
}

// Mix returns the color that is a part t of the way to another.
func (c Color) Mix(to Color, t float64) Color {
	return Color{c.R + (to.R-c.R)*t, c.G + (to.G-c.G)*t, c.B + (to.B-c.B)*t, c.A + (to.A-c.A)*t}
}
