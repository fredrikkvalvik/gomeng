package scene

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Format is the version of the stored data. Raise it when old data needs
// converting. Without placed templates it is still 1, so that nothing changes in
// the files that do not have them.
const Format = 2

// Document is a scene as plain data. Scene files store it as TOML; gob can
// store it as it is.
type Document struct {
	Format   int
	Entities []EntityData
	Unknown  []api.Field // fields this version does not know
}

// EntityData is an Entity as plain data.
type EntityData struct {
	ID         api.EntityID
	Name       string
	Parent     api.EntityID // or empty
	Transform  Transform
	Components []ComponentData
	Unknown    []api.Field
	Placed     *Placed // if it comes from a template that is placed in the scene
}

// ComponentData is a Component as plain data.
type ComponentData struct {
	Type   api.ComponentName
	Fields []api.Field
}

// Document returns the scene as plain data.
func (s *Scene) Document() (Document, error) {
	doc := Document{Format: 1, Unknown: s.unknown}
	for _, e := range s.entities {
		data, err := e.data()
		if err != nil {
			return Document{}, err
		}
		if data.Placed != nil {
			doc.Format = Format
		}
		doc.Entities = append(doc.Entities, data)
	}
	return doc, nil
}

func (e *Entity) data() (EntityData, error) {
	data := EntityData{ID: e.id, Name: e.Name, Transform: e.Transform, Unknown: e.unknown, Placed: e.placed.clone()}
	if e.parent != nil {
		data.Parent = e.parent.id
	}
	for _, c := range e.Components {
		cd, err := c.data()
		if err != nil {
			return EntityData{}, fmt.Errorf("entity %s: %w", e, err)
		}
		data.Components = append(data.Components, cd)
	}
	return data, nil
}

func (c *Component) data() (ComponentData, error) {
	fields, err := c.Fields()
	return ComponentData{Type: c.Type, Fields: fields}, err
}

// FromDocument builds a scene. Components and fields it cannot use are kept
// for saving and reported as warnings.
func (c *Catalogue) FromDocument(doc Document) (s *Scene, warnings []string, err error) {
	if doc.Format < 1 || doc.Format > Format {
		return nil, nil, fmt.Errorf("format %d is not supported: this version reads up to %d", doc.Format, Format)
	}
	s = &Scene{types: c, unknown: doc.Unknown, byID: make(map[api.EntityID]*Entity, len(doc.Entities))}
	for _, f := range doc.Unknown {
		warnings = append(warnings, fmt.Sprintf("unknown field %s", f.Name))
	}
	for _, data := range doc.Entities {
		e, unused, err := c.entity(data)
		if err != nil {
			return nil, nil, err
		}
		if other := s.byID[data.ID]; other != nil {
			return nil, nil, fmt.Errorf("entities %s and %s have the same ID", other, e)
		}
		warnings = append(warnings, unused...)
		s.put(append(s.entities, e), e)
	}
	// Parents come last, because a parent may be listed after its children.
	find := func(id api.EntityID) *Entity { return s.byID[id] }
	for i, data := range doc.Entities {
		if err := connect(s.entities[i], data.Parent, find); err != nil {
			return nil, nil, err
		}
	}
	for _, e := range s.entities {
		if err := e.checkSpace(); err != nil {
			return nil, nil, err
		}
	}
	return s, append(warnings, s.LinkProblems()...), nil
}

// entity builds an entity, still without its parent.
func (c *Catalogue) entity(data EntityData) (e *Entity, warnings []string, err error) {
	if !data.ID.IsSet() {
		return nil, nil, fmt.Errorf("entity %q has no ID", data.Name)
	}
	e = &Entity{id: data.ID, Name: data.Name, Transform: data.Transform, unknown: data.Unknown, placed: data.Placed.clone()}
	for _, f := range data.Unknown {
		warnings = append(warnings, fmt.Sprintf("entity %s: unknown field %s", e, f.Name))
	}
	for _, cd := range data.Components {
		made, unused := c.component(cd)
		for _, w := range unused {
			warnings = append(warnings, fmt.Sprintf("entity %s: %s", e, w))
		}
		e.Components = append(e.Components, made)
	}
	return e, warnings, nil
}

// gone says what to do about components and fields that there were once.
var gone = map[string]string{
	"Music":             "add a sound.Music, from packages/sound",
	"Theme.ButtonSound": "add a sound.Buttons beside the Theme, from packages/sound",
	"Tilemap.Image":     "make an entry in data/sheets.toml with the image, and choose it as the Sheet",
	"Tilemap.TileSize":  "set CellSize, and the FrameSize of the sheet",
	"Tilemap.Groups":    "groups belong to the sheet, where frames are counted from 0",
}

func (c *Catalogue) component(data ComponentData) (made *Component, warnings []string) {
	made, err := c.New(data.Type)
	if err != nil {
		if advice, ok := gone[string(data.Type)]; ok {
			err = fmt.Errorf("there is no component %s any more: %s", data.Type, advice)
		}
		return &Component{Type: data.Type, unknown: data.Fields}, []string{err.Error()}
	}
	if made.Data == nil {
		made.unknown = c.complete(data.Type, data.Fields)
		return made, nil
	}
	for _, f := range data.Fields {
		if err := value.SetField(made.Data, f.Name, f.Value); err != nil {
			if advice, ok := gone[string(data.Type)+"."+string(f.Name)]; ok {
				err = fmt.Errorf("there is no field %s any more: %s", f.Name, advice)
			}
			warnings = append(warnings, fmt.Sprintf("component %s: %v", data.Type, err))
			made.unknown = append(made.unknown, f)
		}
	}
	return made, warnings
}

// connect gives an entity the parent with the given ID, or none if it is empty.
func connect(e *Entity, parent api.EntityID, find func(id api.EntityID) *Entity) error {
	if !parent.IsSet() {
		return e.SetParent(nil)
	}
	p := find(parent)
	if p == nil {
		return fmt.Errorf("entity %s: there is no parent %s", e, parent)
	}
	return e.SetParent(p)
}
