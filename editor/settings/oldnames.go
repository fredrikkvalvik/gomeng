package settings

import (
	"maps"
	"slices"
	"strings"
)

// oldNames are what settings and tables were called before, and what they are called now. Files can
// have both, and a file gets the new ones when the editor writes it. A * at the end stands for the
// same text in both names.
var oldNames = map[Name]Name{
	"code-command":           "code_command",
	"update-unfocused":       "update_unfocused",
	"snapping.step-3d":       "snapping.step_3d",
	"overlays.hide-pictures": "overlays.hide_pictures",
	"panels of *":            "workbenches.*",
}

// rename gives the settings of a file the names that they have now.
func rename(keys map[string]any) {
	for old, now := range oldNames {
		start, isFamily := strings.CutSuffix(string(old), anyName)
		if !isFamily {
			move(keys, old.parts(), now.parts())
			continue
		}
		table := now.parts()[:len(now.parts())-1]
		for _, name := range slices.Collect(maps.Keys(keys)) {
			if text, ok := strings.CutPrefix(name, start); ok {
				move(keys, []string{name}, append(slices.Clone(table), text))
			}
		}
	}
}

// move takes what is at a path to another one. Each setting that is there already counts.
func move(keys map[string]any, from, to []string) {
	is, ok := find(keys, from)
	if !ok {
		return
	}
	if table, ok := is.(map[string]any); ok {
		for _, name := range slices.Collect(maps.Keys(table)) {
			move(keys, append(slices.Clone(from), name), append(slices.Clone(to), name))
		}
	} else if !isTaken(keys, to) {
		put(keys, to, is)
	}
	drop(keys, from)
}

// isTaken says if something is at a path, or a value is where it needs a table.
func isTaken(keys map[string]any, path []string) bool {
	for i := range path {
		is, ok := find(keys, path[:i+1])
		if _, isTable := is.(map[string]any); ok && (!isTable || i == len(path)-1) {
			return true
		}
	}
	return false
}
