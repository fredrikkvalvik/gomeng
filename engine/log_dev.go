//go:build dev

package engine

import "github.com/fredrikkvalvik/gomeng/engine/api"

// keepLog does nothing: whoever makes the game sees the log in the terminal or the
// editor.
func keepLog(string, api.GameSettings) error { return nil }
