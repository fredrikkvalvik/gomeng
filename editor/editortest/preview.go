package editortest

import (
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is the preview of an entry. It has nothing in it but the entity in its middle,
// which covers a few units, and the handles that a test puts there.

const (
	// previewUnit is how many pixels a unit has in a preview.
	previewUnit = 16
	// previewReach is how far from the middle there is something to see at first, in units.
	previewReach = 4.5
)

// InPreview is a place in a 2D preview, in units from its middle.
func InPreview(x, y float64) Target {
	return inPreview(fmt.Sprintf("%v, %v in the preview", x, y), func(*run, *scene.Eye) (api.Vec2, bool) {
		return api.Vec2{X: x * previewUnit, Y: y * previewUnit}, true
	})
}

// InPreviewWorld is a place in a 3D preview, in metres.
func InPreviewWorld(x, y, z float64) Target {
	return inPreview(fmt.Sprintf("%v, %v, %v in the world of the preview", x, y, z), func(_ *run, eye *scene.Eye) (api.Vec2, bool) {
		if eye == nil {
			return api.Vec2{}, false
		}
		return worldFrom(eye.Place()).See(api.Vec3{X: x, Y: y, Z: z})
	})
}

// inPreview is a place on the game's screen, as the preview of the window shows it now, with
// its eye if it is in 3D.
func inPreview(text string, where func(*run, *scene.Eye) (api.Vec2, bool)) Target {
	preview := named("Preview picture")
	return Target{text: text, find: func(e *Editor, _ []node) (spot, string) {
		nodes := e.inView() // the preview is not in the scope of what is beside it
		found, problem := preview.find(e, nodes)
		if problem != "" {
			return spot{}, problem
		}
		b := found.at.VisibleBounds
		var on api.Vec2
		seen := false
		e.Game.now(func(r *run) {
			var at api.Vec2
			show := r.previews[e.at.preview]
			if at, seen = where(r, show.Eye); !seen {
				return
			}
			if show.Look == nil {
				look, _ := r.previewPicture(show).First.LookAll(screenSize, show.Space, false)
				show.Look = &look
			}
			in := func(at, middle float64, side int, long float64) float64 {
				return ((at-middle)*show.Look.Scale + float64(side)/2) * long / float64(side)
			}
			on = api.Vec2{X: in(at.X, show.Look.Middle.X, show.Space.X, b.W), Y: in(at.Y, show.Look.Middle.Y, show.Space.Y, b.H)}
		})
		if !seen {
			return spot{}, fmt.Sprintf("the preview does not show that, from %+v", e.Game.Preview().Eye)
		}
		return Point("Preview picture", on.X, on.Y).find(e, nodes)
	}}
}

// StretchPreview drags the edge below the preview in the inspector, to make it higher by a
// number of points.
func (e *Editor) StretchPreview(by float64) {
	e.t.Helper()
	at, problem := named("Preview picture").find(e, e.inView())
	if problem != "" {
		e.fail("%s", problem)
	}
	b := at.at.Bounds
	edge, to := spot{x: b.X + b.W/2, y: b.Y + b.H + 0.5}, spot{x: b.X + b.W/2, y: b.Y + b.H + 0.5 + by}
	e.Drag(fixed("the edge below the preview", edge), fixed("another height", to))
}

// Previews returns the table and key of the entry that the editor shows by itself, such as
// "towers archer", or nothing.
func (g *Game) Previews() string {
	g.t.Helper()
	return strings.TrimSpace(g.Preview().Of.Title())
}

// Preview returns what the window that the test is in has asked for last. It is empty if that
// shows no preview.
func (g *Game) Preview() (show protocol.ShowPreview) {
	g.t.Helper()
	g.now(func(r *run) { show = r.previews[g.preview()] })
	return show
}

// ToolsUsed counts how often the editor has asked a tool of the game something.
func (g *Game) ToolsUsed() (used int) {
	g.t.Helper()
	g.now(func(r *run) { used = r.toolsUsed })
	return used
}

// PreviewsBegun counts how often a preview has begun because the editor asked for that.
func (g *Game) PreviewsBegun() (begun int) {
	g.t.Helper()
	g.now(func(r *run) { begun = r.begun })
	return begun
}

// HasInPreviews puts handles in all previews from now on. If one is in 3D, the previews are.
func (g *Game) HasInPreviews(handles ...api.PreviewHandle) {
	g.t.Helper()
	g.now(func(r *run) {
		r.handles = handles
		for _, show := range r.previews {
			g.send(r, []protocol.Message{r.previewPicture(show)})
		}
	})
	g.settle()
}

// previewPicture shows what the editor asks for.
func (r *run) previewPicture(m protocol.ShowPreview) protocol.PreviewPicture {
	far := previewReach * previewUnit
	p := protocol.PreviewPicture{ID: m.ID, Of: m.Of, First: scene.Extent{Screen: scene.Rect{Min: api.Vec2{X: -far, Y: -far}, Max: api.Vec2{X: far, Y: far}}}}
	for _, h := range r.handles {
		for _, moved := range m.Handles {
			if moved.Name == h.Name {
				h = moved
			}
		}
		if h.Is3D {
			p.First = scene.Extent{World: &scene.Box{Min: api.Vec3{X: -previewReach, Z: -previewReach}, Max: api.Vec3{X: previewReach, Y: 2, Z: previewReach}}}
		}
		p.Handles = append(p.Handles, h)
	}
	p.Now = p.First
	first, eye := p.First.LookAll(screenSize, m.Space, false)
	if m.Look == nil {
		m.Look, m.Eye = &first, eye
	}
	p.Picture = protocol.Picture{
		Size: m.Space, Screen: screenSize, Corner: m.Look.Corner(m.Space), Scale: m.Look.Scale, Pixels: make([]byte, 4*m.Space.X*m.Space.Y),
	}
	if m.Eye != nil {
		world := worldFrom(m.Eye.Place())
		p.Picture.Eye, p.Picture.World = true, &world
		return p
	}
	unit := scene.Matrix{A: previewUnit, D: previewUnit}
	p.Picture.Selected = &protocol.Placement{Entity: api.MustEntityID("preview"), Transform: scene.NewTransform(), Look: scene.Matrix{A: 1, D: 1}, Parent: unit}
	return p
}

// HasAHill puts a box in all 3D previews from now on, which tools can put things on.
func (g *Game) HasAHill(hill scene.Box) {
	g.t.Helper()
	g.now(func(r *run) { r.hill = &hill })
}

// previewSurface answers TouchPreview: what is seen of the hill, or else the ground.
func (r *run) previewSurface(m protocol.TouchPreview) (places []api.Vec3) {
	show := r.previews[m.Preview]
	world := r.previewPicture(show).Picture.World
	if world == nil {
		return nil
	}
	eye := show.Eye
	if eye == nil {
		_, eye = r.previewPicture(show).First.LookAll(screenSize, show.Space, false)
	}
	from := eye.Place().Origin()
	for _, at := range m.At {
		_, best, found := world.On(scene.Ground(0), at)
		if r.hill != nil {
			x, y, z := api.Vec3{X: 1}, api.Vec3{Y: 1}, api.Vec3{Z: 1}
			for _, corner := range []api.Vec3{r.hill.Min, r.hill.Max} {
				for _, side := range []scene.Matrix3D{scene.Plane(corner, x, y), scene.Plane(corner, y, z), scene.Plane(corner, z, x)} {
					_, place, ok := world.On(side, at)
					on := scene.Box{Min: place.Sub(api.Vec3{X: 1e-6, Y: 1e-6, Z: 1e-6}), Max: place.Add(api.Vec3{X: 1e-6, Y: 1e-6, Z: 1e-6})}
					if ok && on.Overlaps(*r.hill) && (!found || place.Sub(from).Length() < best.Sub(from).Length()) {
						best, found = place, true
					}
				}
			}
		}
		if found {
			places = append(places, best)
		}
	}
	return places
}
