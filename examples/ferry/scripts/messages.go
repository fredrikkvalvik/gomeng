package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Moored is sent by the boat to itself, on every update in which it is so slow and so
// close to a jetty that people can get on and off.
type Moored struct{ Port Port }

// SeaKnown is announced when the day begins.
type SeaKnown struct{ Ports []Port }

// WaitersChanged is announced when somebody comes, or has got on the boat.
type WaitersChanged struct{ Waiters []Waiter }

// Come tells a new figure who it is. It waits at the isle where the trip begins.
type Come struct {
	Trip  script.Ref[Trip]
	Port  Port
	Ahead int // how many wait there already
}

// GoOnBoard tells somebody who waits to get on the boat.
type GoOnBoard struct{}

// GoAshore tells a new figure who it is. It gets off the boat, and leaves.
type GoAshore struct {
	Trip script.Ref[Trip]
	Port Port
}

// Boarded is announced by somebody who has got on the boat.
type Boarded struct {
	Trip script.Ref[Trip]
	Who  script.EntityRef
}

// Landed is announced by somebody who is where they wanted to be.
type Landed struct{}

// HullChanged is announced by the boat, also when it begins.
type HullChanged struct{ Hearts int }

// Sunk is announced by the boat when it has hit too much.
type Sunk struct{}

// RidersChanged is announced when somebody gets on or off, and at the beginning.
type RidersChanged struct{ Trips []script.Ref[Trip] }

// DayChanged is announced on every update.
type DayChanged struct {
	Part   float64 // of the day that has gone by, from 0 to 1
	Landed int     // how many people are where they wanted to be
	All    int
}

// DayOver is announced when the game is won or lost.
type DayOver struct {
	Won    bool
	Sunk   bool // that is why it is lost; or else the sun has set
	Landed int
	All    int
	Left   float64 // seconds until the sun would have set
}

// SceneAsked is announced by who wants to go to another scene.
type SceneAsked struct{ Scene script.SceneRef }

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// The rest are for a script itself, when something it waits for is due.

// NextDue is when the next one can get on or off.
type NextDue struct{}

// HintDue is when a hint has been read.
type HintDue struct{}

// ResultDue is when the player has seen how the day ended.
type ResultDue struct{}
