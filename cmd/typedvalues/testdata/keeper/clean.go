package keeper // want `this file follows the rules now: take it out of notYet`

import "game/zoo"

// This file is among those that do not follow the rules yet, but it does.
func clean() zoo.Animal { return zoo.Tiger }
