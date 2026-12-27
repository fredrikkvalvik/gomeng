package scripts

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
