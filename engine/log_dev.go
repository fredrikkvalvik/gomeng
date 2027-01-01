//go:build dev

package engine

import (
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// keepLog does nothing: whoever makes the game sees the log in the terminal or the
// editor.
func keepLog(paths.OnDisk, api.GameSettings) error { return nil }
