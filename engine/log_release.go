//go:build !dev

package engine

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"runtime"
	"runtime/debug"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const logFile, logBefore paths.OnDisk = "log.txt", "log-before.txt"

// keepLog writes the log to a file in the directory where the game stores things as well, with the
// crash if there is one, so that a player can send it. The one of the time before
// stays, because a player may have started the game again.
func keepLog(dir paths.OnDisk, settings api.GameSettings) error {
	if !dir.IsSet() {
		return nil // the game has no PlayerFolder
	}
	if err := os.MkdirAll(string(dir), 0o755); err != nil {
		return err
	}
	path := string(dir.Join(logFile))
	if err := os.Rename(path, string(dir.Join(logBefore))); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	// The file comes first: a Windows game has no terminal, so writing there fails.
	log.SetOutput(io.MultiWriter(file, os.Stderr))
	fmt.Fprintf(file, "%s, version %d, code %s, %s/%s\n", settings.Title, settings.Version, codeVersion(), runtime.GOOS, runtime.GOARCH)
	return debug.SetCrashOutput(file, debug.CrashOptions{})
}

// codeVersion returns the commit that the game was built from, as far as Go knows it.
func codeVersion() string {
	var commit, changed string
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, s := range info.Settings {
			switch {
			case s.Key == "vcs.revision":
				commit = s.Value
			case s.Key == "vcs.modified" && s.Value == "true":
				changed = " with changes"
			}
		}
	}
	return cmp.Or(commit, "unknown") + changed
}
