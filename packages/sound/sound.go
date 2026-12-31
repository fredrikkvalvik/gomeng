// Package sound plays sounds and music. A game loads it in Host:
//
//	script.NewHost(sound.New())
//
// Scripts play what they want to be heard:
//
//	sound.Play(ctx, b.Wings)
//
// The component Music plays a file over and over, and Buttons gives a sound to buttons.
package sound

import (
	"fmt"
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.RegisterComponent(func() Music { return Music{Volume: 1} }, script.WithIcon(icon.Music))
	script.RegisterComponent(func() Buttons { return Buttons{} }, script.WithIcon(icon.Volume2))
	script.Compile(New, Play, Start, Get, Set, Stop, Volume, SetVolume, Sound{}, Music{}, Buttons{})
}

// Music plays a file over and over while its scene runs. If the next scene has the same
// music, it goes on; otherwise one fades into the other. That in the current scene comes
// before that in the global one.
type Music struct {
	File   script.SoundRef // the music to play: a WAV or OGG file
	Volume float64         `least:"0" most:"1"` // how loud the music is: 0 is silent, and 1 is as loud as the file
}

// Buttons gives a sound to all buttons on and below its entity. One in the global scene counts
// for the whole game, except for buttons that have a closer one.
type Buttons struct {
	Pressed script.SoundRef // what a button sounds like when it is pressed: a WAV or OGG file
}

// Sound is a sound to Start, and how. Numbers that are outside of what they can be count as
// the closest one that is not.
type Sound struct {
	File   script.SoundRef `optional:"true"` // a WAV or OGG file; empty for none
	Volume float64         // how loud it is, from 0 to 1; without it the sound is silent
	Pitch  float64         // how high and fast it is, from 0.25 to 4: 2 is twice as high and as fast, and 1 if left out
	Pan    float64         // where it is heard, from -1, only on the left, to 1, only on the right
	Fade   float64         // how many seconds it takes to come in, and to go away when it is stopped
	Music  bool            // it is music, so the player's volume for music counts

	// From is how many seconds into the file it begins.
	From float64
	// Loop makes it play over and over, until it is stopped or its entity or scene goes. In a
	// pause it stands still, unless the entity is Realtime.
	Loop bool
	// LoopFrom is how many seconds into the file a Loop starts over. What is before is heard
	// only once.
	LoopFrom float64
}

// New returns what a game gives to script.NewHost.
func New() script.Loader { return script.NewLoader(func() *Mixer { return newMixer() }) }

// Play plays a file once. When many of the same are played at once, only some are heard.
func Play(on script.Subject, file script.SoundRef) { Start(on, Sound{File: file, Volume: 1}) }

// Start plays a sound and returns its ID. The ID is empty if there are so many sounds already
// that this one would not be heard. A Loop belongs to the entity that starts it.
func Start(on script.Subject, s Sound) (id string) {
	checkNumbers(s)
	return mixerOf(on).start(on, s)
}

// Get returns a sound that plays, or false if it is over.
func Get(in script.InGame, id string) (Sound, bool) {
	if v := mixerOf(in).find(id); v != nil {
		return v.Sound, true
	}
	return Sound{}, false
}

// Set changes the volume, pitch, side and fade of a sound that plays, and if it is music.
func Set(in script.InGame, id string, s Sound) {
	checkNumbers(s)
	if v := mixerOf(in).find(id); v != nil {
		s.File, s.From, s.Loop, s.LoopFrom = v.Sound.File, v.Sound.From, v.Sound.Loop, v.Sound.LoopFrom
		v.Sound = s.within(v.Until)
	}
}

// Stop ends a sound, as slowly as its Fade says.
func Stop(in script.InGame, id string) {
	if v := mixerOf(in).find(id); v != nil {
		v.leave()
	}
}

// Volume returns the player's settings for how loud sounds and music are, from 0 to 1.
func Volume(in script.InGame) (sounds, music float64) {
	v := mixerOf(in).volume
	return v.Sounds, v.Music
}

// SetVolume changes them. They are kept until the next time the game runs.
func SetVolume(in script.InGame, sounds, music float64) {
	checkNumber("the volume", sounds)
	checkNumber("the volume of the music", music)
	mixerOf(in).volume = levels{script.Clamp(sounds, 0, 1), script.Clamp(music, 0, 1)}
}

// within returns the sound with what was left out filled in, and with all numbers in their
// limits. The file has some seconds.
func (s Sound) within(seconds float64) Sound {
	if s.Pitch == 0 {
		s.Pitch = 1
	}
	s.Volume, s.Pitch, s.Pan = script.Clamp(s.Volume, 0, 1), script.Clamp(s.Pitch, 0.25, 4), script.Clamp(s.Pan, -1, 1)
	s.Fade, s.From, s.LoopFrom = max(s.Fade, 0), script.Clamp(s.From, 0, seconds), script.Clamp(s.LoopFrom, 0, seconds)
	if seconds-s.LoopFrom < shortest {
		s.LoopFrom = 0
	}
	return s
}

func checkNumbers(s Sound) {
	checkNumber("the Volume", s.Volume)
	checkNumber("the Pitch", s.Pitch)
	checkNumber("the Pan", s.Pan)
	checkNumber("the Fade", s.Fade)
	checkNumber("From", s.From)
	checkNumber("LoopFrom", s.LoopFrom)
}

func checkNumber(what string, number float64) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		panic(fmt.Sprintf("sound: %s is %v", what, number))
	}
}
