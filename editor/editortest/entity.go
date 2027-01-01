package editortest

import (
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Entity is an entity of the open scene. It stays the same one when its name or its parent
// changes. What a test does with it goes through the window, and what it asks comes from the
// game.
type Entity struct {
	e    *Editor
	id   api.EntityID
	name string // when the test found it
}

// Entity is the only entity with a name.
func (e *Editor) Entity(name string, test func(entity *Entity)) {
	e.t.Helper()
	found := e.entities(Named(name))
	if len(found) != 1 {
		e.fail("%d entities are named %q: the scene has %q", len(found), name, e.Game.Entities())
	}
	e.enter(name, func() { test(found[0]) })
}

// Entities are all entities that something is true for, in the order of the scene. There must
// be one at least.
func (e *Editor) Entities(where Where, test func(entities []*Entity)) {
	e.t.Helper()
	found := e.entities(where)
	if len(found) == 0 {
		e.fail("no entity is %s: the scene has %q", where.text, e.Game.Entities())
	}
	e.enter("entities "+where.text, func() { test(found) })
}

// Where says which entities a test is about.
type Where struct {
	text string
	is   func(*Entity) bool
}

// Named is for entities with a name.
func Named(name string) Where {
	return Where{fmt.Sprintf("named %q", name), func(x *Entity) bool { return x.Name() == name }}
}

// With is for entities with a component of a type, or a script with a name.
func With(component string) Where {
	return Where{"with " + component, func(x *Entity) bool { return x.Has(component) }}
}

// Under is for entities whose parent is another.
func Under(parent *Entity) Where {
	return Where{"under " + parent.name, func(x *Entity) bool { return x.IsUnder(parent) }}
}

func (e *Editor) entities(where Where) (found []*Entity) {
	e.t.Helper()
	var all []*Entity
	e.Game.now(func(r *run) {
		for _, x := range r.scene.Entities() {
			all = append(all, &Entity{e, x.ID(), x.Name})
		}
	})
	for _, x := range all {
		if where.is(x) {
			found = append(found, x)
		}
	}
	return found
}

// GoTo moves it as a script does while the game plays, which is no edit.
func (x *Entity) GoTo(to api.Vec2) {
	x.e.t.Helper()
	x.ask(func(r *run, in *scene.Entity) {
		in.Transform.Position = to
		x.e.Game.moved(r)
	})
	x.e.settle()
}

// ask runs f on the entity in the game, or ends the test if it is gone.
func (x *Entity) ask(f func(*run, *scene.Entity)) {
	x.e.t.Helper()
	gone := false
	x.e.Game.now(func(r *run) {
		if in := r.entity(x.id); in != nil {
			f(r, in)
		} else {
			gone = true
		}
	})
	if gone {
		x.e.fail("%s is no longer in the scene", x.name)
	}
}

// Name returns what it is called now.
func (x *Entity) Name() (name string) {
	x.e.t.Helper()
	x.ask(func(_ *run, in *scene.Entity) { name = in.Name })
	return name
}

// Transform returns where it is, relative to its parent.
func (x *Entity) Transform() (at scene.Transform) {
	x.e.t.Helper()
	x.ask(func(_ *run, in *scene.Entity) { at = in.Transform })
	return at
}

// Place returns where it is in the scene.
func (x *Entity) Place() (at api.Vec2) {
	x.e.t.Helper()
	x.ask(func(_ *run, in *scene.Entity) { at = in.World().Apply(api.Vec2{}) })
	return at
}

// IsUnder says if its parent is another entity.
func (x *Entity) IsUnder(parent *Entity) (is bool) {
	x.e.t.Helper()
	x.ask(func(_ *run, in *scene.Entity) { is = in.Parent() != nil && in.Parent().ID() == parent.id })
	return is
}

// Has says if it has a component of a type, or a script with a name.
func (x *Entity) Has(component string) bool {
	x.e.t.Helper()
	return slices.Contains(x.Components(), component)
}

// Components returns the types of its components. A script has its own name.
func (x *Entity) Components() (types []string) {
	x.e.t.Helper()
	x.ask(func(_ *run, in *scene.Entity) {
		for _, c := range in.Components {
			if s, ok := c.Data.(*scene.Script); ok {
				types = append(types, s.Name)
			} else {
				types = append(types, c.Type)
			}
		}
	})
	return types
}

// Select clicks on it in the list, after opening what it is in.
func (x *Entity) Select() {
	x.e.t.Helper()
	x.e.Click(x.row())
}

// IsSelected says if the inspector and the game are about it.
func (x *Entity) IsSelected() (is bool) {
	x.e.t.Helper()
	x.ask(func(r *run, _ *scene.Entity) { is = r.selected == x.id })
	return is
}

// Choose picks something in its menu in the list, such as Duplicate.
func (x *Entity) Choose(item string) {
	x.e.t.Helper()
	x.e.RightClick(x.row())
	x.e.Click(item)
}

// DragTo drags it to a place in the scene.
func (x *Entity) DragTo(to api.Vec2) {
	x.e.t.Helper()
	x.Hold(func(d *Drag) { d.To(At(to.X, to.Y)) })
}

// Hold drags it in the scene for as long as the test runs.
func (x *Entity) Hold(test func(*Drag)) {
	x.e.t.Helper()
	at := x.Place()
	x.ask(func(r *run, _ *scene.Entity) {
		if hit := x.e.Game.hit(r, at); hit == nil || hit.Entity != x.id {
			at.X = noPlace
		}
	})
	if at.X == noPlace {
		x.e.fail("a click in the scene does not hit %s: it has no picture there, or something is on top", x.name)
	}
	x.e.Hold(At(at.X, at.Y), test)
}

const noPlace = -1 << 40

// DropOn drags it onto another in the list, which it then moves with.
func (x *Entity) DropOn(parent *Entity) {
	x.e.t.Helper()
	to := parent.row()
	x.e.Drag(x.row(), to)
}

// DropBefore drags it to right before another in the list.
func (x *Entity) DropBefore(other *Entity) {
	x.e.t.Helper()
	to := other.row()
	x.e.Drag(x.row(), Before(to))
}

// DropOnField drags it from the list onto a field that refers to an entity.
func (x *Entity) DropOnField(f *Field) {
	x.e.t.Helper()
	x.e.Drag(x.row(), f.By(0))
}

// Field is a field in the inspector, which it selects the entity for.
func (x *Entity) Field(name string, test func(field *Field)) {
	x.e.t.Helper()
	if !x.IsSelected() {
		x.Select()
	}
	x.e.inspectorField(name, func() any { return x.value(name) }, test)
}

// Component is the inspector's part about one of its components, by its type or the name of its
// script. It is for names that more than one component has.
func (x *Entity) Component(name string, test func(component *Scope)) {
	x.e.t.Helper()
	if !x.IsSelected() {
		x.Select()
	}
	at := slices.Index(x.Components(), name)
	if at < 0 {
		x.e.fail("%s has no component %q: it has %q", x.name, name, x.Components())
	}
	test(&Scope{e: x.e, inside: func() ([]node, string) {
		return slices.DeleteFunc(x.e.inView(), func(n node) bool {
			return !strings.HasPrefix(n.WidgetID, fmt.Sprintf("%s/%d/", x.id, at)) && !isMenuItem(n)
		}), ""
	}})
}

// value returns a field of its transform or its components in the game. Only one of them can have
// it.
func (x *Entity) value(field string) (v any) {
	x.e.t.Helper()
	found := 0
	x.ask(func(r *run, in *scene.Entity) {
		if fields, _ := value.Fields(&in.Transform); hasField(fields, field) { // one always converts
			v = plain(valueIn(fields, field))
			found++
		}
		for _, c := range in.Components {
			if now, ok := r.valueOf(c, field); ok {
				v = now
				found++
			}
		}
	})
	if found != 1 {
		x.e.fail("%d components of %s have a field %s in the game", found, x.name, field)
	}
	return v
}

// row is it in the list. It opens the entities that it is in.
func (x *Entity) row() Target {
	x.e.t.Helper()
	var above []*Entity
	x.ask(func(_ *run, in *scene.Entity) {
		for p := in.Parent(); p != nil; p = p.Parent() {
			above = append([]*Entity{{x.e, p.ID(), p.Name}}, above...)
		}
	})
	for _, p := range above {
		if at, problem := rowOf(p.id, p.name).find(x.e, x.e.inView()); problem == "" && at.at.Expanded == "false" {
			x.e.Click(rowOf(p.id, p.name))
			x.e.Press("right")
		}
	}
	return rowOf(x.id, x.name)
}

func rowOf(id api.EntityID, name string) Target {
	return Target{text: name + " in the list", find: func(_ *Editor, nodes []node) (spot, string) {
		for _, n := range nodes {
			if n.WidgetID == "tree::a11y:node:"+string(id) {
				return middleOf(n)
			}
		}
		return spot{}, "it is not in view"
	}}
}
