package engine

import (
	"errors"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// focus is who gets what the user does: the open Window, and in it the selected
// button of a Menu. Entities are IDs, and empty if there is none.
type focus struct {
	window   api.EntityID
	menu     api.EntityID
	selected map[api.EntityID]api.EntityID // the button in each Menu that is shown
	told     api.EntityID                  // the button that the last Selected was about
	taken    map[api.Key]api.EntityID      // held keys that went down while a window was open, and which one
	clicked  map[api.Key]bool              // held buttons of the mouse that went down on a Button
}

func newFocus() focus {
	return focus{selected: map[api.EntityID]api.EntityID{}, taken: map[api.Key]api.EntityID{}, clicked: map[api.Key]bool{}}
}

// leave forgets the menus of a scene that ends. If it starts over, they have the same IDs.
func (f *focus) leave(w *world) {
	maps.DeleteFunc(f.selected, func(menu, _ api.EntityID) bool { return w.scene.Entity(menu) != nil })
	if w.scene.Entity(f.told) != nil {
		f.told = api.NoEntity
	}
}

// refocus finds the topmost Window and Menu again. Call it when things may have
// come, gone or been hidden.
func (g *game) refocus() {
	f := &g.focus
	f.window, f.menu = api.NoEntity, api.NoEntity
	f.window = g.topmostWith(scene.Has[scene.Window])
	f.menu = g.topmostWith(scene.Has[scene.Menu])
	maps.DeleteFunc(f.selected, func(menu, _ api.EntityID) bool {
		e := g.Entity(menu)
		return e == nil || e.IsHidden() // it begins anew when it is shown again
	})
	if f.menu.IsSet() {
		f.selected[f.menu] = g.selectable(f.menu, f.selected[f.menu])
	}
	g.tellSelected()
}

// topmostWith returns the topmost entity that is right, can be seen, and gets
// what the user does.
func (g *game) topmostWith(right func(*scene.Entity) bool) api.EntityID {
	var found []*scene.Entity
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			if right(e) && !e.IsHidden() && g.reaches(e) {
				found = append(found, e)
			}
		}
	}
	switch len(found) {
	case 0:
		return api.NoEntity
	case 1:
		return found[0].ID()
	}
	for _, e := range slices.Backward(g.entities()) {
		if slices.Contains(found, e) {
			return e.ID()
		}
	}
	return api.NoEntity
}

// reaches says if an entity gets what the user does: a Window keeps it from
// everything that is not in it.
func (g *game) reaches(e *scene.Entity) bool {
	return !g.focus.window.IsSet() || isIn(e, g.focus.window)
}

// isIn says if an entity is the one with an ID, or moves with it.
func isIn(e *scene.Entity, id api.EntityID) bool {
	for ; e != nil; e = e.Parent() {
		if e.ID() == id {
			return true
		}
	}
	return false
}

// buttons returns the buttons of a Menu that can be seen, in the order of the
// scene.
func (g *game) buttons(menu api.EntityID) (buttons []*scene.Entity) {
	w := g.worldOf(menu)
	if w == nil {
		return nil
	}
	for _, e := range w.scene.Entities() {
		if scene.Has[scene.Button](e) && !e.IsHidden() && isIn(e, menu) {
			buttons = append(buttons, e)
		}
	}
	return buttons
}

// inMenu says if an entity is a button of the Menu that the keys work in.
func (g *game) inMenu(e *scene.Entity) bool {
	return g.focus.menu.IsSet() && scene.Has[scene.Button](e) && isIn(e, g.focus.menu)
}

func isEnabled(button *scene.Entity) bool {
	return !scene.ComponentsOf[scene.Button](button)[0].Disabled
}

// selectable returns the button itself if it can be selected, or else the next
// one that can. If there is none, it is empty.
func (g *game) selectable(menu, button api.EntityID) api.EntityID {
	buttons := g.buttons(menu)
	at := max(slices.IndexFunc(buttons, func(e *scene.Entity) bool { return e.ID() == button }), 0)
	for i := range buttons {
		if e := buttons[(at+i)%len(buttons)]; isEnabled(e) {
			return e.ID()
		}
	}
	return api.NoEntity
}

// selected returns the button that the keys are on, or an empty ID.
func (g *game) selected() api.EntityID { return g.focus.selected[g.focus.menu] }

// selectButton moves the selection of the Menu that a button is in.
func (g *game) selectButton(e *scene.Entity) error {
	if !scene.Has[scene.Button](e) {
		return errors.New("the entity has no Button")
	}
	for menu := e; menu != nil; menu = menu.Parent() {
		if scene.Has[scene.Menu](menu) {
			g.focus.selected[menu.ID()] = e.ID()
			return nil
		}
	}
	return errors.New("the button is not in a Menu")
}

// tellSelected tells the scripts if another button is selected now.
func (g *game) tellSelected() {
	now := g.selected()
	if now == g.focus.told {
		return
	}
	g.focus.told = now
	if e := g.Entity(now); e != nil {
		g.tellAbove(e, api.Selected{Entity: now.Ref()})
	}
}

// tellAbove sends a message to the closest entity that handles it, from e itself
// up. It says if there was one. For the systems it is about e.
func (g *game) tellAbove(e *scene.Entity, message any) bool {
	g.tellSystems(e.ID(), message)
	for ; e != nil; e = e.Parent() {
		if g.scripts.Handles(e.ID(), message) {
			g.scripts.Post(e.ID(), message)
			return true
		}
	}
	return false
}

// moves are the ways to move the selection: with an arrow, or with the keys of an action.
var moves = []struct {
	arrow  api.Key
	action api.ActionRef
	way    api.Vec2
}{
	{api.KeyLeft, api.ActionLeft, api.Vec2{X: -1}},
	{api.KeyRight, api.ActionRight, api.Vec2{X: 1}},
	{api.KeyUp, api.ActionUp, api.Vec2{Y: -1}},
	{api.KeyDown, api.ActionDown, api.Vec2{Y: 1}},
}

// steer lets a key do its work in the Menu. It says if it had any. The arrows, Enter and
// Tab always work, so that no choice of keys for the actions locks the user out. The mouse
// has a way of its own to press buttons.
func (g *game) steer(key api.Key, shift bool) bool {
	button := g.Entity(g.selected())
	if button == nil || key.IsMouse() {
		return false
	}
	menu := g.focus.menu
	fixed := key == api.KeyEnter || key == api.KeyTab
	for _, m := range moves {
		if key == m.arrow || !fixed && !isArrow(key) && g.actions.Has(m.action, key) {
			g.focus.selected[menu] = g.beside(menu, button, m.way)
			return true
		}
	}
	switch {
	case key == api.KeyTab:
		g.focus.selected[menu] = g.inTurn(menu, button, shift)
	case key == api.KeyEnter || g.actions.Has(api.ActionConfirm, key):
		g.press(button)
	default:
		return false
	}
	return true
}

func isArrow(key api.Key) bool { return strings.HasPrefix(string(key), "Arrow") }

// inTurn returns the button after another in the order of the scene, or the one
// before it.
func (g *game) inTurn(menu api.EntityID, from *scene.Entity, back bool) api.EntityID {
	buttons := slices.DeleteFunc(g.buttons(menu), func(e *scene.Entity) bool { return !isEnabled(e) })
	step := 1
	if back {
		step = len(buttons) - 1
	}
	return buttons[(slices.Index(buttons, from)+step)%len(buttons)].ID()
}

// beside returns the closest button in a direction on the screen. Behind the last
// one comes the one at the other end.
func (g *game) beside(menu api.EntityID, from *scene.Entity, direction api.Vec2) api.EntityID {
	// along turns a place into how far it is in the direction, and how far to the
	// side of it.
	along := func(p api.Vec2) (ahead, aside float64) {
		return p.X*direction.X + p.Y*direction.Y, p.X*direction.Y + p.Y*direction.X
	}
	type span struct{ start, end, left, right float64 }
	spanOf := func(e *scene.Entity) span {
		area := g.covers(e)
		a, c := along(area.Min)
		b, d := along(area.Max)
		return span{min(a, b), max(a, b), min(c, d), max(c, d)}
	}
	const slack = 1 // how many pixels two neighbours can overlap
	here := spanOf(from)
	var next api.EntityID
	best := math.Inf(1)
	around, farthest := from.ID(), here.start
	for _, e := range g.buttons(menu) {
		if e == from || !isEnabled(e) {
			continue
		}
		there := spanOf(e)
		aside := math.Abs(there.left+there.right-here.left-here.right) / 2
		if ahead := there.start - here.end; ahead > -slack {
			// Something straight ahead is better than something closer at the side.
			if cost := ahead + 2*aside; cost < best {
				next, best = e.ID(), cost
			}
		} else if there.left < here.right && here.left < there.right && there.start < farthest {
			around, farthest = e.ID(), there.start
		}
	}
	if next.IsSet() {
		return next
	}
	return around
}

// covers returns the area on the game's screen that an entity covers, in pixels,
// without what moves with it. It is empty, where the entity is, if there is
// nothing to see.
func (g *game) covers(e *scene.Entity) scene.Rect {
	at, _ := g.onScreen(e)
	all, first := scene.Rect{Min: at, Max: at}, true
	for _, at := range g.seenCorners(e) {
		if first {
			all, first = scene.Rect{Min: at, Max: at}, false
		}
		all.Min = api.Vec2{X: min(all.Min.X, at.X), Y: min(all.Min.Y, at.Y)}
		all.Max = api.Vec2{X: max(all.Max.X, at.X), Y: max(all.Max.Y, at.Y)}
	}
	return all
}

// onScreen returns where an entity is on the game's screen. It is false if it is in the 3D
// world and the camera does not see it.
func (g *game) onScreen(e *scene.Entity) (api.Vec2, bool) {
	g.arrange()
	at := e.Space()
	if at == nil {
		return g.Look(e).Apply(api.Vec2{}), true
	}
	s, ok := g.mainSight()
	if !ok {
		return api.Vec2{}, false
	}
	flat := e.World().Apply(api.Vec2{})
	return s.onScreen(s.plane(at).Apply(api.Vec3{X: flat.X, Y: flat.Y}))
}

// seenCorners returns where the corners of all that an entity shows are on the game's
// screen. Those that a 3D camera does not see are left out.
func (g *game) seenCorners(e *scene.Entity) (corners []api.Vec2) {
	if e.Space() == nil {
		look := g.Look(e)
		for _, area := range g.Areas(e) {
			for _, at := range cornersOf(area) {
				corners = append(corners, look.Apply(at))
			}
		}
		return corners
	}
	s, ok := g.mainSight()
	if !ok {
		return nil
	}
	for _, shape := range g.shapesIn3D(e, s) {
		for _, place := range shape {
			if p, ok := s.onScreen(place); ok {
				corners = append(corners, p)
			}
		}
	}
	return corners
}

// cornersOf returns the corners of an area, one after the other.
func cornersOf(area scene.Rect) [4]api.Vec2 {
	return [4]api.Vec2{area.Min, {X: area.Max.X, Y: area.Min.Y}, area.Max, {X: area.Min.X, Y: area.Max.Y}}
}

// onPlaneOf returns where the corners of an area are in the world. look goes from the area to a
// plane.
func onPlaneOf(plane scene.Matrix3D, look scene.Matrix, area scene.Rect) (places []api.Vec3) {
	for _, at := range cornersOf(area) {
		at = look.Apply(at)
		places = append(places, plane.Apply(api.Vec3{X: at.X, Y: at.Y}))
	}
	return places
}

// shapesIn3D returns the corners of all that an entity in the 3D world shows: four for
// what is flat, and those of a box around what is solid.
func (g *game) shapesIn3D(e *scene.Entity, s sight) (shapes [][]api.Vec3) {
	unit := g.unit(e)
	plane, look := s.plane(e.Space()), e.World().Mul(scene.Matrix{A: 1 / unit, D: 1 / unit})
	for _, area := range g.Areas(e) {
		shapes = append(shapes, onPlaneOf(plane, look, area))
	}
	if b, ok := g.bodyOf(e); ok {
		for _, t := range b.things {
			corners := t.Around.Corners()
			for i, corner := range corners {
				corners[i] = e.World3D().Mul(t.Solid.Place).Apply(corner)
			}
			shapes = append(shapes, corners[:])
		}
	}
	return shapes
}
