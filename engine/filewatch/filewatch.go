// Package filewatch notices when the files of a game change. It polls, which needs
// no dependency and works the same everywhere.
package filewatch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const pollInterval = 100 * time.Millisecond

// Watcher watches the files directly in some directories, but not Go tests.
type Watcher struct {
	ext   string
	dirs  []paths.OnDisk
	seen  string
	every time.Duration // how often it looks while nothing changes
}

// New returns a watcher of files whose names end in ext. It compares with how they
// are now, so create it before reading them.
func New(ext string, dirs ...paths.OnDisk) *Watcher {
	w := &Watcher{ext: ext, dirs: dirs, every: pollInterval}
	w.seen = w.stamp()
	return w
}

// Every sets how often the watcher looks for a change, and returns it. Many files are a lot of
// work ten times a second.
func (w *Watcher) Every(d time.Duration) *Watcher {
	w.every = d
	return w
}

// Wait blocks until a file has been added, removed or written since New or the
// last Wait, and the files have then been still for a moment: editors often
// write a file several times per save. It returns false if ctx ends first.
func (w *Watcher) Wait(ctx context.Context) bool {
	previous := w.seen
	for {
		pause := w.every
		if previous != w.seen {
			pause = pollInterval // only until the files are still
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(pause):
		}
		now := w.stamp()
		if now != w.seen && now == previous {
			w.seen = now
			return true
		}
		previous = now
	}
}

// stamp changes whenever a file does.
func (w *Watcher) stamp() string {
	var b strings.Builder
	for _, dir := range w.dirs {
		files, _ := filepath.Glob(filepath.Join(string(dir), "*"+w.ext))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			if stamp, _ := stampOf(paths.NewOnDisk(f)); stamp != "" {
				fmt.Fprintln(&b, f, stamp)
			}
		}
	}
	return b.String()
}

// stampOf returns a text that changes whenever a file does, and when that was. It is
// empty if the file is not there.
func stampOf(path paths.OnDisk) (stamp string, changed time.Time) {
	info, err := os.Stat(string(path))
	if err != nil {
		return "", changed
	}
	return fmt.Sprint(info.Size(), info.ModTime().UnixNano()), info.ModTime()
}
