package scene

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Format is the version of the stored data. Raise it when old data needs
// converting.
const Format = 1

// Document is a scene as plain data. Scene files store it as TOML; gob can
// store it as it is.
type Document struct {
	Format   int
	Entities []EntityData
	Unknown  []api.Field // fields this version does not know
}

// EntityData is an Entity as plain data.
type EntityData struct {
	ID         string
	Name       string
	Parent     string // an ID, or empty
	Transform  Transform
	Components []ComponentData
	Unknown    []api.Field
}

// ComponentData is a Component as plain data.
type ComponentData struct {
	Type   string
	Fields []api.Field
}

// Document returns the scene as plain data.
func (s *Scene) Document() (Document, error) {
	doc := Document{Format: Format, Unknown: s.unknown}
	for _, e := range s.entities {
		data := EntityData{ID: e.id, Name: e.Name, Transform: e.Transform, Unknown: e.unknown}
		if e.parent != nil {
			data.Parent = e.parent.id
		}
		for _, c := range e.Components {
			fields, err := c.Fields()
			if err != nil {
				return Document{}, fmt.Errorf("entity %s: %w", e, err)
			}
			data.Components = append(data.Components, ComponentData{Type: c.Type, Fields: fields})
		}
		doc.Entities = append(doc.Entities, data)
	}
	return doc, nil
}

// FromDocument builds a scene. Components and fields it cannot use are kept
// for saving and reported as warnings.
func FromDocument(doc Document) (s *Scene, warnings []string, err error) {
	if doc.Format < 1 || doc.Format > Format {
		return nil, nil, fmt.Errorf("format %d is not supported: this version reads up to %d", doc.Format, Format)
	}
	warn := func(format string, args ...any) { warnings = append(warnings, fmt.Sprintf(format, args...)) }

	s = &Scene{unknown: doc.Unknown}
	for _, f := range doc.Unknown {
		warn("unknown field %s", f.Name)
	}
	for _, data := range doc.Entities {
		e := &Entity{id: data.ID, Name: data.Name, Transform: data.Transform, unknown: data.Unknown}
		if data.ID == "" {
			return nil, nil, fmt.Errorf("entity %q has no ID", data.Name)
		}
		if other := s.Entity(data.ID); other != nil {
			return nil, nil, fmt.Errorf("entities %s and %s have the same ID", other, e)
		}
		for _, f := range data.Unknown {
			warn("entity %s: unknown field %s", e, f.Name)
		}
		for _, cd := range data.Components {
			c, err := NewComponent(cd.Type)
			if err != nil {
				warn("entity %s: %v", e, err)
				c = &Component{Type: cd.Type, unknown: cd.Fields}
				e.Components = append(e.Components, c)
				continue
			}
			for _, f := range cd.Fields {
				if err := value.SetField(c.Data, f.Name, f.Value); err != nil {
					warn("entity %s: component %s: %v", e, cd.Type, err)
					c.unknown = append(c.unknown, f)
				}
			}
			e.Components = append(e.Components, c)
		}
		s.entities = append(s.entities, e)
	}
	// Parents come last, because a parent may be listed after its children.
	for i, data := range doc.Entities {
		if data.Parent == "" {
			continue
		}
		e, parent := s.entities[i], s.Entity(data.Parent)
		if parent == nil {
			return nil, nil, fmt.Errorf("entity %s: there is no parent %s", e, data.Parent)
		}
		if err := e.SetParent(parent); err != nil {
			return nil, nil, err
		}
	}
	return s, warnings, nil
}
