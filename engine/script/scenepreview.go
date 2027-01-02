package script

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// ScenePreviewer is implemented by scripts that show in the editor what they will make, before
// the game is played. Only the editor calls Preview: when the scene is opened, and again when a
// field of the script, the data or the code changes. Nothing of it is saved, and no time passes
// in it. Start and Update of the script are not called.
type ScenePreviewer interface {
	Preview(p ScenePreview)
}

func hasPreview(s Script) bool { _, ok := s.(ScenePreviewer); return ok }

// previewSeed is the Seed of every preview.
const previewSeed = 0

// inScene is the preview of a script in a scene.
type inScene struct {
	of      ScenePreviewer
	changed bool // it has to be called again
	showing showing
	spawned []EntityRef // those from Spawn, which the next call makes again
}

// update calls the function of the preview if something has changed.
func (s *inScene) update(ctx Context) {
	if lost := s.showing.lost(ctx); !s.changed && !lost {
		return
	}
	s.changed = false
	for _, e := range s.spawned {
		ctx.Destroy(e)
	}
	s.spawned = nil
	s.showing.call(ctx, func() { s.of.Preview(sceneContext{ctx, s}) })
}

// CreatePreview is Create for a script of which there is only the preview.
func (h *Host) CreatePreview(id int, name api.ScriptName, ctx api.Context) (err error) {
	defer catch(&err)
	create, ok := registry[name]
	if !ok {
		return fmt.Errorf("no script is named %q", name)
	}
	in := &instance{script: create()}
	of, ok := in.script.(ScenePreviewer)
	if !ok {
		return fmt.Errorf("the script %q has no preview", name)
	}
	in.preview = &inScene{of: of, changed: true}
	in.ctx = scriptContext{ctx, h, in}
	h.live[id] = in
	return nil
}

// sceneContext adds what only a preview in a scene can do.
type sceneContext struct {
	Context
	of *inScene
}

func (c sceneContext) Seed() int { return previewSeed }

func (c sceneContext) Spawn(template TemplateRef, position Vec2) EntityRef {
	return c.of.spawn(c.Context.Spawn(template, position))
}

func (c sceneContext) SpawnUnder(parent EntityRef, template TemplateRef, position Vec2) EntityRef {
	return c.of.spawn(c.Context.SpawnUnder(parent, template, position))
}

func (c sceneContext) Spawn3D(template TemplateRef, place Vec3) EntityRef {
	return c.of.spawn(c.Context.Spawn3D(template, place))
}

func (c sceneContext) SpawnUnder3D(parent EntityRef, template TemplateRef, place Vec3) EntityRef {
	return c.of.spawn(c.Context.SpawnUnder3D(parent, template, place))
}

func (s *inScene) spawn(e EntityRef) EntityRef {
	s.spawned = append(s.spawned, e)
	return e
}
