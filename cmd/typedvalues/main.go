// Typedvalues finds text where a value should have a type of its own, so that the compiler can
// tell an entity from a file. It is for people who work on the engine: go vet runs it, as a part
// of mise run lint.
package main

import "golang.org/x/tools/go/analysis/unitchecker"

// following is what follows the rules: files, and folders with all files in them. It only gets
// longer.
var following = []string{
	"editor/player",
	"editor/session/entities.go",
	"editor/session/export.go",
	"editor/session/game.go",
	"editor/session/history.go",
	"editor/session/parts.go",
	"editor/session/pictures.go",
	"editor/session/scenefile.go",
	"editor/ui/colors.go",
	"editor/ui/toolmarks.go",
	"engine/api/action.go",
	"engine/api/color.go",
	"engine/api/names.go",
	"engine/data/data.go",
	"engine/data/edit.go",
	"engine/data/path.go",
	"engine/data/uses.go",
	"engine/draw",
	"engine/editing.go",
	"engine/editorlink/log_dev.go",
	"engine/filekind",
	"engine/focus.go",
	"engine/keyboard.go",
	"engine/libffi",
	"engine/pathfind",
	"engine/paths",
	"engine/pointer.go",
	"engine/scene/component.go",
	"engine/scene/edit.go",
	"engine/scene/edit_placed.go",
	"engine/scene/edit_structure.go",
	"engine/scene/names.go",
	"engine/scene/new3d.go",
	"engine/scene/redirect.go",
	"engine/script/brought.go",
	"engine/script/curve.go",
	"engine/script/find.go",
	"engine/script/keyboard.go",
	"engine/space",
	"engine/space.go",
	"engine/tint.go",
	"engine/window/input.go",
	"packages/camera",
	"packages/input",
	"packages/view",
	"project/files.go",
	"project/newgame",
	"project/references.go",
}

func main() { unitchecker.Main(checker(following)) }
