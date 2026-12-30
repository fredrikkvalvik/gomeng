package api

// Voice is a sound that is to be heard, at the place in its file where it is now. A system
// returns a list of them from Sounds.
type Voice struct {
	// ID stays the same for as long as the sound is heard, also over a reload. No other voice
	// has it, not even one of another system, so take a random one, such as rand.Text().
	ID   string
	File SoundRef
	// At is how many seconds into the file it is. The engine starts there, and then plays on
	// by itself. A sound that leaves the list at the end of its file is heard to its end, and
	// any other stops.
	At       float64
	Loop     bool    // after its end it goes on from LoopFrom
	LoopFrom float64 // seconds
	Volume   float64 // from 0 to 1
	Pitch    float64 // 2 is twice as high and as fast; from 0.25 to 4
	Pan      float64 // from -1, only on the left, to 1, only on the right
	Held     bool    // it stands still
}
