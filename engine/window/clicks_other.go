//go:build !darwin

package window

import rl "github.com/gen2brain/raylib-go/raylib"

// watchClicks and clicks are only needed on a Mac.
func watchClicks() {}

func clicks() map[rl.MouseButton]bool { return nil }
