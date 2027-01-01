package api

import (
	"fmt"
	"image"
	"slices"
)

// SheetTable is the name of the DataTable that every game has its sheets in.
const SheetTable TableName = "sheets"

// Sheet is an image with frames of the same size, counted from 0, row by row from
// the top left. What is left at the right and the bottom, but too small for a
// frame, does not count. Sheets are data, in data/sheets.toml.
type Sheet struct {
	Image ImageRef // a PNG file in the game's folder, with all the frames
	// FrameSize is the size of a frame, in pixels. If it is 0 and 0, the whole image
	// is the only frame.
	FrameSize Vec2
	Offset    Vec2 // where the first frame begins, from the top left corner of the image, in pixels
	Gap       Vec2 // the space between two frames, in pixels
	// Filter is how the image is drawn larger than it is: crisp keeps its pixels, and smooth
	// blends them. Empty is the Filter of the game.
	Filter     Filter
	Origin     Origin       // what part of a frame is at the position of a sprite; empty for the center
	DrawOffset Vec2         // how far a sprite or a tile is drawn from where it would be, in pixels
	Animations []Animation  // rows of frames that play one after the other
	Groups     []FrameGroup // for maps: which tiles are walls, water and so on
}

// Origin is the part of a frame that is at the position of a sprite.
type Origin string

const (
	OriginCenter Origin = "center"
	OriginBottom Origin = "bottom" // the middle of the lower edge, where a figure has its feet
)

// Choices are what an Origin in data can be.
func (o Origin) Choices() []string { return []string{string(OriginCenter), string(OriginBottom)} }

// TileGroupTable is the name of the DataTable that every game has its groups of tiles in.
const TileGroupTable TableName = "tilegroups"

// TileGroup is what tiles of maps have in common, such as being a wall. Its key says it all.
// Which tiles are in it is up to each Sheet.
type TileGroup struct{}

// FrameGroup says which frames of a Sheet are in a TileGroup.
type FrameGroup struct {
	Group  TileGroupRef
	Frames []int // the frames of the sheet that are in the group, counted from 0
}

// InGroup says if a frame is in a group.
func (s *Sheet) InGroup(frame int, group TileGroupRef) bool {
	for _, g := range s.Groups {
		if g.Group == group {
			if slices.Contains(g.Frames, frame) {
				return true
			}
		}
	}
	return false
}

// Moving returns the frame that a tile shows some seconds after the start of the
// scene. If an animation begins with its frame, it plays, unless it is for Once.
func (s *Sheet) Moving(frame int, seconds float64) int {
	if a := s.moving(frame); a != nil {
		return frame + int(seconds*a.Rate+1e-9)%a.Frames
	}
	return frame
}

// IsMoving says if a tile with this frame is animated.
func (s *Sheet) IsMoving(frame int) bool { return s.moving(frame) != nil }

func (s *Sheet) moving(frame int) *Animation {
	for i := range s.Animations {
		if a := &s.Animations[i]; a.First == frame && a.Frames > 1 && a.Rate > 0 && !a.Once {
			return a
		}
	}
	return nil
}

// Filter is how an image is drawn larger than it is.
type Filter string

const (
	NoFilter Filter = ""       // is for an image that uses the one of the game
	Crisp    Filter = "crisp"  // keeps its pixels, for pixel art
	Smooth   Filter = "smooth" // blends them, for detailed pictures
)

// Choices are what a Filter in data can be.
func (f Filter) Choices() []string { return []string{string(Crisp), string(Smooth)} }

// Animation is a row of frames in a Sheet that belong together.
type Animation struct {
	Name   string  // what sprites and scripts call it
	First  int     // the frame of the sheet that the animation begins with, counted from 0
	Frames int     // how many frames the animation has
	Rate   float64 // frames per second; 0 to stand still
	Once   bool    // the animation stays on its last frame, instead of starting over
	// Directions is how many sides it can be seen from. Each has a row of the sheet,
	// one below the other from First. Which is which is up to the game.
	Directions int
}

// Animation returns the one of its animations that a reference points to, or false if there is
// none.
func (s *Sheet) Animation(ref AnimationRef) (Animation, bool) {
	for _, a := range s.Animations {
		if a.Name == ref.own() {
			return a, true
		}
	}
	return Animation{}, false
}

// Grid returns how many frames there are beside and below each other in an image of
// a size, in pixels. If not even one fits, both are 0.
func (s *Sheet) Grid(size image.Point) (columns, rows int) {
	frame := s.frameSize(size)
	columns = fitting(size.X, frame.X, int(s.Offset.X), int(s.Gap.X))
	rows = fitting(size.Y, frame.Y, int(s.Offset.Y), int(s.Gap.Y))
	if columns == 0 || rows == 0 {
		return 0, 0
	}
	return columns, rows
}

// frameSize returns the size of a frame in an image of a size.
func (s *Sheet) frameSize(size image.Point) image.Point {
	if s.FrameSize == (Vec2{}) {
		return size.Sub(image.Pt(int(s.Offset.X), int(s.Offset.Y)))
	}
	return image.Pt(int(s.FrameSize.X), int(s.FrameSize.Y))
}

// fitting returns how many frames fit in one direction of an image.
func fitting(length, frame, offset, gap int) int {
	if frame <= 0 || offset < 0 || gap < 0 || frame > length-offset {
		return 0
	}
	return 1 + (length-offset-frame)/(frame+gap)
}

// Cut returns where a frame is in an image of a size, or false if it is not in it.
func (s *Sheet) Cut(frame int, size image.Point) (image.Rectangle, bool) {
	columns, rows := s.Grid(size)
	if frame < 0 || frame >= columns*rows {
		return image.Rectangle{}, false
	}
	one := s.frameSize(size)
	corner := image.Pt(
		int(s.Offset.X)+frame%columns*(one.X+int(s.Gap.X)),
		int(s.Offset.Y)+frame/columns*(one.Y+int(s.Gap.Y)))
	return image.Rectangle{Min: corner, Max: corner.Add(one)}, true
}

// Shown returns the part of an image of a size that a sprite with this sheet shows,
// or false if that is nothing. A direction that is not there counts as the first,
// and so does a frame.
func (s *Sheet) Shown(sprite *Sprite, size image.Point) (image.Rectangle, bool) {
	columns, rows := s.Grid(size)
	first, frames := 0, columns*rows
	if sprite.Animation.IsSet() {
		a, ok := s.Animation(sprite.Animation)
		if !ok {
			return image.Rectangle{}, false
		}
		first, frames = a.First, a.Frames
		if sprite.Direction > 0 && sprite.Direction < a.Directions {
			first += sprite.Direction * columns
		}
	}
	if sprite.Frame > 0 && sprite.Frame < frames {
		if part, ok := s.Cut(first+sprite.Frame, size); ok {
			return part, true
		}
	}
	return s.Cut(first, size)
}

// Fits says why there are no frames in an image of a size, or nil if there are.
func (s *Sheet) Fits(size image.Point) error {
	if columns, _ := s.Grid(size); columns == 0 {
		return fmt.Errorf("a frame of %v by %v does not fit in %s, which is %d by %d", s.FrameSize.X, s.FrameSize.Y, s.Image, size.X, size.Y)
	}
	return nil
}

// Check says which frames are not there that a sprite with this sheet needs, if the
// image has a size.
func (s *Sheet) Check(sprite *Sprite, size image.Point) error {
	if err := s.Fits(size); err != nil {
		return err
	}
	columns, rows := s.Grid(size)
	first, last := sprite.Frame, sprite.Frame
	if a, ok := s.Animation(sprite.Animation); ok {
		first = a.First
		last = first + max(a.Directions-1, 0)*columns + max(a.Frames-1, 0)
	}
	for _, frame := range []int{first, last} {
		if frame < 0 || frame >= columns*rows {
			return fmt.Errorf("there is no frame %d in the sheet %q: its frames are 0 to %d", frame, sprite.Shown(), columns*rows-1)
		}
	}
	return nil
}
