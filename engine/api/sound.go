package api

// Sound is a sound that a script plays, and how. Volume must be set: without it
// the sound is silent.
type Sound struct {
	File   SoundRef `optional:"true"` // path of a WAV or OGG file in the game's directory; empty for none
	Volume float64  // from 0 to 1
	Pitch  float64  // 2 is twice as high and as fast; from 0.25 to 4, and 1 if left out
	Pan    float64  // from -1, only on the left, to 1, only on the right
	Group  string   // sounds that SetGroupVolume changes together
	Fade   float64  // seconds it takes to come in, and to go away when it is stopped

	// From is how many seconds into the file it begins.
	From float64
	// Loop makes it play over and over, until it is stopped or its entity or scene
	// goes. In a pause it stands still, unless the entity is Realtime.
	Loop bool
	// LoopFrom is how many seconds into the file a Loop starts over. What is before
	// is heard only once.
	LoopFrom float64
}
