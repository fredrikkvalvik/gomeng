package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

type (
	// Sheet is an image with frames. Every game has them as data.
	Sheet = api.Sheet
	// Animation is a row of frames in a Sheet that belong together.
	Animation = api.Animation
	// SheetRef points to a Sheet, as a Sprite has it.
	SheetRef = api.SheetRef
	// Filter is how an image is drawn larger than it is.
	Filter = api.Filter
	// AnimationRef points to an Animation of a Sheet.
	AnimationRef = api.AnimationRef
	// TileGroup is what tiles of maps have in common. Every game has them as data.
	TileGroup = api.TileGroup
	// TileGroupRef points to a TileGroup.
	TileGroupRef = api.TileGroupRef
	// FrameGroup says which frames of a Sheet are in a TileGroup.
	FrameGroup = api.FrameGroup
	// Origin is the part of a frame that is at the position of a sprite.
	Origin = api.Origin
)

const (
	Crisp  = api.Crisp  // keeps its pixels, for pixel art
	Smooth = api.Smooth // blends them, for detailed pictures

	OriginCenter = api.OriginCenter
	OriginBottom = api.OriginBottom // where a figure has its feet
)

// SheetOf returns a copy of the sheet, or false if there is none.
func SheetOf(ref SheetRef) (Sheet, bool) { return refTo[Sheet](NewEntryKey(ref.String())).Get() }

func init() {
	RegisterData(api.SheetTable, func() Sheet { return Sheet{} })
	RegisterData(api.TileGroupTable, func() TileGroup { return TileGroup{} })
}
