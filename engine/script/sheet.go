package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

type (
	// Sheet is an image with frames. Every game has them as data.
	Sheet = api.Sheet
	// Animation is a row of frames in a Sheet that belong together.
	Animation = api.Animation
	// SheetRef is the key of a Sheet in a component. Data has a Ref[Sheet] instead.
	SheetRef = api.SheetRef
)

func init() {
	RegisterData(api.SheetTable, func() Sheet { return Sheet{} })
}
