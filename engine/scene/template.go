package scene

import (
	"errors"
	"fmt"
	"io/fs"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Template is an entity, with everything that moves with it, to make copies
// from. Its file is a scene with one entity that has no parent.
type Template struct {
	entities []EntityData
	root     int  // the index of the one without a parent
	points   bool // something in it points to an entity
}

// LoadTemplate reads a template from the files of a game. Warnings are about content
// that is not used.
func (c *Catalogue) LoadTemplate(files fs.FS, path paths.InGame) (t *Template, warnings []string, err error) {
	return filler{types: c, files: files}.load(path)
}

// LoadToPlace reads a template that is to be placed in the file at path. It fails if the two
// would hold each other.
func (c *Catalogue) LoadToPlace(files fs.FS, template api.TemplateRef, path paths.InGame) (*Template, error) {
	var loop error
	t, _, err := filler{c, files, []paths.InGame{path}, &loop}.template(template)
	if err == nil {
		err = loop
	}
	return t, err
}

func (f filler) load(path paths.InGame) (t *Template, warnings []string, err error) {
	data, err := fs.ReadFile(f.files, string(path))
	if err != nil {
		return nil, nil, fmt.Errorf("load scene: %w", err)
	}
	s, warnings, err := filler{f.types, f.files, append(slices.Clone(f.open), path), f.loop}.decode(data)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene %s: %w", path, err)
	}
	doc, err := s.Document()
	if err != nil {
		return nil, nil, fmt.Errorf("load template %s: %w", path, err)
	}
	t = &Template{entities: doc.Entities, root: -1}
	for i, data := range doc.Entities {
		t.entities[i].Placed = nil // a copy has no use for which part comes from where
		if data.Parent.IsSet() {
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
	t.points = pointToEntities(t.entities)
	return t, warnings, nil
}

// Copy returns the entities of a copy at a position, and the ID of the one that
// the others move with. That one gets the parent, which can be empty. newID
// makes the IDs. What points from one entity of the template to another does the same in the
// copy.
func (t *Template) Copy(parent api.EntityID, position api.Vec2, newID func() api.EntityID) (entities []EntityData, id api.EntityID) {
	entities, ids := copyWithIDs(t.entities, newID)
	if t.points {
		redirect(entities, ids)
	}
	entities[t.root].Parent = parent
	entities[t.root].Transform.Position = position
	return entities, entities[t.root].ID
}

// Is3D says if the entity of the template has a place in the 3D world.
func (t *Template) Is3D() bool {
	return slices.ContainsFunc(t.entities[t.root].Components, func(c ComponentData) bool { return c.Type == api.Transform3DComponent })
}

// Copy3D is Copy for a template that is 3D.
func (t *Template) Copy3D(parent api.EntityID, place api.Vec3, newID func() api.EntityID) (entities []EntityData, id api.EntityID) {
	entities, id = t.Copy(parent, api.Vec2{}, newID)
	entities[t.root].SetPosition3D(place)
	return entities, id
}

// SetPosition3D gives the entity a place in the 3D world, if it is 3D. It leaves the
// components that it may share with others alone.
func (e *EntityData) SetPosition3D(place api.Vec3) {
	e.Components = slices.Clone(e.Components)
	for i, c := range e.Components {
		if c.Type != api.Transform3DComponent {
			continue
		}
		at := api.Value{Kind: api.KindList}
		for _, part := range []float64{place.X, place.Y, place.Z} {
			at.List = append(at.List, api.Value{Kind: api.KindFloat, Float: part})
		}
		e.Components[i].Fields = setField(c.Fields, api.PositionField, at)
	}
}

// copyWithIDs returns the entities with new IDs, also where one is the parent
// of another, and which ID each has now. Where one points to another, see redirect.
func copyWithIDs(entities []EntityData, newID func() api.EntityID) (copies []EntityData, ids map[api.EntityID]api.EntityID) {
	ids = map[api.EntityID]api.EntityID{} // from the originals to the copies
	for _, data := range entities {
		if data.Placed == nil || data.isTop() {
			ids[data.ID] = newID()
		}
	}
	for _, data := range entities {
		if data.Placed != nil && !data.isTop() {
			ids[data.ID] = partID(ids[data.Placed.Top], data.Placed.Part)
		}
	}
	copies = make([]EntityData, len(entities))
	for i, data := range entities {
		data.ID = ids[data.ID]
		if id, ok := ids[data.Parent]; ok {
			data.Parent = id
		}
		if data.Placed != nil {
			data.Placed = data.Placed.clone()
			data.Placed.Top = ids[data.Placed.Top]
		}
		copies[i] = data
	}
	return copies, ids
}
