package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Touched is sent by the hero to a thing that it touches, on every update for as
// long as it does.
type Touched struct {
	Hero    string // an ID
	Falling bool   // the hero is not on its way up
	OnTop   bool   // the hero comes down on it
}

// Hurt is sent to the hero by what it must not touch.
type Hurt struct{}

// Bounced is sent to the hero by what throws it up.
type Bounced struct{ Speed float64 } // units per second

// CoinTaken is announced by a coin when the hero gets it.
type CoinTaken struct{}

// CheckpointReached is announced by a checkpoint that was not reached before.
type CheckpointReached struct{ At script.Vec2 }

// GoalReached is announced when the hero is at the end of the level.
type GoalReached struct{}

// HeroDied is announced by the hero.
type HeroDied struct{}

// HeroReturned is announced when there is another life. The hero goes back to
// its checkpoint.
type HeroReturned struct{}

// RunBegun is announced when the player starts from the beginning.
type RunBegun struct{}

// LevelBegun is announced by a new level, with how many coins there are in it.
type LevelBegun struct{ Coins int }

// RunAsked is announced by who wants to know how the run is going.
type RunAsked struct{}

// RunChanged is announced when something about the run changes or is asked for.
type RunChanged struct {
	Lives   int
	Coins   int
	Most    int // the coins there have been so far
	Deaths  int
	Seconds float64
}

// SceneAsked is announced by who wants to go to another scene.
type SceneAsked struct{ Scene script.SceneRef }

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// Said tells a banner what to show.
type Said struct{ Words string }

// The rest are for a script itself, when something it waits for is due.

// SaveDue is when the game is to be saved.
type SaveDue struct{}

// ReturnDue is when the hero has been dead for long enough.
type ReturnDue struct{}

// LeaveDue is when a level is over.
type LeaveDue struct{}

// FadeDue is when a banner has been read.
type FadeDue struct{}

// ButtonsDue is when the buttons of the results can be pressed.
type ButtonsDue struct{}
