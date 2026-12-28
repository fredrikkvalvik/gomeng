package api

// GameNotLoaded means that a saved game cannot go on, after a script has asked for it.
// The game that runs stays. All scripts get it, and the log says more.
type GameNotLoaded struct {
	Name  string // what it was saved as
	Newer bool   // a later version of the game has saved it
}
