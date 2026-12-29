package ui

import (
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	hintTimes = 2               // how often the editor says how to look around
	hintTime  = 8 * time.Second // how long each time
)

// viewHint says how to look around: for a moment, the first times that the editor is used,
// and never again once the user has done it. It is for the UI thread only.
type viewHint struct {
	on    *fluidui.Property[bool]
	ends  time.Time // zero until somebody can see it
	times int       // how often it was shown
	keep  func(times int)
}

func newViewHint() *viewHint {
	return &viewHint{on: fluidui.NewProperty(true), keep: func(int) {}}
}

// load takes over how often it was shown before, and what remembers that.
func (h *viewHint) load(times int, keep func(int)) {
	h.times, h.keep = times, keep
	h.on.Set(times < hintTimes)
}

// seen is called again and again while there is a view on the screen.
func (h *viewHint) seen(now time.Time) {
	switch {
	case !h.on.Get():
	case h.ends.IsZero():
		h.ends = now.Add(hintTime)
		h.times++
		h.keep(h.times)
	case now.After(h.ends):
		h.on.Set(false)
	}
}

// learned is called when the user has zoomed or moved.
func (h *viewHint) learned() {
	h.on.Set(false)
	if h.times < hintTimes {
		h.times = hintTimes
		h.keep(h.times)
	}
}
