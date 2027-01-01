package scene

import (
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// What a placed template can have for itself, next to its name and its scale.
const (
	layerField  api.FieldName = "Layer"
	hiddenField api.FieldName = "Hidden"
	tintField   api.FieldName = "Tint"
)

// ownValue is the key of a value that is not that of the template.
const ownValue api.FieldName = "value"

// encodeTOML writes a document in a fixed order, so that saving an unchanged
// scene changes nothing.
func encodeTOML(doc Document) []byte {
	var w toml.Writer
	w.Field("format", toml.Int(int64(doc.Format)))
	w.Fields(doc.Unknown)
	for _, e := range links(doc.Entities) {
		w.Header("entity")
		w.Field("id", toml.String(string(e.ID)))
		if e.Placed != nil {
			writeLink(&w, e)
			continue
		}
		w.Field("name", toml.String(e.Name))
		if e.Parent.IsSet() {
			w.Field("parent", toml.String(string(e.Parent)))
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
		if e.Transform.Tint.IsSet() {
			w.Field("tint", toml.String(string(e.Transform.Tint)))
		}
		w.Fields(e.Unknown)
		for _, c := range e.Components {
			w.Header("entity.component")
			w.Field("type", toml.String(string(c.Type)))
			w.Fields(toml.FileNames(c.Fields))
		}
	}
	return w.Bytes()
}

// writeLink writes a placed template. What was set for the one at its top is with it, and
// the rest is in tables of their own, one for each value.
func writeLink(w *toml.Writer, e EntityData) {
	w.Field("template", toml.String(e.Placed.Template.String()))
	if e.Parent.IsSet() {
		w.Field("parent", toml.String(string(e.Parent)))
	}
	w.Field("position", toml.Vec2(e.Transform.Position))
	if e.Transform.Rotation != 0 {
		w.Field("rotation", toml.Float(e.Transform.Rotation))
	}
	isDirect := func(k KeptValue) bool { return !k.Part.IsSet() && !k.Component.IsSet() && !k.Script.IsSet() }
	for _, k := range e.Placed.Kept {
		if isDirect(k) {
			w.Fields(toml.FileNames([]api.Field{{Name: k.Field, Value: k.Value}}))
		}
	}
	w.Fields(e.Unknown)
	for _, k := range e.Placed.Kept {
		if isDirect(k) || k.Value.Kind == 0 {
			continue
		}
		w.Header("entity.own")
		if k.Part.IsSet() {
			w.Field("part", toml.String(string(k.Part)))
		}
		field := toml.LowerFirst(k.Field)
		if k.Script.IsSet() {
			w.Field("script", toml.String(string(k.Script)))
			field = k.Field
		} else if k.Component.IsSet() {
			w.Field("component", toml.String(string(k.Component)))
		}
		if k.Nth > 1 {
			w.Field("nth", toml.Int(int64(k.Nth)))
		}
		w.Field("field", toml.String(string(field)))
		w.Fields([]api.Field{{Name: ownValue, Value: k.Value}})
	}
}

// decodeLink reads the rest of what writeLink writes.
func decodeLink(e EntityData, t *toml.Table) (EntityData, error) {
	e.Placed.Top = e.ID
	owns := t.Tables("own")
	if len(t.Tables("component")) > 0 && t.Err == nil {
		t.Err = errors.New("it is a placed template, so it cannot have components of its own")
	}
	for _, f := range t.Rest() {
		if name := toml.UpperFirst(f.Name); slices.Contains([]api.FieldName{api.NameField, api.ScaleField, layerField, hiddenField, tintField}, name) {
			e.Placed.Kept = append(e.Placed.Kept, KeptValue{Field: name, Value: f.Value})
		} else {
			e.Unknown = append(e.Unknown, f)
		}
	}
	for i, own := range owns {
		ot := toml.TableOf(own)
		var k KeptValue
		ot.Take("part", &k.Part)
		ot.Take("component", &k.Component)
		ot.Take("script", &k.Script)
		ot.Take("nth", &k.Nth)
		ot.Take("field", &k.Field)
		if !k.Script.IsSet() {
			k.Field = toml.UpperFirst(k.Field)
		}
		k.Value = find(ot.Rest(), ownValue)
		if ot.Err == nil && (!k.Field.IsSet() || k.Value.Kind == 0) {
			ot.Err = errors.New("it needs a field and a value")
		}
		if ot.Err != nil {
			return e, fmt.Errorf("own value %d: %w", i+1, ot.Err)
		}
		e.Placed.Kept = append(e.Placed.Kept, k)
	}
	return e, t.Err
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
	t.Take("id", &e.ID)
	t.Take("parent", &e.Parent)
	t.Take("position", &e.Transform.Position)
	t.Take("rotation", &e.Transform.Rotation)
	if _, ok := keys["template"]; ok {
		e.Placed = &Placed{}
		t.Take("template", &e.Placed.Template)
		return decodeLink(e, t)
	}
	t.Take("name", &e.Name)
	t.Take("scale", &e.Transform.Scale)
	t.Take("layer", &e.Transform.Layer)
	t.Take("hidden", &e.Transform.Hidden)
	t.Take("tint", &e.Transform.Tint)
	for i, component := range t.Tables("component") {
		ct := toml.TableOf(component)
		var c ComponentData
		ct.Take("type", &c.Type)
		for _, f := range ct.Rest() {
			c.Fields = append(c.Fields, api.Field{Name: toml.UpperFirst(f.Name), Value: f.Value})
		}
		if ct.Err == nil && !c.Type.IsSet() {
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
