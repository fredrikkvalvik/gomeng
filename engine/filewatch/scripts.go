package filewatch

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
)

// ScriptDirs returns the directories with code that a dev build interprets: the
// scripts of the game in dir, and the game's other packages that they import.
// While these cannot be read, it is only the scripts.
func ScriptDirs(ctx context.Context, dir string) []string {
	list := exec.CommandContext(ctx, "go", "list", "-e", "-deps", "-tags", "dev", "-f", "{{if not .Standard}}{{.Dir}}{{end}}", "./scripts")
	list.Dir = dir
	out, err := list.Output()
	all := strings.FieldsFunc(string(out), func(r rune) bool { return r == '\n' })
	if err != nil || len(all) == 0 {
		return []string{filepath.Join(dir, "scripts")}
	}
	// The scripts come last. Go writes the directory in its own way, so compare
	// with that.
	game := filepath.Dir(all[len(all)-1]) + string(filepath.Separator)
	var dirs []string
	for _, d := range all {
		if strings.HasPrefix(d, game) {
			dirs = append(dirs, d)
		}
	}
	return dirs
}
