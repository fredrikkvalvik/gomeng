package data

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// BlockKind returns the kind of a block, or false if none with its name fits the shape.
func BlockKind(types api.Types, shape api.Shape, block api.Value) (api.BlockKind, bool) {
	kinds := types.Blocks[shape.Block-1].Kinds
	at := slices.IndexFunc(kinds, func(k api.BlockKind) bool { return k.Name == value.KindOf(block) })
	if at < 0 {
		return api.BlockKind{}, false
	}
	return kinds[at], true
}

// withoutKind returns the fields of a block that are its own.
func withoutKind(fields []api.Field) []api.Field {
	return slices.DeleteFunc(slices.Clone(fields), func(f api.Field) bool { return f.Name == api.BlockKindField })
}
