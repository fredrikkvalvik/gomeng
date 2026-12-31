package ui

import (
	_ "embed"
	"image/color"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
)

// The theme file sets the colours and the sizes of controls. The sizes below
// are for what a theme cannot set.
//
//go:embed editor.theme.json
var themeFile []byte

const (
	rowHeight    = 22
	labelWidth   = 84
	leastLabel   = 24 // how narrow a label can get next to several numbers
	leastNumber  = 30 // and each of those
	sliderNumber = 52 // the number next to a slider
	insideBlock  = 12 // how much further in the fields of a block begin
	space        = 4  // between things, and around them
)

// handledFill is between the secondary colour of the theme, which other headers have, and its
// accent, which would call for attention.
var handledFill = color.NRGBA{R: 0x33, G: 0x44, B: 0x56, A: 0xff}

func loadTheme() (skins.Family, error) { return skins.ParseTheme("editor", themeFile) }

// paint fills with a colour of the theme.
func paint(c fluidui.ThemeColor) fluidui.Paint { return fluidui.Paint{Theme: c} }
