// Package lacks finds references in scenes that are empty although their field is not optional,
// or that point to something that is gone. The game, the editor and gomeng check all ask it,
// so they agree.
package lacks

import (
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Lack is such a reference.
type Lack struct {
	data.Lack
	Entity *scene.Entity
	On     *scene.Component
}

// Where says in which field of the scene it is.
func (l Lack) Where() string {
	return strings.Join(append([]string{l.Entity.Name, NameOf(l.On)}, l.Path...), ", ")
}

// In returns what the references in a scene or template lack. has says if something is there,
// see data.Has.
func In(s *scene.Scene, types api.Types, has func(data.Target) bool) (all []Lack) {
	there := func(to data.Target) bool {
		if to.Kind.What == api.RefEntity {
			id, err := api.NewEntityID(to.Name)
			return err == nil && s.Entity(id) != nil
		}
		return has(to)
	}
	for _, e := range s.Entities() {
		for _, c := range e.Components {
			known, fields, err := FieldsOf(s.Types(), types, c)
			if err != nil {
				continue // it cannot be saved either, which says what is wrong
			}
			// No reference starts with anything, because code cannot name what it would be.
			for _, lack := range data.Lacks(types, known, fields, nil, there) {
				all = append(all, Lack{lack, e, c})
			}
		}
	}
	return all
}

// NameOf is what the user calls a component: a script goes by its own name.
func NameOf(c *scene.Component) string {
	if script, ok := c.Data.(*scene.Script); ok {
		return script.Name
	}
	return string(c.Type)
}

// FieldsOf returns the fields of a component and what they are. A script that the game does
// not have has none.
func FieldsOf(components *scene.Catalogue, types api.Types, c *scene.Component) (known []api.FieldShape, fields []api.Field, err error) {
	script, ok := c.Data.(*scene.Script)
	if !ok {
		fields, err = c.Fields()
		return components.Fields(c.Type), fields, err
	}
	at := slices.IndexFunc(types.Scripts, func(t api.ScriptType) bool { return t.Name == script.Name })
	if at < 0 {
		return nil, nil, nil
	}
	return types.Scripts[at].Fields, script.Fields.Fields, nil
}
