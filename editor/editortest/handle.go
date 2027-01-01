package editortest

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Where the handles are, in points on the screen. The editor has these numbers too. They are
// here again so that a test notices when a handle is not where a user expects it.
const (
	besideBox   = 6  // from what an entity covers to a handle that changes its size
	aboveBox    = 24 // the same for the one that turns it
	alongArrow  = 28 // from an entity in the 3D world to a place on its arrows, before other handles
	ringRadius  = 96 // of the one that turns it there
	leastRadius = 60 // of the circle in 2D where the pointer turns something
)

// Handle is something next to the selected entity that changes it when it is dragged.
type Handle struct {
	*Scope
	x      *Entity
	name   string
	fields []api.FieldName // that it can change
	now    grasp
}

// grasp is where a handle was when the user took hold of it. The entity moves along with it,
// but the way that a drag goes must not.
type grasp struct {
	by     func(by api.Vec3) (api.Vec2, bool)           // the place of the handle after a move, on the game's screen
	around func(degrees, away float64) (api.Vec2, bool) // for one that turns: a place around the entity
}

// Handles gives the handles to a component of an entity, which it selects: by its type, the name
// of its script, or "Transform", which has them at first.
func (x *Entity) Handles(component string) {
	x.e.t.Helper()
	if !x.IsSelected() {
		x.Select()
	}
	x.ask(func(_ *run, in *scene.Entity) {
		for _, c := range in.Components {
			if s, ok := c.Data.(*scene.Script); ok && string(s.Name) == component {
				component = "Script: " + component
				return
			}
		}
	})
	x.e.scrollTo(x.e.inspector(), component)
	x.e.inspector().Click(component)
}

// Handle is a handle of an entity, which it selects. The names are
//
//   - "turn"
//   - "left", "right", "top" and "bottom" for the sides of what it covers, and in the 3D world
//     also "front" and "back"; and all of a corner, such as "top left" or "top right front"
//   - "move", "along X", "along Y" and "along Z" in the 3D world
//
// The gizmo of a setting has no name here: it is at a place in the scene, see At.
func (x *Entity) Handle(name string, test func(handle *Handle)) {
	x.e.t.Helper()
	if !x.IsSelected() {
		x.Select()
	}
	h := &Handle{Scope: x.e.Scope, x: x, name: name}
	h.take()
	x.e.enter(name, func() { test(h) })
}

// take finds where the handle is now.
func (h *Handle) take() {
	h.x.e.t.Helper()
	problem := ""
	h.x.ask(func(r *run, in *scene.Entity) {
		at, scale := h.x.e.Game.placementOf(r, in), h.x.e.Game.picture(r).Scale
		switch {
		case at.Outline != nil && at.Outline.Frame != nil:
			problem = h.takeIn3D(at.Outline.Frame, scale)
		case at.Outline != nil && !at.Outline.Seen:
			problem = "the entity is not seen"
		default:
			problem = h.takeFlat(at, scale)
		}
	})
	if problem != "" {
		h.x.e.fail("the handle %q: %s", h.name, problem)
	}
}

// sidesIn returns which sides a name is about, as -1 or 1 for X, Y and Z.
func sidesIn(name string, in3D bool) (sides api.Vec3, ok bool) {
	for word := range strings.FieldsSeq(name) {
		switch {
		case word == "left" || word == "right":
			sides.X = map[string]float64{"left": -1, "right": 1}[word]
		case word == "top" || word == "bottom":
			sides.Y = map[string]float64{"top": -1, "bottom": 1}[word]
			if in3D {
				sides.Y = -sides.Y // there, Y goes up
			}
		case in3D && (word == "back" || word == "front"):
			sides.Z = map[string]float64{"back": -1, "front": 1}[word]
		default:
			return sides, false
		}
	}
	return sides, true
}

// takeFlat is take for what is 2D. scale is how many points there are for a pixel of the game.
func (h *Handle) takeFlat(at *protocol.Placement, scale float64) (problem string) {
	middle := at.Beside(api.Vec2{})
	h.now = grasp{by: func(by api.Vec3) (api.Vec2, bool) { return at.Beside(api.Vec2{X: by.X, Y: by.Y}), true }}
	if h.name == "move" && at.Outline != nil {
		h.fields = []api.FieldName{api.PositionField}
		return ""
	}
	sides, gap := api.Vec3{Y: -1}, float64(aboveBox)
	h.fields = []api.FieldName{api.RotationField}
	if h.name != "turn" {
		var ok bool
		if sides, ok = sidesIn(h.name, false); !ok {
			return "there is no such handle in 2D"
		}
		gap, h.fields = besideBox, []api.FieldName{api.ScaleField, api.SizeField}
	}
	var box scene.Rect
	for i, a := range at.Areas {
		if i == 0 {
			box = a
		}
		box.Min = api.Vec2{X: min(box.Min.X, a.Min.X), Y: min(box.Min.Y, a.Min.Y)}
		box.Max = api.Vec2{X: max(box.Max.X, a.Max.X), Y: max(box.Max.Y, a.Max.Y)}
	}
	corner := at.Seen(box.Min)
	unit := func(x, y float64) api.Vec2 {
		to := at.Seen(api.Vec2{X: box.Min.X + x, Y: box.Min.Y + y})
		long := math.Hypot(to.X-corner.X, to.Y-corner.Y)
		return api.Vec2{X: (to.X - corner.X) / long, Y: (to.Y - corner.Y) / long}
	}
	right, down := unit(1, 0), unit(0, 1)
	on := at.Seen(api.Vec2{X: between(box.Min.X, box.Max.X, sides.X), Y: between(box.Min.Y, box.Max.Y, sides.Y)})
	on.X += gap / scale * (sides.X*right.X + sides.Y*down.X)
	on.Y += gap / scale * (sides.X*right.Y + sides.Y*down.Y)
	h.now.by = func(by api.Vec3) (api.Vec2, bool) { return api.Vec2{X: on.X + by.X, Y: on.Y + by.Y}, true }
	if h.name == "turn" {
		start, long := math.Atan2(on.Y-middle.Y, on.X-middle.X), math.Hypot(on.X-middle.X, on.Y-middle.Y)
		h.now.around = func(degrees, away float64) (api.Vec2, bool) {
			sin, cos := math.Sincos(start + degrees*math.Pi/180)
			away *= max(leastRadius/scale, long)
			return api.Vec2{X: middle.X + cos*away, Y: middle.Y + sin*away}, true
		}
	}
	return ""
}

// between returns the least of something with -1, its middle with 0, and its most with 1.
func between(least, most, side float64) float64 { return (least+most)/2 + side*(most-least)/2 }

// takeIn3D is take for what has a Transform3D.
func (h *Handle) takeIn3D(f *scene.Frame, scale float64) (problem string) {
	point := 1 / (f.Pixels() * scale) // in metres
	from := f.Transform.Position
	h.fields = []api.FieldName{api.PositionField}
	h.now = grasp{by: func(by api.Vec3) (api.Vec2, bool) { return f.Parent.See(from.Add(by)) }}
	switch h.name {
	case "move":
		return ""
	case "along X", "along Y", "along Z":
		from = from.Add(scene.Axes()[h.name[len(h.name)-1]-'X'].Mul(alongArrow * point))
		return ""
	case "turn":
		h.fields = []api.FieldName{api.RotationField}
		h.now.around = func(degrees, away float64) (api.Vec2, bool) {
			sin, cos := math.Sincos(degrees * math.Pi / 180)
			return f.Parent.See(f.Transform.Position.Add(api.Vec3{X: cos, Z: -sin}.Mul(away * ringRadius * point)))
		}
		h.now.by = func(api.Vec3) (api.Vec2, bool) { return h.now.around(0, 1) }
		return ""
	}
	sides, ok := sidesIn(h.name, true)
	if !ok {
		return "there is no such handle in the 3D world"
	}
	h.fields = []api.FieldName{api.ScaleField, api.SizeField}
	b := f.Covers
	on := api.Vec3{X: between(b.Min.X, b.Max.X, sides.X), Y: between(b.Min.Y, b.Max.Y, sides.Y), Z: between(b.Min.Z, b.Max.Z, sides.Z)}
	seen, _ := f.Own.See(on)
	middle, _ := f.Own.See(b.Min.Add(b.Max).Mul(0.5))
	long := math.Hypot(seen.X-middle.X, seen.Y-middle.Y) * scale / besideBox
	from2D := api.Vec2{X: seen.X + (seen.X-middle.X)/long, Y: seen.Y + (seen.Y-middle.Y)/long}
	h.now.by = func(by api.Vec3) (api.Vec2, bool) {
		if by == (api.Vec3{}) {
			return from2D, true
		}
		// The handle is a bit outside of the box. What counts is the closest place to it on the
		// line that it is dragged along.
		before, _ := f.Own.Along(on, by, from2D)
		return f.Own.See(on.Add(by.Mul(before + 1)))
	}
	return ""
}

// At is where the handle is after moving it: in 2D by pixels of the game's screen, and in the 3D
// world by metres along the axes that it goes by.
func (h *Handle) At(by api.Vec3) Target {
	to := h.now.by
	return inScene(fmt.Sprintf("%s by %v", h.name, by), func(*run) (api.Vec2, bool) { return to(by) })
}

// DragBy drags the handle, see At.
func (h *Handle) DragBy(by api.Vec3) {
	h.x.e.t.Helper()
	h.take()
	h.Drag(h.At(api.Vec3{}), h.At(by))
}

// Hold presses on the handle, and keeps the button down for as long as the test runs.
func (h *Handle) Hold(test func(*Drag)) {
	h.x.e.t.Helper()
	h.take()
	h.Scope.Hold(h.At(api.Vec3{}), test)
}

// TurnBy drags the handle around the entity: clockwise in 2D, and in the 3D world as its
// Rotation counts. It ends at a distance from the middle, where the circle of the handle is at 1.
func (h *Handle) TurnBy(degrees, away float64) {
	h.x.e.t.Helper()
	h.take()
	around := h.now.around
	if around == nil {
		h.x.e.fail("it turns nothing")
	}
	h.Drag(h.At(api.Vec3{}), inScene(fmt.Sprintf("%v degrees around, %v away", degrees, away), func(*run) (api.Vec2, bool) {
		return around(degrees, away)
	}))
}

// IsThere says if the editor has the handle: it drags it a little, and presses Escape.
func (h *Handle) IsThere() (is bool) {
	e := h.x.e
	e.t.Helper()
	h.take()
	e.Game.now(func(r *run) { r.shown = nil })
	from := h.At(api.Vec3{})
	h.Scope.Hold(from, func(d *Drag) {
		d.To(Beside(from, 7, 5))
		e.Game.now(func(r *run) {
			is = slices.ContainsFunc(r.shown, func(field api.FieldName) bool { return slices.Contains(h.fields, field) })
		})
		if is {
			e.Press("escape")
		}
		d.To(from) // or else the view would stay turned
	})
	if !h.x.IsSelected() { // it was a click on nothing
		h.x.Select()
	}
	return is
}
