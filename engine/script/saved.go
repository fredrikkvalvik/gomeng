package script

import "github.com/fredrikkvalvik/gomeng/engine/api"

// GameNotLoaded means that a saved game cannot go on, after a script has called
// LoadGame. The game that runs stays. All scripts get it, and the log says more.
type GameNotLoaded = api.GameNotLoaded
