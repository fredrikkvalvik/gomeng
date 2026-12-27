//go:build dev

package engine

import "github.com/fredrikkvalvik/gomeng/engine/filewatch"

// newImageFiles watches the images, so that a changed one can be loaded again.
func newImageFiles() imageFiles { return filewatch.NewFiles() }
