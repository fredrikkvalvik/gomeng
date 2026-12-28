//go:build !dev

package engine

import "iter"

// newChanges returns files that never change, as those of a finished game.
func newChanges() changes { return fixedImages{} }

type fixedImages struct{}

func (fixedImages) Changed(iter.Seq[string]) []string { return nil }
