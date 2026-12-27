package scene

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// decodeTOML reads what encodeTOML writes. Keys it does not know end up in the
// Unknown fields.
func decodeTOML(data []byte) (Document, error) {
	var root map[string]any
	if _, err := toml.Decode(string(data), &root); err != nil {
		var syntax toml.ParseError
		if errors.As(err, &syntax) {
			return Document{}, errors.New(syntax.ErrorWithPosition())
		}
		return Document{}, err
	}
	var doc Document
	t := tomlTable{keys: root}
	t.take("format", &doc.Format)
	for i, entity := range t.tables("entity") {
		e, err := decodeEntity(entity)
		if err != nil {
			return Document{}, fmt.Errorf("entity %d %q: %w", i+1, e.Name, err)
		}
		doc.Entities = append(doc.Entities, e)
	}
	doc.Unknown = t.rest()
	return doc, t.err
}

func decodeEntity(keys map[string]any) (EntityData, error) {
	e := EntityData{Transform: NewTransform()}
	t := tomlTable{keys: keys}
	t.take("name", &e.Name)
	t.take("id", &e.ID)
	t.take("parent", &e.Parent)
	t.take("position", &e.Transform.Position)
	t.take("rotation", &e.Transform.Rotation)
	t.take("scale", &e.Transform.Scale)
	t.take("layer", &e.Transform.Layer)
	t.take("hidden", &e.Transform.Hidden)
	t.take("tint", &e.Transform.Tint)
	t.take("groups", &e.Transform.Groups)
	for i, component := range t.tables("component") {
		ct := tomlTable{keys: component}
		var c ComponentData
		ct.take("type", &c.Type)
		for _, f := range ct.rest() {
			c.Fields = append(c.Fields, api.Field{Name: upperFirst(f.Name), Value: f.Value})
		}
		if ct.err == nil && c.Type == "" {
			ct.err = errors.New("it has no type")
		}
		if ct.err != nil {
			return e, fmt.Errorf("component %d: %w", i+1, ct.err)
		}
		e.Components = append(e.Components, c)
	}
	e.Unknown = t.rest()
	return e, t.err
}

// tomlTable takes known keys out of a table and remembers the first error.
type tomlTable struct {
	keys map[string]any
	err  error
}

// take moves the value of a key, if there is one, to where target points.
func (t *tomlTable) take(key string, target any) {
	raw, ok := t.keys[key]
	if !ok {
		return
	}
	delete(t.keys, key)
	v, err := fromTOML(raw)
	if err == nil {
		err = value.Into(v, target)
	}
	t.fail(key, err)
}

// tables takes a list of tables, written as [[key]].
func (t *tomlTable) tables(key string) []map[string]any {
	raw, ok := t.keys[key]
	if !ok {
		return nil
	}
	delete(t.keys, key)
	tables, ok := raw.([]map[string]any)
	if !ok {
		t.fail(key, fmt.Errorf("it must be a list of tables, written as [[%s]]", key))
	}
	return tables
}

// rest returns the keys nobody took, sorted.
func (t *tomlTable) rest() []api.Field {
	fields, err := fieldsFromTOML(t.keys)
	if t.err == nil {
		t.err = err
	}
	return fields
}

func (t *tomlTable) fail(key string, err error) {
	if err != nil && t.err == nil {
		t.err = fmt.Errorf("%s: %w", key, err)
	}
}

func fromTOML(raw any) (api.Value, error) {
	switch x := raw.(type) {
	case bool, int64, float64, string:
		return value.Of(x)
	case []any:
		list := api.Value{Kind: api.KindList}
		for i, item := range x {
			v, err := fromTOML(item)
			if err != nil {
				return api.Value{}, fmt.Errorf("item %d: %w", i, err)
			}
			list.List = append(list.List, v)
		}
		return list, nil
	case []map[string]any:
		items := make([]any, len(x))
		for i, item := range x {
			items[i] = item
		}
		return fromTOML(items)
	case map[string]any:
		fields, err := fieldsFromTOML(x)
		return api.Value{Kind: api.KindStruct, Fields: fields}, err
	}
	return api.Value{}, fmt.Errorf("%T is not supported", raw)
}

func fieldsFromTOML(table map[string]any) ([]api.Field, error) {
	var fields []api.Field
	for key, raw := range table {
		v, err := fromTOML(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		fields = append(fields, api.Field{Name: key, Value: v})
	}
	slices.SortFunc(fields, func(a, b api.Field) int { return strings.Compare(a.Name, b.Name) })
	return fields, nil
}

func lowerFirst(s string) string { return mapFirst(s, unicode.ToLower) }

func upperFirst(s string) string { return mapFirst(s, unicode.ToUpper) }

func mapFirst(s string, change func(rune) rune) string {
	r, size := utf8.DecodeRuneInString(s)
	if size == 0 {
		return s
	}
	return string(change(r)) + s[size:]
}
