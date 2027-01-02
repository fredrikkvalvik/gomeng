package engine

import (
	"errors"
	"fmt"
	"image"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// These methods make game an editorlink.Game.

// edited returns the running scene that is open in the editor, or nil if the
// game has gone to another one.
func (g *game) edited() *world {
	for _, w := range g.worlds() {
		if w.file.IsSet() && w.file == g.editing {
			return w
		}
	}
	return nil
}

// Running returns the entities that the editor does not know: those that
// scripts have made, and those of other scenes. If the game has gone to another
// scene than the one that is being edited, file is where that is from.
func (g *game) Running() (file paths.InGame, others []editorlink.Other) {
	edited := g.edited()
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			if made := w.made[e.ID()]; made || w != edited {
				others = append(others, editorlink.Other{Entity: e, Scene: w.file, Made: made})
			}
		}
	}
	if edited == nil {
		file = g.current.file
	}
	return file, others
}

// Apply makes an edit to the scene that is being edited and to what was made
// from it: running scripts and loaded images. If it fails, nothing has changed.
// An edit to something that scripts have removed does nothing.
func (g *game) Apply(edit scene.Edit) error {
	w := g.edited()
	if w == nil {
		return nil // it counts when the game comes back to that scene
	}
	lacked := g.lacking(w)
	back, err := g.change(w, edit)
	if err == nil {
		err = g.newLack(w, lacked)
	}
	if err == nil {
		err = g.follow(w)
	}
	if err == nil {
		g.scenery.stale = true
		return nil
	}
	errs := []error{err}
	for _, undo := range slices.Backward(back) {
		errs = append(errs, undo())
	}
	return errors.Join(append(errs, g.follow(w))...)
}

// change makes an edit in the scene and in running scripts. It returns what undoes that, last
// one first, also if it fails halfway.
func (g *game) change(w *world, edit scene.Edit) (back []func() error, err error) {
	if all, ok := edit.(scene.Together); ok {
		for _, e := range all.Edits {
			more, err := g.change(w, e)
			back = append(back, more...)
			if err != nil {
				return back, err
			}
		}
		return back, nil
	}
	if w.strayed {
		var ok bool
		if edit, ok = w.adapt(edit); !ok {
			return nil, nil
		}
	}
	if set, ok := edit.(scene.SetField); ok {
		undo, err := g.setScriptField(w, set)
		if err != nil {
			return nil, err
		}
		if undo != nil {
			back = append(back, undo)
		}
	}
	undo, err := w.scene.Apply(edit)
	if err != nil {
		return back, err
	}
	return append(back, func() error {
		_, err := w.scene.Apply(undo)
		return err
	}), nil
}

// adapt turns an edit to the editor's scene into one to the running scene, where
// scripts have made or removed entities. It reports false if what the edit is
// about is gone.
func (w *world) adapt(edit scene.Edit) (scene.Edit, bool) {
	there := func(id api.EntityID) bool { return w.scene.Entity(id) != nil }
	switch edit := edit.(type) {
	case scene.SetField:
		return edit, there(edit.Entity)
	case scene.Rename:
		return edit, there(edit.Entity)
	case scene.AddComponent:
		return edit, there(edit.Entity)
	case scene.RemoveComponent:
		return edit, there(edit.Entity)
	case scene.SetLinks:
		left := slices.DeleteFunc(slices.Clone(edit.Links), func(l scene.Link) bool { return !there(l.Entity) })
		return scene.SetLinks{Links: left}, len(left) > 0
	case scene.PaintTiles:
		return edit, there(edit.Entity)
	case scene.ResizeTiles:
		return edit, there(edit.Entity)
	case scene.RemoveEntity:
		return edit, there(edit.Entity)
	case scene.AddEntities:
		added := map[api.EntityID]bool{}
		for _, data := range edit.Entities {
			added[data.ID] = true
		}
		for _, data := range edit.Entities {
			if data.Parent.IsSet() && !added[data.Parent] && !there(data.Parent) {
				return nil, false
			}
		}
		return atTheEnd(w.scene, edit.Entities), true
	case scene.MoveEntity:
		if !there(edit.Entity) || edit.Parent.IsSet() && !there(edit.Parent) {
			return nil, false
		}
		move, err := w.scene.Move(edit.Entity, scene.Destination{Parent: edit.Parent})
		move.Transform, move.Transform3D = edit.Transform, edit.Transform3D
		return move, err == nil
	}
	return edit, true
}

// setScriptField passes an edit on if it is about a running script. Then it returns what
// undoes that.
func (g *game) setScriptField(w *world, edit scene.SetField) (undo func() error, err error) {
	e, field := w.scene.Entity(edit.Entity), edit.Field
	if e == nil || edit.Component < 0 || edit.Component >= len(e.Components) {
		return nil, nil // it is not, or the scene says what is wrong
	}
	id, ok := w.scripts[e.Components[edit.Component]]
	if !ok {
		return nil, nil
	}
	fields, err := g.scripts.Fields(id)
	if err != nil {
		return nil, fmt.Errorf("entity %s: %w", e, err)
	}
	var old api.Value
	if at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == field }); at >= 0 {
		old = fields[at].Value
		edit.Value = edit.Over(old)
	}
	if err := g.scripts.SetField(id, field, edit.Value); err != nil {
		return nil, fmt.Errorf("entity %s: %w", e, err)
	}
	return func() error { return g.scripts.SetField(id, field, old) }, nil
}

// Load replaces everything that runs. If it fails, all of it stays.
func (g *game) Load(state scene.GameState) error {
	g.scripts.UseData()
	systems, err := newSystems(g.scripts.Systems())
	if err != nil {
		return err
	}
	var global, current *world
	switch hasGlobal := g.settings.Global.IsSet(); {
	case hasGlobal && state.Global != nil:
		if global, err = g.newWorld(*state.Global); err != nil {
			return err
		}
	case hasGlobal && state.Current.File == filekind.FileOf(g.settings.Global):
		// The global scene is being edited, so it runs alone.
		if global, err = g.newWorld(state.Current); err != nil {
			return err
		}
		state.Current = scene.State{Document: scene.Document{Format: scene.Format}}
	case hasGlobal:
		if global, err = g.openWorld(g.settings.Global); err != nil {
			return err
		}
	}
	if current, err = g.newWorld(state.Current); err != nil {
		g.end(global)
		return err
	}
	g.end(g.global)
	g.end(g.current)
	g.resume(systems, state.Systems)
	g.systems = systems
	g.global, g.current, g.editing = global, current, state.Editing
	g.wishes, g.pointer, g.focus = wishes{}, pointer{}, newFocus()
	g.speed = 1
	if state.Speed != nil {
		g.speed = state.Speed.Times
	}
	g.scenery.hide(g)
	g.scenery.stale = true
	g.wipe()
	g.sounds.stop()    // they start again where the systems say
	clear(g.templates) // the files may have changed
	return nil
}

// Save returns everything that runs, so that Load can continue from there.
func (g *game) Save() (state scene.GameState, err error) {
	g.scripts.Settle(g.spawnWished)
	g.carryOut()
	state.Speed = &scene.Speed{Times: g.speed}
	state.Editing = g.editing
	state.Systems = g.saveSystems()
	if state.Current, err = g.state(g.current); err != nil || g.global == nil {
		return state, err
	}
	global, err := g.state(g.global)
	state.Global = &global
	return state, err
}

// Types describes what the scripts have that the editor makes forms for, and the overlays.
func (g *game) Types() *api.Types {
	g.listOverlays()
	return g.overlays.types
}

// SetData replaces all data with that of the editor.
func (g *game) SetData(tables []api.DataTable) error {
	g.scenery.stale, g.scenery.data = true, true
	return g.scripts.SetData(tables)
}

// EditData makes an edit to the data.
func (g *game) EditData(edit data.Edit) error {
	g.scenery.stale, g.scenery.data = true, true
	return g.scripts.EditData(edit)
}

// RunTool lets a tool of the editor act, and says what it looks like then.
func (g *game) RunTool(call api.ToolCall) (api.ToolAnswer, error) { return g.scripts.RunTool(call) }

// ScriptNames returns the names of all scripts the game has.
func (g *game) ScriptNames() []api.ScriptName { return g.scripts.Names() }

// WindowPosition is where the game's window is on the screen.
func (g *game) WindowPosition() image.Point { return window.Position() }

// ScriptFields returns the fields of a running script as they are now.
func (g *game) ScriptFields(c *scene.Component) ([]api.Field, error) {
	for _, w := range g.worlds() {
		if id, ok := w.scripts[c]; ok {
			return g.scripts.Fields(id)
		}
	}
	return nil, fmt.Errorf("the %s component has no running script", c.Type)
}

// Surface returns the places at some points on the game's screen, as the children of an entity
// count them. In the 3D world that is on what is seen there apart from those children, or
// else on the ground of the entity. It leaves out points where nothing is.
func (g *game) Surface(entity api.EntityID, at []api.Vec2, eye *scene.Eye) (places []api.Vec3) {
	e := g.Entity(entity)
	if e == nil {
		return nil
	}
	g.arrange()
	if !e.Is3D() {
		back, ok := g.View(e).Mul(e.Inside()).Inverse()
		if e.Space() != nil || !ok {
			return nil // a flat thing in the 3D world has no such places
		}
		for _, p := range at {
			on := back.Apply(p)
			places = append(places, api.Vec3{X: on.X, Y: on.Y})
		}
		return places
	}
	lens := g.lensOf(eye)
	s, ok := g.sightOf(lens)
	back, some := e.World3D().Inverse()
	if !ok || !some {
		return nil
	}
	others := func(o *scene.Entity) []shape {
		if o != e && o.MovesWith(e) {
			return nil
		}
		return g.seen(o)
	}
	for _, place := range g.surfaceIn(s, lens, at, others, e.World3D().Origin()) {
		places = append(places, back.Apply(place))
	}
	return places
}

// PreviewSurface is Surface for the 3D world of a preview, where the ground is at height 0. It can
// go through what the preview shows by the name of something that is selected.
func (g *game) PreviewSurface(id int, at []api.Vec2, through bool) []api.Vec3 {
	i := slices.IndexFunc(g.previews.open, func(p *previewer) bool { return p.id == id })
	if i < 0 {
		return nil
	}
	p := g.previews.open[i]
	if p.game == nil || p.game.current == nil || !p.framed || p.first.World == nil || p.problem != "" {
		return nil
	}
	p.game.arrange()
	lens := p.game.lensOf(p.view(g).Eye)
	s, ok := p.game.sightOf(lens)
	if !ok {
		return nil
	}
	shapes := p.game.seen
	if through {
		shapes = func(e *scene.Entity) []shape {
			for _, ref := range p.script.Held {
				if held := p.game.Entity(ref.ID()); held != nil && (e == held || e.MovesWith(held)) {
					return nil
				}
			}
			return p.game.seen(e)
		}
	}
	return p.game.surfaceIn(s, lens, at, shapes, api.Vec3{})
}

// surfaceIn returns the places in the 3D world at some points on the game's screen: on the closest
// of the shapes, or else at the height of the ground. It leaves out points where nothing is.
func (g *game) surfaceIn(s sight, lens lens, at []api.Vec2, shapes func(*scene.Entity) []shape, ground api.Vec3) (places []api.Vec3) {
	parts := g.order(lens)
	for _, p := range at {
		if hits := g.seenAt(p, s, parts, shapes); len(hits) > 0 {
			places = append(places, hits[0].place)
		} else if on, ok := s.ray(p).Meets(ground, api.Vec3{Y: 1}); ok {
			places = append(places, on)
		}
	}
	return places
}
