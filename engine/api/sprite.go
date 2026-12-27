package api

import "fmt"

// Sprite draws an image, or one frame of a sheet, centred on the entity. It is
// a component, and scripts can read and change it.
//
// A sheet is an image with frames of the same size, counted from 0, row by row
// from the top left.
type Sprite struct {
	Image string // path of a PNG file in the game's directory
	// FrameSize is the size of a frame, in pixels. If it is 0 and 0, the whole
	// image is the only frame.
	FrameSize Vec2
	First     int // the frame in the sheet from which the others are counted
	Frame     int // the one to show, counted from First

	// Frames and Rate let the sprite play by itself, from First. It does so if
	// there is more than one frame and the rate is above 0.
	Frames int
	Rate   float64 // frames per second
	Once   bool    // stay on the last frame instead of starting over

	since float64 // seconds that Frame has been shown while it plays
}

// Advance plays dt seconds.
func (s *Sprite) Advance(dt float64) {
	if s.Frames <= 1 || s.Rate <= 0 {
		return
	}
	s.since += dt
	// A little early is better than a frame that comes late by rounding.
	passed := int(s.since*s.Rate + 1e-9)
	s.since -= float64(passed) / s.Rate
	if s.Frame += passed; s.Frame < s.Frames {
		return
	}
	if s.Once {
		s.Frame, s.since = s.Frames-1, 0
	} else {
		s.Frame %= s.Frames
	}
}

// Check says what is wrong with a sprite whose image has a size in pixels.
func (s *Sprite) Check(width, height int) error {
	w, h := int(s.FrameSize.X), int(s.FrameSize.Y)
	if w == 0 && h == 0 {
		w, h = width, height
	}
	if w <= 0 || h <= 0 || w > width || h > height {
		return fmt.Errorf("a frame of %v by %v does not fit in %s, which is %d by %d", s.FrameSize.X, s.FrameSize.Y, s.Image, width, height)
	}
	count := (width / w) * (height / h)
	last := s.First + max(s.Frame, s.Frames-1)
	if s.First < 0 || s.Frame < 0 || last >= count {
		return fmt.Errorf("there is no frame %d in %s: its frames are 0 to %d", max(last, s.First), s.Image, count-1)
	}
	return nil
}
