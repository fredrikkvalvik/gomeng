package session

import (
	"log/slog"
	"maps"
)

// Snapping says where things stop while the user drags them.
type Snapping struct {
	On           bool
	Step, Step3D float64 // between two places, in 2D and in the 3D world; 0 if never chosen
}

// Snapping returns what the user has chosen for the game in a directory, on this computer.
func (w *Workspace) Snapping(dir string) Snapping {
	w.settings.Lock()
	defer w.settings.Unlock()
	return readAs[map[string]Snapping](w.snappingFile)[dir]
}

// KeepSnapping remembers what the user has chosen.
func (w *Workspace) KeepSnapping(dir string, s Snapping) {
	w.settings.Lock()
	defer w.settings.Unlock()
	all := maps.Clone(readAs[map[string]Snapping](w.snappingFile))
	if all == nil {
		all = map[string]Snapping{}
	}
	all[dir] = s
	if err := writeAs(w.snappingFile, all); err != nil {
		slog.Warn("snapping not saved", "error", err) // it counts until the editor closes
	}
}

// HintsShown returns how often the editor has said how to look around, on this computer.
func (w *Workspace) HintsShown() int {
	w.settings.Lock()
	defer w.settings.Unlock()
	return readAs[int](w.hintsFile)
}

// KeepHintsShown remembers that.
func (w *Workspace) KeepHintsShown(times int) {
	w.settings.Lock()
	defer w.settings.Unlock()
	if err := writeAs(w.hintsFile, times); err != nil {
		slog.Warn("not saved that the hint was shown", "error", err) // it only comes again
	}
}
