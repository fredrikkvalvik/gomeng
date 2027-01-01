package script

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Preview is a small scene of its own, in which the editor shows an entry of data. It can do
// all that a Context can, for an entity in the middle of an empty scene. From the global
// scene it has only the Theme. It becomes a 3D scene as soon as something 3D is spawned in
// it. What happens in it changes nothing in the game.
type Preview interface {
	Context
	Remembering

	// Show says that there is a copy of a template at a position. A preview made with Show is
	// never out of date: its function is called again whenever something changes, and says what
	// there is then. What has the same id as before stays the same entity. It gets the
	// position if that is another one than last time, and always the message, which can be
	// nil. What is not shown again is removed, and what is gone by itself comes back.
	//
	// Use it for everything in a preview. Spawn, for what goes on by itself, makes a new copy
	// each time the preview starts over.
	Show(id string, template TemplateRef, position Vec2, message any)
	// Show3D is Show for a template that has a Transform3D.
	Show3D(id string, template TemplateRef, place Vec3, message any)
	// Add makes an entity with a script, straight from code. It is for what the preview needs
	// and nobody sees, such as somebody who sends the enemies. The script does not have to be
	// registered. As with Spawn, it goes on by itself until the preview starts over.
	//
	//	p.Add(&Horde{Coming: []script.Ref[EnemyKind]{*enemy}}, script.Vec2{})
	Add(s Script, position Vec2) EntityRef

	// Selected returns what the user has selected with the tools of the entry, see
	// Tool.Selected.
	Selected() []MarkName

	// Handle is a place that the user can drag in the preview, to try things out: where a
	// target is, for example. It begins at start, and the editor remembers it by its name.
	Handle(name MarkName, start Vec2) Handle
	// Handle3D is a Handle in a 3D scene.
	Handle3D(name MarkName, start Vec3) Handle3D
	// Around says how much there is to see at least, around the middle, in units. It is for
	// what begins small or has not begun yet, such as an explosion. In a 3D scene the size has
	// a Z.
	Around(size Vec3)
	// Dark makes everything behind the preview black, in 2D and in 3D. It is for what gives
	// light, such as fire. A Surroundings in the preview still has its own sky.
	Dark()
	// Update calls step in every update, with the seconds that have passed. Without it, the
	// preview starts over whenever the entry or something from Remember changes. With it,
	// step reads those again and shows the change. With Show, it is for what moves.
	Update(step func(dt float64))
	// StartOver begins the preview again, at the end of the update. That happens by itself
	// when nothing is left to see.
	StartOver()
}

// Handle is a place in a preview that the user can drag.
type Handle struct {
	of    *preview
	name  MarkName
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
	name  MarkName
	start Vec3
}

// Place returns where the handle is now.
func (h Handle3D) Place() Vec3 { return h.of.placeOf(h.name, h.start) }

// previewType is how the entries of a type of data are shown.
type previewType struct {
	by    any // a function of who has registered it
	show  func(p Preview, key EntryKey)
	start func(ctx api.Context) api.PreviewRun // of a compiled package, instead of show
}

// previews has those of each type of data that can be shown by itself.
var previews = map[reflect.Type]*previewType{}

// RegisterPreview lets the editor show the entries of a type of data. Call it from init,
// at most once per type. show says what there is to see, usually with p.Show and the message
// that the game sends too. Only the editor calls show: for the selected entry, and again
// whenever something changes. The preview is small above the values in the inspector, and
// large on the surface of the entry's workbench.
func RegisterPreview[T any](show func(p Preview, entry Ref[T])) {
	typ := typeOf[T]()
	if _, taken := previews[typ]; taken {
		panic(fmt.Sprintf("script: two previews are for %s", typ))
	}
	previews[typ] = &previewType{by: show, show: func(p Preview, key EntryKey) { show(p, refTo[T](key)) }}
}

// preview is api.PreviewScript.
type preview struct {
	Table      TableName
	Key        EntryKey
	Moved      []api.PreviewHandle // where the user has dragged handles
	Remembered []api.Field         // what the editor has for Remember
	Selection  []MarkName          // what is selected in the editor
	Changed    bool                // the engine sets it to have show called again

	// The engine reads these.
	Handles []api.PreviewHandle
	Follows bool        // it calls step
	Repeats bool        // show can be called again without starting over: nothing is from Spawn
	Spawned bool        // something is from Spawn
	Selects bool        // it depends on the Selection
	Over    bool        // it wants to start over
	Around  Vec3        // how much there is to see at least; zero if nothing says so
	Dark    bool        // black is behind everything
	Held    []EntityRef // what is shown by a name in the Selection

	show    func(p Preview, key EntryKey)
	showing bool // show is being called
	calls   int  // of show
	shown   map[string]*shownThing
	step    func(dt float64)
	memory  memory

	run api.PreviewRun // does all of it in a compiled package, if the preview is of that
}

// shownThing is an entity from Show.
type shownThing struct {
	entity   EntityRef
	template TemplateRef
	place    Vec3
	call     int  // the last call of show that has shown it
	coming   bool // it is new, so it may not be there in the next update
}

func (p *preview) ScriptName() string { return string(api.PreviewScript) }

func (p *preview) Start(ctx Context) {
	p.memory.kept = p.Remembered
	for typ, t := range dataTables {
		of := previews[typ]
		if t.name != p.Table || of == nil {
			continue
		}
		if of.start != nil {
			p.run = of.start(ctx.(scriptContext).Context)
			p.runThere(0)
			return
		}
		p.show, p.shown = of.show, map[string]*shownThing{}
		p.showAll(ctx)
		return
	}
	panic(fmt.Sprintf("there is no preview for %s", p.Table))
}

func (p *preview) Update(ctx Context, dt float64) {
	if p.run != nil {
		p.runThere(dt)
		return
	}
	p.memory.update(p.Remembered)
	again := p.Changed
	for _, s := range p.shown {
		if _, there := ctx.Entity(s.entity); !there && !s.coming {
			again = true
		}
		s.coming = false
	}
	if again {
		p.Changed = false
		p.showAll(ctx)
	}
	p.hold()
	if p.step != nil {
		p.step(dt)
	}
}

// hold finds what the user has hold of when they drag a handle: what has the same name as that.
func (p *preview) hold() {
	var held []EntityRef
	for _, name := range p.Selection {
		if s := p.shown[string(name)]; s != nil {
			held = append(held, s.entity)
		}
	}
	p.Held = held
}

// showAll calls show, and removes what it does not show any more.
func (p *preview) showAll(ctx Context) {
	p.Handles, p.step, p.Follows, p.Selects, p.Around, p.Dark = nil, nil, false, false, Vec3{}, false
	p.calls++
	p.showing = true
	p.show(previewContext{ctx, p}, p.Key)
	p.showing = false
	for id, s := range p.shown {
		if s.call == p.calls {
			continue
		}
		ctx.Destroy(s.entity)
		delete(p.shown, id)
	}
	p.Repeats = !p.Spawned
}

func (p *preview) placeOf(name MarkName, start Vec3) Vec3 {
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

func (c previewContext) Show(id string, template TemplateRef, position Vec2, message any) {
	c.put(id, template, Vec3{X: position.X, Y: position.Y}, message,
		func() EntityRef { return c.Context.Spawn(template, position) },
		func(e Entity) { e.SetPosition(position) })
}

func (c previewContext) Show3D(id string, template TemplateRef, place Vec3, message any) {
	c.put(id, template, place, message,
		func() EntityRef { return c.Context.Spawn3D(template, place) },
		func(e Entity) {
			at, _ := Get[Transform3D](e)
			at.Position = place
			Set(e, at)
		})
}

// put is Show for both kinds of places.
func (c previewContext) put(id string, template TemplateRef, place Vec3, message any, spawn func() EntityRef, move func(Entity)) {
	p := c.of
	if !p.showing {
		panic("Show is for the function of the preview, and not for later")
	}
	if p.Spawned {
		panic(noSpawn)
	}
	s := p.shown[id]
	if s != nil && s.call == p.calls {
		panic(fmt.Sprintf("two things are shown as %q", id))
	}
	if s != nil {
		e, there := c.Entity(s.entity)
		switch {
		case there && s.template != template:
			c.Destroy(s.entity)
			s = nil
		case !there:
			s = nil
		case s.place != place:
			move(e)
		}
	}
	if s == nil {
		s = &shownThing{entity: spawn(), template: template, coming: true}
		p.shown[id] = s
	}
	s.place, s.call = place, p.calls
	if message != nil {
		c.Send(s.entity, message)
	}
}

// What a preview makes with these is there only once.

func (c previewContext) Spawn(template TemplateRef, position Vec2) EntityRef {
	c.of.spawns()
	return c.Context.Spawn(template, position)
}

func (c previewContext) SpawnUnder(parent EntityRef, template TemplateRef, position Vec2) EntityRef {
	c.of.spawns()
	return c.Context.SpawnUnder(parent, template, position)
}

func (c previewContext) Spawn3D(template TemplateRef, place Vec3) EntityRef {
	c.of.spawns()
	return c.Context.Spawn3D(template, place)
}

func (c previewContext) SpawnUnder3D(parent EntityRef, template TemplateRef, place Vec3) EntityRef {
	c.of.spawns()
	return c.Context.SpawnUnder3D(parent, template, place)
}

func (c previewContext) Add(s Script, position Vec2) EntityRef {
	if _, elsewhere := c.Context.(compiledContext); elsewhere {
		panic("the preview of a package that calls script.Compile cannot use Add, because it has no scripts")
	}
	c.of.spawns()
	made := c.Game().Add(nameOf(s), position)
	c.Context.(scriptContext).host.given[made] = s
	return made
}

func (p *preview) spawns() {
	if len(p.shown) > 0 {
		panic(noSpawn)
	}
	p.Spawned, p.Repeats = true, false
}

const noSpawn = "a preview with Show cannot use Spawn as well: show everything"

func (c previewContext) Selected() []MarkName {
	c.of.Selects = true
	return slices.Clone(c.of.Selection)
}

func (c previewContext) Handle(name MarkName, start Vec2) Handle {
	h := Handle{c.of, name, Vec3{X: start.X, Y: start.Y}}
	c.of.addHandle(api.PreviewHandle{Name: h.name, Place: h.start})
	return h
}

func (c previewContext) Handle3D(name MarkName, start Vec3) Handle3D {
	h := Handle3D{c.of, name, start}
	c.of.addHandle(api.PreviewHandle{Name: h.name, Place: start, Is3D: true})
	return h
}

func (c previewContext) Around(size Vec3) { c.of.Around = size }

func (c previewContext) Dark() { c.of.Dark = true }

func (c previewContext) Update(step func(dt float64)) { c.of.step, c.of.Follows = step, true }

func (c previewContext) StartOver() { c.of.Over = true }
