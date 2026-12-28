package scene

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// TemplateDir is where a game has its templates.
const TemplateDir = "templates"

// Template is an entity, with everything that moves with it, to make copies
// from. Its file is a scene with one entity that has no parent.
type Template struct {
	entities []EntityData
	root     int // the index of the one without a parent
}

// LoadTemplate reads a template from the files of a game. Warnings are about content
// that is not used.
func LoadTemplate(files fs.FS, path string) (t *Template, warnings []string, err error) {
	s, warnings, err := Load(files, path)
	if err != nil {
		return nil, nil, err
	}
	doc, err := s.Document()
	if err != nil {
		return nil, nil, fmt.Errorf("load template %s: %w", path, err)
	}
	t = &Template{entities: doc.Entities, root: -1}
	for i, data := range doc.Entities {
		if data.Parent != "" {
			continue
		}
		if t.root >= 0 {
			return nil, nil, fmt.Errorf("load template %s: %q and %q both have no parent, but a template has one entity that all others move with", path, doc.Entities[t.root].Name, data.Name)
		}
		t.root = i
	}
	if t.root < 0 {
		return nil, nil, fmt.Errorf("load template %s: %w", path, errors.New("it has no entities"))
	}
	return t, warnings, nil
}

// Copy returns the entities of a copy at a position, and the ID of the one that
// the others move with. That one gets the parent, which can be empty. newID
// makes the IDs.
func (t *Template) Copy(parent string, position api.Vec2, newID func() string) (entities []EntityData, id string) {
	entities = copyWithIDs(t.entities, newID)
	entities[t.root].Parent = parent
	entities[t.root].Transform.Position = position
	return entities, entities[t.root].ID
}

// copyWithIDs returns the entities with new IDs, also where one is the parent
// of another.
func copyWithIDs(entities []EntityData, newID func() string) []EntityData {
	ids := map[string]string{} // from the originals to the copies
	for _, data := range entities {
		ids[data.ID] = newID()
	}
	copies := make([]EntityData, len(entities))
	for i, data := range entities {
		data.ID = ids[data.ID]
		if id, ok := ids[data.Parent]; ok {
			data.Parent = id
		}
		copies[i] = data
	}
	return copies
}
