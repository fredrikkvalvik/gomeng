package keeper // want `this file has no plain strings now: take it out of plainStrings`

import "game/zoo"

// This file is among those that may have a plain string, but it has none.
func clean() zoo.Animal { return zoo.Tiger }
