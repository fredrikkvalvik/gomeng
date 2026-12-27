// Package filewatch notices when Go source files change. It polls, which needs
// no dependency and works the same everywhere.
package filewatch

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const pollInterval = 100 * time.Millisecond

// Watcher watches the Go files directly in some directories, but not their
// tests.
type Watcher struct {
	dirs []string
	seen string
}

// New returns a watcher that compares with the files as they are now, so
// create it before reading them.
func New(dirs ...string) *Watcher {
	w := &Watcher{dirs: dirs}
	w.seen = w.stamp()
	return w
}

// Wait blocks until a file has been added, removed or written since New or the
// last Wait, and the files have then been still for a moment: editors often
// write a file several times per save. It returns false if ctx ends first.
func (w *Watcher) Wait(ctx context.Context) bool {
	previous := w.seen
	for {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(pollInterval):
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
		files, _ := filepath.Glob(filepath.Join(dir, "*.go"))
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			if info, err := os.Stat(f); err == nil {
				fmt.Fprintln(&b, f, info.Size(), info.ModTime().UnixNano())
			}
		}
	}
	return b.String()
}
