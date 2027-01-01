package editortest

import (
	"fmt"
	"os"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file is about entities that run and that are not in the scene that the editor has open.

// beside is a scene that runs next to the open one, or everything that scripts have made.
type beside struct {
	*scene.Scene
	file paths.InGame
	made bool
}

// Make makes an entity as a script does while the game plays, with others that move with it. It
// looks like a square of 32 pixels.
func (e *Editor) Make(name string, at api.Vec2, parts ...string) *Entity {
	e.t.Helper()
	e.step("a script makes %s", name)
	var id api.EntityID
	e.Game.now(func(r *run) {
		i := slices.IndexFunc(r.others, func(b beside) bool { return b.made })
		if i < 0 {
			i, r.others = len(r.others), append(r.others, beside{Scene: scene.New(), file: startScene, made: true})
		}
		in, count := r.others[i], len(r.others[i].Entities())
		made := func(n int) api.EntityID { return api.MustEntityID(fmt.Sprintf("made%d", count+n)) }
		id = made(0)
		size := api.Vec2{X: 32, Y: 32}
		add := scene.AddEntities{}
		for n, name := range append([]string{name}, parts...) {
			part := scene.EntityData{ID: made(n), Name: name, Transform: scene.NewTransform()}
			if n == 0 {
				part.Transform.Position = at
				const panel api.ComponentName = "Panel"
				part.Components = []scene.ComponentData{{Type: panel, Fields: []api.Field{{Name: api.SizeField, Value: vector(size)}}}}
			} else {
				part.Parent = id
			}
			add.Entities, add.At = append(add.Entities, part), append(add.At, count+n)
		}
		if _, err := in.Apply(add); err != nil {
			e.t.Fatal("make: ", err)
		}
		e.Game.moved(r)
	})
	e.settle()
	return &Entity{e, id, name}
}

func vector(v api.Vec2) api.Value {
	number := func(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }
	return api.Value{Kind: api.KindList, List: []api.Value{number(v.X), number(v.Y)}}
}

// GoTo makes the game go to another scene by its name, as a script does.
func (g *Game) GoTo(name string) {
	g.t.Helper()
	g.now(func(r *run) {
		file := filekind.FileOf(api.RefTo[api.SceneRef](name))
		r.others = slices.DeleteFunc(r.others, func(b beside) bool { return !b.made && b.file == r.current }) // it ends
		if err := r.runBeside(g.dir, file); err != nil {
			g.t.Fatal("go to: ", err)
		}
		r.current = file
		g.moved(r)
	})
	g.settle()
}

// runBeside runs a scene from its file next to the open one.
func (r *run) runBeside(dir paths.OnDisk, file paths.InGame) error {
	in, _, err := gameTypes().Load(os.DirFS(string(dir)), file)
	if err == nil {
		r.others = append(r.others, beside{Scene: in, file: file})
	}
	return err
}

// entity finds what runs by its ID, or returns nil.
func (r *run) entity(id api.EntityID) *scene.Entity {
	if e := r.scene.Entity(id); e != nil {
		return e
	}
	for _, b := range r.others {
		if e := b.Entity(id); e != nil {
			return e
		}
	}
	return nil
}

// all returns every entity that runs.
func (r *run) all() []*scene.Entity {
	all := slices.Clone(r.scene.Entities())
	for _, b := range r.others {
		all = append(all, b.Entities()...)
	}
	return all
}

// tellOthers says what the editor does not have, if that has changed.
func (r *run) tellOthers() []protocol.Message {
	now := protocol.Others{Scene: r.current}
	for _, b := range r.others {
		for _, e := range b.Entities() {
			name := protocol.EntityName{ID: e.ID(), Name: e.Name, Scene: b.file, Made: b.made, Hidden: e.IsHidden()}
			if e.Parent() != nil {
				name.Parent = e.Parent().ID()
			}
			now.Entities = append(now.Entities, name)
		}
	}
	if now.Scene == r.told.Scene && slices.Equal(now.Entities, r.told.Entities) {
		return nil
	}
	r.told = now
	return []protocol.Message{now}
}
