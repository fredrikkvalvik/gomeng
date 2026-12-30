package api

// Sprite draws an image, or one frame of a sheet, centred on the entity. It is
// a component, and scripts can read and change it.
type Sprite struct {
	Image ImageRef `optional:"true"` // path of a PNG file in the game's directory, to show all of it
	Sheet SheetRef `optional:"true"` // where the frames are; if it is set, Image does not count

	// Animation is the one that plays. If it is set, Sheet does not count, because it has one
	// of its own. Without it, the sprite stands still. Play starts one from its beginning;
	// setting it here keeps the Frame.
	Animation AnimationRef `optional:"true"`
	Direction int          // the row of an animation with Directions, from 0; if it is not there, the first
	Frame     int          // the one to show, counted from the start of the animation or of the sheet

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
// the same one over, set Frame to 0.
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
