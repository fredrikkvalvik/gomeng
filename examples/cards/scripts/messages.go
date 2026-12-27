package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Dealt tells a new card what it is.
type Dealt struct {
	Name string
	Cost int
}

// Invited is sent by a free field to what is dropped on it.
type Invited struct{ Field string } // an ID

// PlayAsked is announced by a card that has been invited.
type PlayAsked struct {
	Card  string // an ID
	Field string // an ID
	Name  string
	Cost  int
}

// Played is sent to the card and the field when a card has been paid for.
type Played struct{ Name string }

// EnergyChanged is announced when there is more or less energy.
type EnergyChanged struct{ Energy, Most int }

// TurnEnded is announced when the player has had enough.
type TurnEnded struct{}

// CardChosen is announced when the player has taken a new card. The next turn
// begins.
type CardChosen struct{ Card Dealt }

// PauseAsked is announced when the player wants the pause menu.
type PauseAsked struct{}

// HelpAsked is announced when the player wants to know how to play.
type HelpAsked struct{}

// BuildAsked is announced when a card can be paid for, to ask if there is room.
type BuildAsked struct{ Card PlayAsked }

// Built is announced when the card is on its field.
type Built struct{ Card PlayAsked }

// RoadChanged is announced when the way may have changed.
type RoadChanged struct{}

// WayAsked is announced by a goblin that does not know where to go.
type WayAsked struct {
	Goblin string // an ID
	From   script.Vec2
}

// WayFound is the answer: the places to go to, one after the other.
type WayFound struct{ Way []script.Vec2 }

// The rest are for a script itself, when something it waits for is due.

// GoblinDue is when the next goblin comes.
type GoblinDue struct{}

// SaveDue is when the game is to be saved.
type SaveDue struct{}
