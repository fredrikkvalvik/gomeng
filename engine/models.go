package engine

import (
	"fmt"
	"io/fs"
	"iter"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/model"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/space"
)

// models holds the 3D models of a game by path, each loaded once. One that is not there
// is nil.
type models map[api.ModelRef]*model.Model

// load makes sure the model at path is there. An empty path has not been chosen yet.
func (ms models) load(files fs.FS, path api.ModelRef) error {
	if !path.IsSet() || ms[path] != nil {
		return nil
	}
	ms[path] = nil // so that it is noticed when the file comes
	return ms.read(files, path)
}

// read takes the model from its file. If that fails, the old one stays.
func (ms models) read(files fs.FS, path api.ModelRef) error {
	m, err := model.Read(files, filekind.FileOf(path))
	if err != nil {
		return err
	}
	ms[path] = m
	return nil
}

// files goes through the files that the models come from.
func (ms models) files() iter.Seq[paths.InGame] {
	return func(yield func(paths.InGame) bool) {
		for path, m := range ms {
			if m == nil {
				if !yield(filekind.FileOf(path)) {
					return
				}
				continue
			}
			for _, file := range m.Files {
				if !yield(file) {
					return
				}
			}
		}
	}
}

// from returns the models that a file belongs to.
func (ms models) from(file paths.InGame) (from []api.ModelRef) {
	for path, m := range ms {
		if filekind.FileOf(path) == file || m != nil && slices.Contains(m.Files, file) {
			from = append(from, path)
		}
	}
	return from
}

// fetchModel loads the file of a Model, and says what is not there of what it names.
func (g *game) fetchModel(m *scene.Model) error {
	if m.Animation.IsSet() && m.Animation.Name() == "" { // from when there was only the name
		return fmt.Errorf("there is no model animation %q", m.Animation)
	}
	if err := g.models.load(g.source, m.Shown()); err != nil || !m.Animation.IsSet() {
		return err
	}
	if _, ok := g.models[m.Shown()].Animation(m.Animation.Name()); !ok {
		return fmt.Errorf("there is no model animation %q", m.Animation)
	}
	return nil
}

// posed is what a Model looked like the last time.
type posed struct {
	scene.Model
	from  *model.Model
	parts []model.Part
}

// poseOf returns the parts of a Model as they are now.
func (g *game) poseOf(c *scene.Component, m *scene.Model) []model.Part {
	from := g.models[m.Shown()]
	if from == nil {
		return nil
	}
	if last, ok := g.poses[c]; ok && last.Model == *m && last.from == from {
		return last.parts
	}
	a, _ := from.Animation(m.Animation.Name())
	parts := from.Pose(a, m.Time)
	g.poses[c] = posed{*m, from, parts}
	return parts
}

// modelSolids returns what a Model looks like, relative to its entity.
func (g *game) modelSolids(c *scene.Component, m *scene.Model) (solids []space.Thing) {
	for _, p := range g.poseOf(c, m) {
		solids = append(solids, space.Thing{Around: p.Box, Through: p.Through, Solid: &graphics.Solid{
			Mesh: p.Mesh, Place: p.Place, Tint: p.Tint, Texture: p.Texture, Cutoff: p.Cutoff, Both: p.Both, Lit: !p.Unlit,
		}})
	}
	return solids
}
