package engine

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// world is a running scene: its entities and their scripts.
type world struct {
	file    string // where the scene is from; empty if it is from nowhere
	scene   *scene.Scene
	scripts map[*scene.Component]int // what the script manager calls them
	made    map[string]bool          // the IDs of the entities that scripts made
	strayed bool                     // scripts have made or removed entities
	groups  map[string]*groupVolume  // of sounds
	loops   []scene.LoopState        // that go on once everything runs
}

// newWorld makes what a state describes. Scripts that have a state continue
// from it.
func (g *game) newWorld(state scene.State) (*world, error) {
	s, warnings, err := scene.FromDocument(state.Document)
	if err != nil {
		return nil, err
	}
	g.logUnused(warnings)
	w := &world{file: state.File, scene: s, scripts: map[*scene.Component]int{}, made: map[string]bool{}, strayed: state.Strayed, groups: groupsOf(state), loops: state.Loops}
	for _, id := range state.Made {
		w.made[id] = true
	}
	if err := g.follow(w); err != nil {
		g.end(w)
		return nil, err
	}
	for _, script := range state.Scripts {
		if e := s.Entity(script.Entity); e != nil && script.Component >= 0 && script.Component < len(e.Components) {
			if id, ok := w.scripts[e.Components[script.Component]]; ok {
				g.scripts.Restore(id, script.Snapshot)
			}
		}
	}
	return w, nil
}

// end removes the scripts of a world. Its entities stay as they are.
func (g *game) end(w *world) {
	if w == nil {
		return
	}
	for _, id := range w.scripts {
		g.scripts.Remove(id)
	}
	clear(w.scripts)
}

// state returns the world as it is now, so that newWorld can continue from
// there.
func (g *game) state(w *world) (state scene.State, err error) {
	state.File, state.Strayed = w.file, w.strayed
	g.saveSounds(w, &state)
	if state.Document, err = w.scene.Document(); err != nil {
		return state, err
	}
	for _, e := range w.scene.Entities() {
		if w.made[e.ID()] {
			state.Made = append(state.Made, e.ID())
		}
		for i, c := range e.Components {
			id, ok := w.scripts[c]
			if !ok {
				continue
			}
			if snap, started := g.scripts.Save(id); started {
				state.Scripts = append(state.Scripts, scene.ScriptState{Entity: e.ID(), Component: i, Snapshot: snap})
			}
		}
	}
	return state, nil
}

// follow loads and starts what is new in a world's scene, and removes the
// scripts of what is gone.
func (g *game) follow(w *world) error {
	g.arranged = false
	there := map[*scene.Component]bool{}
	for _, e := range w.scene.Entities() {
		if err := g.prepare(w, e); err != nil {
			return err
		}
		for _, c := range e.Components {
			there[c] = true
		}
	}
	for c, id := range w.scripts {
		if !there[c] {
			g.scripts.Remove(id)
			delete(w.scripts, c)
		}
	}
	return nil
}

// prepare loads what an entity's components need, and attaches the scripts that
// do not run yet.
func (g *game) prepare(w *world, e *scene.Entity) error {
	if err := checkColors(e.Transform.Tint); err != nil {
		return fmt.Errorf("entity %s: tint: %w", e, err)
	}
	for _, c := range e.Components {
		if err := g.fetch(c); err != nil {
			g.warnOfLack(err, e)
		}
		if err := g.check(c); err != nil {
			return fmt.Errorf("entity %s: %w", e, err)
		}
		s, ok := c.Data.(*scene.Script)
		if _, running := w.scripts[c]; !ok || running {
			continue
		}
		id, err := g.scripts.Attach(s.Name, s.Fields.Fields, scriptContext{scriptEntity{e, g}, s.Name})
		if err != nil {
			return fmt.Errorf("entity %s: attach script: %w", e, err)
		}
		w.scripts[c] = id
	}
	return nil
}

// fetch loads the images and models that a component shows, and says what is not there. An edit
// or a script that causes this is refused. A scene can have it, because sheets and
// images change without it; the component then shows nothing there.
func (g *game) fetch(c *scene.Component) error {
	switch data := c.Data.(type) {
	case *scene.Sprite:
		return g.fetchSprite(data)
	case *scene.Tilemap:
		return g.fetchTilemap(data)
	case *scene.Model:
		return g.fetchModel(data)
	case *scene.Panel:
		return g.images.loadAll(g.source, data.Image)
	case *scene.Button:
		return g.images.loadAll(g.source, data.Image, data.Pointed, data.Held, data.Off)
	case *scene.Theme:
		return g.images.loadAll(g.source, data.PanelImage, data.ButtonImage, data.ButtonPointed, data.ButtonHeld, data.ButtonOff)
	}
	return nil
}

// lack is something that is not there for a component.
type lack struct {
	entity  *scene.Entity
	problem error
}

// lacking returns the components of a world for which something is not there.
func (g *game) lacking(w *world) map[*scene.Component]lack {
	lacking := map[*scene.Component]lack{}
	for _, e := range w.scene.Entities() {
		for _, c := range e.Components {
			if err := g.fetch(c); err != nil {
				lacking[c] = lack{e, err}
			}
		}
	}
	return lacking
}

// isNew says if something is not there now that was not missing before, both as
// fetch says it. What was missing already is no reason to refuse a change.
func isNew(before, now error) bool {
	return now != nil && (before == nil || before.Error() != now.Error())
}

// newLack returns an error if a component lacks something that it did not lack
// before.
func (g *game) newLack(w *world, before map[*scene.Component]lack) error {
	for c, now := range g.lacking(w) {
		if isNew(before[c].problem, now.problem) {
			return fmt.Errorf("entity %s: %w", now.entity, now.problem)
		}
	}
	return nil
}

// lookAgain finds out what everything can show now that images or sheets have
// changed.
func (g *game) lookAgain() {
	g.arranged = false
	for _, w := range g.worlds() {
		for _, lack := range g.lacking(w) {
			g.warnOfLack(lack.problem, lack.entity)
		}
	}
}

// warnOfLack warns about something that is not there, once for all entities that
// need it.
func (g *game) warnOfLack(err error, e *scene.Entity) {
	if problem := err.Error(); !g.warned[problem] {
		g.warned[problem] = true
		g.logger().Warn("something cannot be shown", "entity", e, "error", err)
	}
}

// check says what is wrong with a component by itself, and loads its fonts and
// sounds.
func (g *game) check(c *scene.Component) error {
	switch data := c.Data.(type) {
	case *scene.Tilemap:
		return data.Check()
	case *scene.Projection:
		if size := data.Right.X*data.Down.Y - data.Right.Y*data.Down.X; !(size != 0) || math.IsNaN(size) || math.IsInf(size, 0) {
			return errors.New("a projection must go two different ways: Right and Down cannot be on one line")
		}
	case *scene.Text:
		return g.fonts.check(data)
	case *scene.Camera:
		if !(data.Zoom > 0) { // so that it is not NaN either
			return errors.New("the zoom of a camera must be more than 0")
		}
	case *scene.Shape:
		if data.Size.X < 0 || data.Size.Y < 0 || data.Size.Z < 0 {
			return errors.New("the size of a shape cannot be less than 0")
		}
		return errors.Join(checkColors(data.Color), checkChoice("the form of a shape", data.Form))
	case *scene.Facing:
		return checkChoice("the turn of a facing", data.Turn)
	case *scene.Light:
		if data.Strength < 0 || data.Reach < 0 {
			return errors.New("the strength and the reach of a light cannot be less than 0")
		}
		return checkColors(data.Color)
	case *scene.Surroundings:
		return checkColors(data.Sky, data.Light, data.Fog)
	case *scene.Camera3D:
		if data.Angle < 0 || data.Angle > widest {
			return fmt.Errorf("the angle of a camera must be from 0 to %v", float64(widest))
		}
		if !(data.Far > 0) || data.Angle == 0 && !(data.Height > 0) {
			return errors.New("a camera must see some way: its Far, and without an angle its Height, must be more than 0")
		}
	case *scene.View3D:
		if !(data.Size.X > 0 && data.Size.Y > 0) || data.Pixels < 0 || data.Pixels > largestView {
			return fmt.Errorf("the size of a view must be more than 0, and its pixels from 0 to %d", largestView)
		}
	case *scene.Panel:
		if data.Size.X < 0 || data.Size.Y < 0 {
			return errors.New("the size of a panel cannot be less than 0")
		}
		if data.Edge < 0 {
			return errors.New("the edge of a panel cannot be less than 0")
		}
		return checkColors(data.Color, data.Border)
	case *scene.Button:
		if data.Size.X < 0 || data.Size.Y < 0 {
			return errors.New("the size of a button cannot be less than 0")
		}
		if data.Edge < 0 {
			return errors.New("the edge of a button cannot be less than 0")
		}
		return checkColors(data.Color, data.Border)
	case *scene.Area:
		if data.Size.X < 0 || data.Size.Y < 0 {
			return errors.New("the size of an area cannot be less than 0")
		}
	case *scene.Theme:
		if data.TextSize < 0 {
			return errors.New("the text size of a theme cannot be less than 0")
		}
		return errors.Join(checkColors(data.TextColor), g.fonts.load(data.Font), g.sounds.load(data.ButtonSound))
	case *scene.Music:
		return g.checkMusic(data)
	case *scene.Stack:
		return errors.Join(
			oneOf("the direction of a stack", data.Direction, scene.DirectionColumn, scene.DirectionRow),
			oneOf("the align of a stack", data.Align, scene.AlignStart, scene.AlignCenter, scene.AlignEnd))
	case *scene.Anchor:
		return oneOf("the side of an anchor", data.Side, scene.Sides...)
	}
	return nil
}

func (g *game) checkMusic(m *scene.Music) error {
	if m.Volume < 0 || m.Volume > 1 {
		return errors.New("the volume of music must be from 0 to 1")
	}
	return g.sounds.load(m.File)
}

// checkColors says what is wrong with colors, which can be empty.
func checkColors(colors ...string) error {
	for _, c := range colors {
		if _, err := parseColor(c); c != "" && err != nil {
			return err
		}
	}
	return nil
}

// checkChoice is oneOf for a type that knows its choices.
func checkChoice[T interface {
	~string
	Choices() []string
}](what string, value T) error {
	return oneOf(what, string(value), value.Choices()...)
}

func oneOf(what, value string, choices ...string) error {
	if slices.Contains(choices, value) {
		return nil
	}
	return fmt.Errorf("%s must be one of %s, not %q", what, strings.Join(choices, ", "), value)
}

// wishes are what scripts have asked for. They are carried out at the end of
// the update, so that no script sees the scene change halfway through.
type wishes struct {
	spawn   []newborn
	destroy []string      // IDs
	scene   api.SceneName // the name of the one to switch to, if any
	save    string        // the name for a save, if any
	load    string        // the name of a save to go on with, if any
	quit    bool
}

// newborn is a copy of a template that is not in a scene yet.
type newborn struct {
	parent   string // an ID, or empty
	entities []scene.EntityData
}

// mostSpeed is the highest speed. Every whole number is an update more, so a
// very high one would make the game stand still.
const mostSpeed = 10

// step lets dt seconds pass, and does what the scripts ask for. At a higher
// speed than 1, the scripts update more often, so that nothing moves further in
// one update than it would otherwise.
func (g *game) step(dt float64) {
	times := max(int(math.Ceil(g.speed)), 1)
	gameTime, realTime := dt*g.speed/float64(times), dt
	for range times {
		speed, current := g.speed, g.current
		g.scripts.Update(func(ctx api.Context) float64 {
			if ctx.(scriptContext).entity.IsRealtime() {
				return realTime
			}
			return gameTime
		}, g.spawnWished)
		g.updateSystems(gameTime)
		g.animate(gameTime, realTime)
		g.carryOut()
		realTime = 0 // it has passed
		if g.current != current {
			g.begin() // so that nobody sees a scene that is not ready
			break
		}
		if g.over {
			break
		}
		if g.speed != speed {
			break // the rest was for how things were
		}
	}
	g.arrange()
	g.refocus()
}

// begin starts the scripts that are new, without letting time pass. What they
// want removed goes at once. Other wishes, such as for another scene, wait for the
// end of the next update: two scenes that lead to each other would go on for ever.
func (g *game) begin() {
	g.scripts.Begin(g.spawnWished)
	gone := g.wishes.destroy
	g.wishes.destroy = nil
	g.destroy(gone...)
}

// carryOut does what scripts have asked for, except for new entities, which are
// there already.
func (g *game) carryOut() {
	wished := g.wishes
	g.wishes = wishes{spawn: wished.spawn} // too many for one update
	if g.alone {
		wished.scene, wished.save, wished.load, wished.quit = "", "", "", false
	}
	g.destroy(wished.destroy...)
	if wished.save != "" {
		if err := g.saveGame(wished.save); err != nil {
			g.logger().Error("game not saved", "name", wished.save, "error", err)
		}
	}
	if wished.quit {
		g.over = true
		return
	}
	if wished.load != "" {
		if err := g.loadGame(wished.load); err != nil {
			g.logger().Error("saved game not loaded", "name", wished.load, "error", err)
			g.scripts.Post("", api.GameNotLoaded{Name: wished.load, Newer: errors.Is(err, errNewer)})
		}
	} else if wished.scene != "" {
		g.wishes = wishes{}
		if err := g.switchScene(wished.scene); err != nil {
			g.logger().Error("scene not switched", "error", err)
		}
	}
}

// spawn plans a copy of a template and returns the ID it will have. The parent
// can be empty.
func (g *game) spawn(parent, template string, position api.Vec2) (id string, err error) {
	t, err := g.template(template)
	if err != nil {
		return "", err
	}
	if t.Is3D() {
		return "", fmt.Errorf("the template %s is 3D, so it needs a place in the 3D world: use Spawn3D or SpawnUnder3D", template)
	}
	entities, id := t.Copy(parent, position, g.newID)
	g.wishes.spawn = append(g.wishes.spawn, newborn{parent, entities})
	return id, nil
}

// spawn3D is spawn for a template that is 3D.
func (g *game) spawn3D(parent, template string, place api.Vec3) (id string, err error) {
	t, err := g.template(template)
	if err != nil {
		return "", err
	}
	if !t.Is3D() {
		return "", fmt.Errorf("the template %s has no Transform3D, so it has no place in the 3D world: use Spawn or SpawnUnder", template)
	}
	entities, id := t.Copy3D(parent, place, g.newID)
	g.wishes.spawn = append(g.wishes.spawn, newborn{parent, entities})
	return id, nil
}

// template returns a template, which is loaded once.
func (g *game) template(name string) (*scene.Template, error) {
	if t, ok := g.templates[name]; ok {
		return t, nil
	}
	t, warnings, err := scene.LoadTemplate(g.source, templatePath(name))
	if err != nil {
		return nil, err
	}
	g.logUnused(warnings)
	g.templates[name] = t
	return t, nil
}

// newID returns one that nothing has yet, and nothing that waits to be made.
func (g *game) newID() string {
	id := scene.NewID()
	for g.promised[id] || g.Entity(id) != nil {
		id = scene.NewID()
	}
	if g.promised == nil {
		g.promised = map[string]bool{}
	}
	g.promised[id] = true
	return id
}

// spawnWished adds the entities that scripts have asked for to the scene of
// their parent, or the current one if they have none. It says if there were any.
func (g *game) spawnWished() bool {
	wished := g.wishes.spawn
	g.wishes.spawn = nil
	for _, n := range wished {
		w := g.current
		if n.parent != "" {
			if w = g.worldOf(n.parent); w == nil {
				continue // the parent is gone
			}
		}
		if err := g.add(w, n.entities); err != nil {
			g.logger().Error("entity not made", "error", err)
		}
	}
	if len(g.wishes.spawn) == 0 {
		clear(g.promised) // they are in a scene now, or will never be
	}
	return len(wished) > 0
}

// add puts entities in a running scene.
func (g *game) add(w *world, entities []scene.EntityData) error {
	g.arranged = false
	undo, err := w.scene.Apply(atTheEnd(w.scene, entities))
	if err != nil {
		return err
	}
	for _, data := range entities {
		if err := g.prepare(w, w.scene.Entity(data.ID)); err != nil {
			_, undoErr := w.scene.Apply(undo)
			return errors.Join(err, undoErr, g.follow(w))
		}
	}
	for _, data := range entities {
		w.made[data.ID] = true
	}
	w.strayed = true
	return nil
}

// atTheEnd returns the edit that adds entities after all others.
func atTheEnd(s *scene.Scene, entities []scene.EntityData) scene.AddEntities {
	add := scene.AddEntities{Entities: entities}
	for i := range entities {
		add.At = append(add.At, len(s.Entities())+i)
	}
	return add
}

// destroy removes entities. Some may be gone already, for example with their
// parent. What belonged to them is cleaned up once for all of them, because that
// goes through the whole scene.
func (g *game) destroy(ids ...string) {
	changed := map[*world]bool{}
	for _, id := range ids {
		w := g.worldOf(id)
		if w == nil {
			continue
		}
		if _, err := w.scene.Apply(scene.RemoveEntity{Entity: id}); err != nil {
			g.logger().Error("entity not removed", "error", err)
			continue
		}
		changed[w] = true
	}
	for w := range changed {
		w.strayed = true
		if err := g.follow(w); err != nil {
			g.logger().Error("scripts of a removed entity not removed", "error", err)
		}
		there := map[string]bool{}
		for _, e := range w.scene.Entities() {
			there[e.ID()] = true
		}
		maps.DeleteFunc(w.made, func(id string, _ bool) bool { return !there[id] })
	}
}

// switchScene goes to another scene, from its beginning. If it fails, the
// current one stays.
func (g *game) switchScene(name api.SceneName) error {
	next, err := g.openWorld(scenePath(name))
	if err != nil {
		return err
	}
	g.pointer.leave(g.current)
	g.end(g.current)
	g.current, g.arranged, g.speed = next, false, 1
	return nil
}

// openWorld starts the scene in a file from its beginning.
func (g *game) openWorld(path string) (*world, error) {
	s, warnings, err := scene.Load(g.source, path)
	if err != nil {
		return nil, err
	}
	g.logUnused(warnings)
	doc, err := s.Document()
	if err != nil {
		return nil, err
	}
	return g.newWorld(scene.State{File: path, Document: doc})
}

// worlds returns the running ones, in the order they are drawn.
func (g *game) worlds() []*world {
	return slices.DeleteFunc([]*world{g.global, g.current}, func(w *world) bool { return w == nil })
}

// worldOf returns the world that an entity is in, or nil.
func (g *game) worldOf(id string) *world {
	for _, w := range g.worlds() {
		if w.scene.Entity(id) != nil {
			return w
		}
	}
	return nil
}

// Entity returns the entity with the given ID, or nil.
func (g *game) Entity(id string) *scene.Entity {
	return g.find(func(e *scene.Entity) bool { return e.ID() == id })
}

// find returns the first entity that is right, or nil. The current scene comes
// before the global one.
func (g *game) find(right func(*scene.Entity) bool) *scene.Entity {
	for _, w := range g.searched() {
		for _, e := range w.scene.Entities() {
			if right(e) {
				return e
			}
		}
	}
	return nil
}

// all returns all entities that are right, as scripts see them.
func (g *game) all(right func(*scene.Entity) bool) []api.Entity {
	var all []api.Entity
	for _, w := range g.searched() {
		for _, e := range w.scene.Entities() {
			if right(e) {
				all = append(all, scriptEntity{e, g})
			}
		}
	}
	return all
}

// searched returns the worlds in the order in which they are searched.
func (g *game) searched() []*world {
	return slices.DeleteFunc([]*world{g.current, g.global}, func(w *world) bool { return w == nil })
}
