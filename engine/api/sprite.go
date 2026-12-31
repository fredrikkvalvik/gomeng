package api

// Sprite shows an image, an animation or one frame of a sheet, centered on the entity. The
// Origin and DrawOffset of a sheet can move it from there.
type Sprite struct {
	Image ImageRef `optional:"true"` // a PNG file; ignored if Sheet or Animation is set
	Sheet SheetRef `optional:"true"` // the sheet to show one Frame of; ignored if Animation is set

	Animation AnimationRef `optional:"true"` // the animation to play; empty to stand still
	Direction int          // the row to show of an animation with several Directions, counted from 0
	Frame     int          // the frame to show, counted from 0 at the start of the animation or the sheet

	part float64 // how much of the time for Frame has passed, from 0 to 1
}

// Shown returns the sheet that the sprite shows something of, or none if it shows an image.
func (s *Sprite) Shown() SheetRef {
	if s.Animation.IsSet() {
		return s.Animation.Sheet()
	}
	return s.Sheet
}

// Play starts an animation from its first frame, unless the sprite has it already. To start
// the same one over, set Frame to 0. Setting the field Animation keeps the Frame.
func (s *Sprite) Play(animation AnimationRef) {
	if s.Animation != animation {
		s.Animation, s.Frame, s.part = animation, 0, 0
	}
}

// Advance plays dt seconds of an animation, which is the sprite's own.
func (s *Sprite) Advance(a Animation, dt float64) {
	if a.Frames <= 1 || !(a.Rate > 0) { // so that it is not NaN either
		return
	}
	if s.Frame < 0 || s.Frame >= a.Frames {
		s.Frame, s.part = 0, 0 // the animation has become shorter
	}
	s.part += dt * a.Rate
	// A little early is better than a frame that comes late by rounding.
	passed := int(s.part + 1e-9)
	s.part -= float64(passed)
	if s.Frame += passed; s.Frame < a.Frames {
		return
	}
	if a.Once {
		s.Frame, s.part = a.Frames-1, 0
	} else {
		s.Frame %= a.Frames
	}
}
