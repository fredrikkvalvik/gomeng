//go:build dev

package engine

import "github.com/fredrikkvalvik/gomeng/engine/filewatch"

// newChanges watches the images, so that a changed one can be loaded again.
func newChanges() changes { return filewatch.NewFiles() }
