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
	// FrameGroup is a name for frames of a Sheet that have something in common.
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

func init() {
	RegisterData(api.SheetTable, func() Sheet { return Sheet{} })
}
