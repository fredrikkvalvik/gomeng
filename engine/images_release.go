//go:build !dev

package engine

import (
	"iter"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// newChanges returns files that never change, as those of a finished game.
func newChanges() changes { return fixedImages{} }

type fixedImages struct{}

func (fixedImages) Changed(iter.Seq[paths.InGame]) []paths.InGame { return nil }
