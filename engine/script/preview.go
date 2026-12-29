package script

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Preview is a small scene of its own, in which the editor shows an entry of data. It can do
// all that a Context can, for an entity in the middle of an empty scene. From the global
// scene it has only the Theme. It becomes a 3D scene as soon as something 3D is spawned in
// it. What happens in it changes nothing in the game.
type Preview interface {
	Context

	// Handle is a place that the user can drag in the preview, to try things out: where a
	// target is, for example. It begins at start, and the editor remembers it by its name.
	Handle(name string, start Vec2) Handle
	// Handle3D is a Handle in a 3D scene.
	Handle3D(name string, start Vec3) Handle3D
	// Between says that the trajectories of the entry go from one handle to another. The
	// editor then shows them there, and the user can drag their points.
	Between(from, to Handle)
	// Between3D is Between in a 3D scene.
	Between3D(from, to Handle3D)
	// Update calls step in every update, with the seconds that have passed. Without it, the
	// preview starts over whenever the entry changes. With it, step reads the entry again
	// and shows the change.
	Update(step func(dt float64))
	// StartOver begins the preview again, at the end of the update. That happens by itself
	// when nothing is left to see.
	StartOver()
}

// Handle is a place in a preview that the user can drag.
type Handle struct {
	of    *preview
	name  string
	start Vec3
}

// Place returns where the handle is now.
func (h Handle) Place() Vec2 {
	at := h.of.placeOf(h.name, h.start)
	return Vec2{X: at.X, Y: at.Y}
}

// Handle3D is a place in a 3D preview that the user can drag.
type Handle3D struct {
	of    *preview
	name  string
	start Vec3
}

// Place returns where the handle is now.
func (h Handle3D) Place() Vec3 { return h.of.placeOf(h.name, h.start) }

// previews has a function for each type of data that can be shown by itself.
var previews = map[reflect.Type]func(p Preview, key string){}

// RegisterPreview lets the editor show the entries of a type of data. Call it from init,
// at most once per type. show makes what there is to see, usually with p.Spawn and the
// message that the game sends too. Only the editor calls show, for the selected entry and
// again whenever the preview starts over.
func RegisterPreview[T any](show func(p Preview, entry Ref[T])) {
	typ := typeOf[T]()
	if _, taken := previews[typ]; taken {
		panic(fmt.Sprintf("script: two previews are for %s", typ))
	}
	previews[typ] = func(p Preview, key string) { show(p, Ref[T](key)) }
}

// preview is api.PreviewScript.
type preview struct {
	Table, Key string
	Moved      []api.PreviewHandle // where the user has dragged handles

	// The engine reads these.
	Handles []api.PreviewHandle
	Between []string // the names of two handles, or nothing
	Follows bool     // it calls step
	Over    bool     // it wants to start over

	step func(dt float64)
}

func (p *preview) ScriptName() string { return api.PreviewScript }

func (p *preview) Start(ctx Context) {
	for typ, t := range dataTables {
		if show := previews[typ]; t.name == p.Table && show != nil {
			show(previewContext{ctx, p}, p.Key)
			return
		}
	}
	panic("there is no preview for " + p.Table)
}

func (p *preview) Update(_ Context, dt float64) {
	if p.step != nil {
		p.step(dt)
	}
}

func (p *preview) placeOf(name string, start Vec3) Vec3 {
	for _, h := range p.Moved {
		if h.Name == name {
			return h.Place
		}
	}
	return start
}

func (p *preview) addHandle(h api.PreviewHandle) {
	for _, other := range p.Handles {
		if other.Name == h.Name {
			panic(fmt.Sprintf("two handles are called %q", h.Name))
		}
	}
	p.Handles = append(p.Handles, h)
}

// previewContext adds what only a preview can do.
type previewContext struct {
	Context
	of *preview
}

func (c previewContext) Handle(name string, start Vec2) Handle {
	at := Vec3{X: start.X, Y: start.Y}
	c.of.addHandle(api.PreviewHandle{Name: name, Place: at})
	return Handle{c.of, name, at}
}

func (c previewContext) Handle3D(name string, start Vec3) Handle3D {
	c.of.addHandle(api.PreviewHandle{Name: name, Place: start, Is3D: true})
	return Handle3D{c.of, name, start}
}

func (c previewContext) Between(from, to Handle) { c.of.Between = []string{from.name, to.name} }

func (c previewContext) Between3D(from, to Handle3D) { c.of.Between = []string{from.name, to.name} }

func (c previewContext) Update(step func(dt float64)) { c.of.step, c.of.Follows = step, true }

func (c previewContext) StartOver() { c.of.Over = true }
