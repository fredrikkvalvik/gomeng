package scene

import (
	"errors"
	"fmt"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// encodeTOML writes a document in a fixed order, so that saving an unchanged
// scene changes nothing.
func encodeTOML(doc Document) []byte {
	var w toml.Writer
	w.Field("format", toml.Int(int64(doc.Format)))
	w.Fields(doc.Unknown)
	for _, e := range doc.Entities {
		w.Header("entity")
		w.Field("id", toml.String(e.ID))
		w.Field("name", toml.String(e.Name))
		if e.Parent != "" {
			w.Field("parent", toml.String(e.Parent))
		}
		w.Field("position", toml.Vec2(e.Transform.Position))
		if e.Transform.Rotation != 0 {
			w.Field("rotation", toml.Float(e.Transform.Rotation))
		}
		if scale := e.Transform.Scale; scale != NewTransform().Scale {
			w.Field("scale", toml.Vec2(scale))
		}
		if e.Transform.Layer != 0 {
			w.Field("layer", toml.Int(int64(e.Transform.Layer)))
		}
		if e.Transform.Hidden {
			w.Field("hidden", "true")
		}
		if e.Transform.Tint != "" {
			w.Field("tint", toml.String(e.Transform.Tint))
		}
		if groups := e.Transform.Groups; len(groups) > 0 {
			list := make([]string, len(groups))
			for i, group := range groups {
				list[i] = toml.String(group)
			}
			w.Field("groups", "["+strings.Join(list, ", ")+"]")
		}
		w.Fields(e.Unknown)
		for _, c := range e.Components {
			w.Header("entity.component")
			w.Field("type", toml.String(c.Type))
			w.Fields(toml.FileNames(c.Fields))
		}
	}
	return w.Bytes()
}

// decodeTOML reads what encodeTOML writes. Keys it does not know end up in the
// Unknown fields.
func decodeTOML(data []byte) (Document, error) {
	t, _, err := toml.Decode(data)
	if err != nil {
		return Document{}, err
	}
	var doc Document
	t.Take("format", &doc.Format)
	for i, entity := range t.Tables("entity") {
		e, err := decodeEntity(entity)
		if err != nil {
			return Document{}, fmt.Errorf("entity %d %q: %w", i+1, e.Name, err)
		}
		doc.Entities = append(doc.Entities, e)
	}
	doc.Unknown = t.Rest()
	return doc, t.Err
}

func decodeEntity(keys map[string]any) (EntityData, error) {
	e := EntityData{Transform: NewTransform()}
	t := toml.TableOf(keys)
	t.Take("name", &e.Name)
	t.Take("id", &e.ID)
	t.Take("parent", &e.Parent)
	t.Take("position", &e.Transform.Position)
	t.Take("rotation", &e.Transform.Rotation)
	t.Take("scale", &e.Transform.Scale)
	t.Take("layer", &e.Transform.Layer)
	t.Take("hidden", &e.Transform.Hidden)
	t.Take("tint", &e.Transform.Tint)
	t.Take("groups", &e.Transform.Groups)
	for i, component := range t.Tables("component") {
		ct := toml.TableOf(component)
		var c ComponentData
		ct.Take("type", &c.Type)
		for _, f := range ct.Rest() {
			c.Fields = append(c.Fields, api.Field{Name: toml.UpperFirst(f.Name), Value: f.Value})
		}
		if ct.Err == nil && c.Type == "" {
			ct.Err = errors.New("it has no type")
		}
		if ct.Err != nil {
			return e, fmt.Errorf("component %d: %w", i+1, ct.Err)
		}
		e.Components = append(e.Components, c)
	}
	e.Unknown = t.Rest()
	return e, t.Err
}
