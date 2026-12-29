package editortest

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// previewUnit is how many pixels a unit has in a preview.
const previewUnit = 16

// InPreview is a place in the preview of an entry, in units from its middle.
func InPreview(x, y float64) Target {
	preview := named("Preview")
	return Target{text: fmt.Sprintf("%v, %v in the preview", x, y), find: func(e *Editor, nodes []node) (spot, string) {
		found, problem := preview.find(e, nodes)
		if problem != "" {
			return spot{}, problem
		}
		b := found.at.VisibleBounds
		return Point("Preview", b.W/2+x*previewUnit, b.H/2+y*previewUnit).find(e, nodes)
	}}
}

// Previews returns the table and key of the entry that the editor shows by itself, such as
// "towers archer", or nothing.
func (g *Game) Previews() (entry string) {
	g.t.Helper()
	g.now(func(r *run) { entry = strings.TrimSpace(r.entry.Table + " " + r.entry.Key) })
	return entry
}

// PreviewsBegun counts how often the editor has asked for a preview, which begins it again.
func (g *Game) PreviewsBegun() (begun int) {
	g.t.Helper()
	g.now(func(r *run) { begun = r.begun })
	return begun
}

// PreviewAround returns what the editor wants to see around the entry in the preview, in units
// from its middle. It is empty if that is only the entry.
func (g *Game) PreviewAround() (around scene.Rect) {
	g.t.Helper()
	g.now(func(r *run) { around = r.entry.Around })
	return around
}

// entryPicture shows an entry of data in the middle.
func (r *run) entryPicture(m protocol.ShowEntry) protocol.EntryPicture {
	parent := scene.Matrix{A: previewUnit, D: previewUnit, X: float64(m.Space.X) / 2, Y: float64(m.Space.Y) / 2}
	return protocol.EntryPicture{Table: m.Table, Key: m.Key, Picture: protocol.Picture{
		Size: m.Space, Screen: m.Space, Scale: 1, Pixels: make([]byte, 4*m.Space.X*m.Space.Y),
		Selected: &protocol.Placement{Entity: "preview", Transform: scene.NewTransform(), Look: scene.Matrix{A: 1, D: 1, X: parent.X, Y: parent.Y}, Parent: parent},
	}}
}
