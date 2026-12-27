//go:build !dev

package engine

import "iter"

// newImageFiles returns files that never change, as those of a finished game.
func newImageFiles() imageFiles { return fixedImages{} }

type fixedImages struct{}

func (fixedImages) Changed(iter.Seq[string]) []string { return nil }
