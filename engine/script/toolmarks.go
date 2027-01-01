package script

import (
	"math"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Plane is a flat surface with its own coordinates, for the methods of a Tool that take one.
type Plane = api.Plane

// FacingPlane returns a plane through a place that always faces the user, as the pictures of
// particles do: its X goes to the right and its Y up, also in 2D. A step on it is one unit. It works
// with HandleOn, HandleAlongOn, Turn and LineOn. Only the editor knows where the plane is, so do not
// use its At and Steps.
func FacingPlane(middle Vec3) Plane {
	return Plane{Middle: middle, X: Vec3{X: 1}, Y: Vec3{Y: 1}, Facing: true}
}

// ToolChild is an entity under the one that a tool works on.
type ToolChild = api.ToolChild

// EntityID says which of its Children a tool means.
type EntityID = api.EntityID

// MarkName is the name of something that the user can select: a handle, a spot or a row.
type MarkName = api.MarkName

// NewMarkName returns the name in a text that a tool has put together, such as one with a number.
func NewMarkName(text string) MarkName { return api.NewMarkName(text) }

// Grip is a handle of a tool, and what the user has done with it.
type Grip struct {
	At       Vec2 // where it is now
	Moved    bool // the user drags it, or another one that is selected too, so store At
	Selected bool
	Deleted  bool // the user wants it gone
}

// Grip3D is a Grip in the 3D world.
type Grip3D struct {
	At                       Vec3
	Moved, Selected, Deleted bool
}

// The places of a tool are relative to the entity of the script that it is for. A tool for
// data has them in the preview, relative to its middle.

// In3D says if the tool works in the 3D world. Then use the methods that end in 3D.
func (t *Tool) In3D() bool { return t.call.In3D }

// Handle shows a place that the user can drag.
func (t *Tool) Handle(name MarkName, at Vec2) Grip {
	return flatGrip(t.handle(name, api.ToolMark{Points: []Vec3{{X: at.X, Y: at.Y}}, Plane: &Plane{X: Vec3{X: 1}, Y: Vec3{Y: 1}}}))
}

// Handle3D shows a place in the 3D world that the user can drag.
func (t *Tool) Handle3D(name MarkName, at Vec3) Grip3D {
	return t.handle(name, api.ToolMark{Points: []Vec3{at}})
}

// HandleOver shows a place in the 3D world that the user can drag over what is under the pointer,
// such as a hill, or else over the ground. So something can be put on top of something else. The
// drag goes through what the preview shows by the same name as the handle, with Show3D: that is what
// the user drags. On the side of something steep, At is just inside of it.
func (t *Tool) HandleOver(name MarkName, at Vec3) Grip3D {
	return t.handle(name, api.ToolMark{Points: []Vec3{at}, Over: true})
}

// HandleOn shows a place that the user can drag on a plane. at and the At of the Grip count
// in the steps of the plane, which works in 2D and in 3D. A plane that is seen from its side in 3D
// has no handles, because nobody could drag them. A square handle looks different from the
// others, such as for a corner.
func (t *Tool) HandleOn(name MarkName, on Plane, at Vec2, square bool) Grip {
	return flatGrip(t.handle(name, api.ToolMark{Points: []Vec3{{X: at.X, Y: at.Y}}, Plane: &on, Square: square}))
}

// Turn shows a handle that the user turns around the middle of a plane. angle is its direction in
// degrees, from the X of the plane towards its Y, and radius is how far from the middle it is. If
// the user drags it, Turn returns the new angle, from -180 to 180, and true. That stops at steps,
// which are larger closer to the middle, as when the user turns an entity.
func (t *Tool) Turn(name MarkName, on Plane, angle, radius float64) (turned float64, moved bool) {
	at := Vec2{X: radius}.Rotated(angle)
	g := t.handle(name, api.ToolMark{Points: []Vec3{{X: at.X, Y: at.Y}}, Plane: &on, Turns: true})
	to := flatGrip(g).At
	if !g.Moved || to.Length() == 0 {
		return angle, false
	}
	step := api.TurnStep(to.Length() / radius)
	return math.Round(to.Angle()/step) * step, true
}

// HandleAlong shows an arrow that the user drags along a line, in 2D and in 3D. The line goes from a
// place in a direction, whose length does not matter. far is how far along it the arrow is, and
// HandleAlong returns that as it is now, and if the user drags it. It can be less than 0. A line that
// leads to the user in 3D has no arrow, because nobody could drag it.
func (t *Tool) HandleAlong(name MarkName, from, way Vec3, far float64) (now float64, moved bool) {
	return t.handleAlong(name, Plane{Middle: from, X: way.Unit()}, far)
}

// HandleAlongOn is HandleAlong for a line on a plane, such as a FacingPlane. The line begins in the
// middle of the plane, and way is in the steps of the plane. far is in units, as for HandleAlong.
func (t *Tool) HandleAlongOn(name MarkName, on Plane, way Vec2, far float64) (now float64, moved bool) {
	on.X = on.X.Mul(way.X).Add(on.Y.Mul(way.Y)).Unit()
	return t.handleAlong(name, on, far)
}

// handleAlong shows an arrow that goes along the X of a plane.
func (t *Tool) handleAlong(name MarkName, on Plane, far float64) (now float64, moved bool) {
	g := t.handle(name, api.ToolMark{Points: []Vec3{{X: far}}, Plane: &on, Along: true})
	return g.At.X, g.Moved
}

func (t *Tool) handle(name MarkName, m api.ToolMark) Grip3D {
	m.ID, m.Name, m.Kind, m.Label = t.idOf(string(name)), t.nameOf(name), api.ToolHandle, string(name)
	g := Grip3D{At: m.Points[0], Selected: slices.Contains(t.selected, m.Name)}
	if to, ok := t.did(api.ToolDrag, m.ID); ok && len(to) == 1 {
		g.At, g.Moved = to[0], true
	} else if act := t.call.Act; g.Selected && act.Kind == api.ToolDrag && strings.HasPrefix(string(act.ID), t.part) {
		g.At, g.Moved = movedBy(m, act), true
	}
	if g.Selected {
		_, g.Deleted = t.did(api.ToolDelete, api.NoControl)
	}
	t.marks = append(t.marks, m)
	return g
}

// movedBy returns where a handle goes with another one that is dragged.
func movedBy(m api.ToolMark, act api.ToolAct) Vec3 {
	at, by := m.Points[0], act.By
	switch {
	case m.Along:
		by = Vec3{X: by.Dot(m.Plane.Seen(act.Right, act.Up).X)}
	case m.Plane != nil:
		x, y, _ := m.Plane.Seen(act.Right, act.Up).Steps(by)
		by = Vec3{X: x, Y: y}
	}
	exact := func(v float64) float64 { return math.Round(v*1e9) / 1e9 } // or 0.1 and 0.2 are not 0.3
	at = at.Add(by)
	return Vec3{X: exact(at.X), Y: exact(at.Y), Z: exact(at.Z)}
}

// nameOf returns the name of a mark with those of its groups, which is the same in every mode
// and panel.
func (t *Tool) nameOf(name MarkName) MarkName {
	return api.NewMarkName(strings.TrimPrefix(t.group, t.part) + string(name))
}

func flatGrip(g Grip3D) Grip {
	return Grip{At: Vec2{X: g.At.X, Y: g.At.Y}, Moved: g.Moved, Selected: g.Selected, Deleted: g.Deleted}
}

// Selected returns what the user has selected: the names of handles and spots, in the order in
// which that happened. In a workbench it is the same in all modes and panels. The name of one in
// a Group begins with the title of that and a slash. Names of what is gone can be among them.
func (t *Tool) Selected() []MarkName { return slices.Clone(t.selected) }

// Select changes what is selected to these, such as something that is new, or to nothing.
func (t *Tool) Select(names ...MarkName) { t.selected, t.selects = slices.Clone(names), true }

// Line draws a line through places. When the user clicks twice on it, Line returns where.
func (t *Tool) Line(name string, through []Vec2) (at Vec2, clicked bool) {
	at3D, clicked := t.Line3D(name, lifted(through))
	return Vec2{X: at3D.X, Y: at3D.Y}, clicked
}

// Line3D is Line in the 3D world.
func (t *Tool) Line3D(name string, through []Vec3) (at Vec3, clicked bool) {
	return t.line(name, api.ToolMark{Points: through})
}

// LineOn draws a line on a plane, in 2D and in 3D. through counts in the steps of the plane. When the
// user clicks twice on it, LineOn returns where that is in the world.
func (t *Tool) LineOn(name string, on Plane, through []Vec2) (at Vec3, clicked bool) {
	return t.line(name, api.ToolMark{Points: lifted(through), Plane: &on})
}

func (t *Tool) line(name string, m api.ToolMark) (at Vec3, clicked bool) {
	id := t.idOf(name)
	m.ID, m.Kind, m.Label = id, api.ToolLine, name
	t.marks = append(t.marks, m)
	if places, ok := t.did(api.ToolClick, id); ok && len(places) == 1 {
		return places[0], true
	}
	return Vec3{}, false
}

// Dots draws a small dot at each place.
func (t *Tool) Dots(at []Vec2) { t.Dots3D(lifted(at)) }

// Dots3D is Dots in the 3D world.
func (t *Tool) Dots3D(at []Vec3) {
	t.marks = append(t.marks, api.ToolMark{ID: api.NewControlID(t.group), Kind: api.ToolDots, Points: at})
}

func lifted(flat []Vec2) []Vec3 {
	all := make([]Vec3, len(flat))
	for i, at := range flat {
		all[i] = Vec3{X: at.X, Y: at.Y}
	}
	return all
}

// Spot marks a place that the user can click and draw from or to, but not drag. See Stroke.
func (t *Tool) Spot(name MarkName, at Vec2) { t.Spot3D(name, Vec3{X: at.X, Y: at.Y}) }

// Spot3D is Spot in the 3D world.
func (t *Tool) Spot3D(name MarkName, at Vec3) {
	t.marks = append(t.marks, api.ToolMark{ID: t.idOf(string(name)), Name: t.nameOf(name), Kind: api.ToolSpot, Label: string(name), Points: []Vec3{at}})
}

// Stroke is what the user draws with the pointer, from the press until the button is up.
type Stroke struct {
	Way      []Vec2   // all places so far, without gaps; only one after a click
	From, To MarkName // the handle or the spot under the first and the last place, or empty
	Done     bool     // the button is up
}

// Stroke3D is a Stroke in the 3D world.
type Stroke3D struct {
	Way      []Vec3
	From, To MarkName
	Done     bool
}

// Stroke lets the user draw where there is no handle. While they do, it returns all of what they
// have drawn, again and again, and the value of the tool is always the one from before that. So
// change it as if the stroke was done, and the user sees what comes of it. It is stored when
// the stroke is Done. What only a stroke that is done can do, such as Spawn, does not count
// before that.
func (t *Tool) Stroke() (s Stroke, drawn bool) {
	in3D, drawn := t.Stroke3D()
	s = Stroke{From: in3D.From, To: in3D.To, Done: in3D.Done}
	for _, at := range in3D.Way {
		s.Way = append(s.Way, Vec2{X: at.X, Y: at.Y})
	}
	return s, drawn
}

// Stroke3D is Stroke in the 3D world, where it goes over what is under the pointer.
func (t *Tool) Stroke3D() (s Stroke3D, drawn bool) {
	t.stroke = true
	way, drawn := t.did(api.ToolStroke, api.NoControl)
	if !drawn {
		return s, false
	}
	act := t.call.Act
	return Stroke3D{Way: way, From: act.From, To: act.To, Done: !act.GoesOn}, true
}

// Brush lets the user paint, with a circle around the pointer that is size wide. When a
// stroke is done, it returns the places that it went through, about half a circle apart.
func (t *Tool) Brush(size float64) (stroke []Vec2, painted bool) {
	places, painted := t.Brush3D(size)
	for _, at := range places {
		stroke = append(stroke, Vec2{X: at.X, Y: at.Y})
	}
	return stroke, painted
}

// Brush3D is Brush in the 3D world, where it paints on what is under the pointer.
func (t *Tool) Brush3D(size float64) (stroke []Vec3, painted bool) {
	t.brush = size
	drawn, _ := t.Stroke3D()
	for _, at := range drawn.Way {
		if n := len(stroke); n == 0 || at.Sub(stroke[n-1]).Length() >= size/2 {
			stroke = append(stroke, at)
		}
	}
	if len(stroke) == 0 || drawn.Done {
		return stroke, len(stroke) > 0
	}
	t.Dots3D(stroke)
	return nil, false
}

// PreviewPlace returns where a handle of the preview is, by its name.
func (t *Tool) PreviewPlace(handle MarkName) (at Vec3, ok bool) {
	for _, h := range t.call.Handles {
		if h.Name == handle {
			return h.Place, true
		}
	}
	return Vec3{}, false
}

// Children returns the entities right under the one that the tool is for.
func (t *Tool) Children() []ToolChild { return t.call.Children }

// Spawn places a template under the entity of the tool, as if the user did.
func (t *Tool) Spawn(template TemplateRef, at Vec2) { t.Spawn3D(template, Vec3{X: at.X, Y: at.Y}) }

// Spawn3D is Spawn for a template that is 3D.
func (t *Tool) Spawn3D(template TemplateRef, at Vec3) {
	t.spawn = append(t.spawn, ToolChild{Template: template, Place: at})
}

// Move gives one of the Children another place. Its Z counts only in the 3D world.
func (t *Tool) Move(child EntityID, to Vec3) {
	t.move = append(t.move, ToolChild{ID: child, Place: to})
}

// Remove takes one of the Children away, with all that is under it.
func (t *Tool) Remove(child EntityID) { t.remove = append(t.remove, child) }
