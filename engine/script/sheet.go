package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

type (
	// Sheet is an image with frames. Every game has them as data.
	Sheet = api.Sheet
	// Animation is a row of frames in a Sheet that belong together.
	Animation = api.Animation
	// SheetRef is the key of a Sheet in a component. Data has a Ref[Sheet] instead.
	SheetRef = api.SheetRef
	// Filter is how an image is drawn larger than it is.
	Filter = api.Filter
)

const (
	Crisp  = api.Crisp  // keeps its pixels, for pixel art
	Smooth = api.Smooth // blends them, for detailed pictures
)

func init() {
	RegisterData(api.SheetTable, func() Sheet { return Sheet{} })
}
