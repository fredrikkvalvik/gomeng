package keeper

import "game/zoo"

// This file is among those that may have a plain string, and nothing else.
func other(name string) zoo.Animal {
	if name == "" {
		return zoo.Animal(name) // want `conversion to zoo.Animal: use a constant or a constructor of that type`
	}
	return "lion" // want `text used as zoo.Animal: use a constant or a constructor of that type`
}
