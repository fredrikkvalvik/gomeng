package filewatch

import (
	"iter"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Files watches single files of the game that runs here, for a loop that must not wait.
type Files struct {
	polled time.Time
	files  map[paths.InGame]*file
}

// file has the stamps of a file: the one that counts, and that of the last poll.
type file struct{ seen, previous string }

// NewFiles returns a watcher that knows no files yet. Create it before reading any.
func NewFiles() *Files { return &Files{polled: time.Now(), files: map[paths.InGame]*file{}} }

// Changed returns those of the files that have been written, removed or put there
// since the last time, once they have been still for a moment. Call it as often as
// you like: it only looks now and then.
func (f *Files) Changed(files iter.Seq[paths.InGame]) (changed []paths.InGame) {
	last := f.polled
	if time.Since(last) < pollInterval {
		return nil
	}
	f.polled = time.Now()
	for path := range files {
		stamp, written := stampOf(path.OnDisk(paths.Here))
		known := f.files[path]
		if known == nil {
			known = &file{seen: stamp, previous: stamp}
			if written.After(last) {
				known.seen = "" // it may have been read before that
			}
			f.files[path] = known
		}
		if stamp != known.seen && stamp == known.previous {
			known.seen = stamp
			changed = append(changed, path)
		}
		known.previous = stamp
	}
	return changed
}
