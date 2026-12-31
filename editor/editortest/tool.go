package editortest

import (
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// Tool is a tool of the game that is open in the inspector, with its controls. What it does
// with the names of controls is up to the game.
type Tool struct {
	*Scope
	// place is where a place of the tool is on the game's screen, in the scene or the preview.
	place func(text string, where func(*run) (api.Vec3, bool)) Target
}

// Tool opens a tool for the entry, which it selects.
func (y *Entry) Tool(name string, test func(*Tool)) {
	y.table.e.t.Helper()
	y.Select()
	y.table.e.tool(name, test, func(text string, where func(*run) (api.Vec3, bool)) Target {
		return inPreview(text, func(r *run, eye *scene.Eye) (api.Vec2, bool) {
			at, ok := where(r)
			if ok && eye != nil {
				return worldFrom(eye.Place()).See(at)
			}
			return api.Vec2{X: at.X, Y: at.Y}.Mul(previewUnit), ok
		})
	})
}

// Tool opens a tool for the entity, which it selects.
func (x *Entity) Tool(name string, test func(*Tool)) {
	x.e.t.Helper()
	x.Select()
	x.e.tool(name, test, func(text string, where func(*run) (api.Vec3, bool)) Target {
		return inScene(text, func(r *run) (api.Vec2, bool) {
			at, ok := where(r)
			e := r.entity(r.selected)
			if !ok || e == nil {
				return api.Vec2{}, false
			}
			if _, sees, some := r.sight(); some && e.Is3D() {
				return sees.See(e.World3D().Apply(at))
			}
			return e.Inside().Apply(api.Vec2{X: at.X, Y: at.Y}), true
		})
	})
}

func (e *Editor) tool(name string, test func(*Tool), place func(string, func(*run) (api.Vec3, bool)) Target) {
	e.t.Helper()
	in := e.inspector()
	e.scrollTo(in, name)
	in.Click(name)
	// Its controls can have the names of fields that the inspector shows too.
	controls := &Scope{e: e, inside: func() ([]node, string) {
		return slices.DeleteFunc(e.inView(), func(n node) bool {
			return !strings.Contains(n.WidgetID, "/tool/") && !isMenuItem(n)
		}), ""
	}}
	e.enter(name, func() { test(&Tool{controls, place}) })
}

// At is a place as the tool counts it, in the scene or in the preview.
func (o *Tool) At(x, y, z float64) Target {
	return o.place(fmt.Sprintf("%v, %v, %v for the tool", x, y, z), func(*run) (api.Vec3, bool) { return api.Vec3{X: x, Y: y, Z: z}, true })
}

// Handle is a handle that the tool shows, by its name.
func (o *Tool) Handle(name string) Target {
	return o.place("the handle "+name, func(r *run) (api.Vec3, bool) {
		for _, m := range r.look.Marks {
			if m.Kind == api.ToolHandle && m.Label == name {
				if m.Plane != nil {
					if m.Plane.Facing {
						return api.Vec3{}, false // this does not know the view
					}
					return m.Plane.At(m.Points[0].X, m.Points[0].Y), true
				}
				return m.Points[0], true
			}
		}
		return api.Vec3{}, false
	})
}

// surface answers Touch. In the 3D world, there is only the ground of the entity.
func (r *run) surface(m protocol.Touch) (places []api.Vec3) {
	e := r.entity(m.Entity)
	if e == nil {
		return nil
	}
	for _, at := range m.At {
		if _, sees, ok := r.sight(); ok && e.Is3D() {
			if _, place, ok := sees.Mul(e.World3D()).On(scene.Ground(0), at); ok {
				places = append(places, place)
			}
		} else if back, ok := e.Inside().Inverse(); ok {
			on := back.Apply(at)
			places = append(places, api.Vec3{X: on.X, Y: on.Y})
		}
	}
	return places
}
