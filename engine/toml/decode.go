// Package toml reads and writes the files of a game: scenes and data. It is the
// only one that knows the format.
package toml

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"

	library "github.com/BurntSushi/toml"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Decode reads a file. order has the names of the keys in the tables that are
// written as [[key]], table by table, as reading them into a Table loses that.
func Decode(data []byte) (t *Table, order func(key string) [][]string, err error) {
	var root map[string]any
	meta, err := library.Decode(string(data), &root)
	if err != nil {
		if syntax, ok := errors.AsType[library.ParseError](err); ok {
			return nil, nil, errors.New(syntax.ErrorWithPosition())
		}
		return nil, nil, err
	}
	order = func(key string) (names [][]string) {
		for _, k := range meta.Keys() {
			if k[0] != key {
				continue
			}
			if len(k) == 1 {
				names = append(names, nil)
			} else if len(k) == 2 && len(names) > 0 {
				names[len(names)-1] = append(names[len(names)-1], k[1])
			}
		}
		return names
	}
	return TableOf(root), order, nil
}

// TableOf returns a table that the keys can be taken out of.
func TableOf(keys map[string]any) *Table { return &Table{keys: keys} }

// Table takes known keys out of a table and remembers the first error.
type Table struct {
	Err error

	keys map[string]any
}

// Take moves the value of a key, if there is one, to where target points.
func (t *Table) Take(key string, target any) {
	raw, ok := t.keys[key]
	if !ok {
		return
	}
	delete(t.keys, key)
	v, err := fromLibrary(raw)
	if err == nil {
		err = value.Into(v, target)
	}
	t.fail(key, err)
}

// Tables takes a list of tables, written as [[key]].
func (t *Table) Tables(key string) []map[string]any {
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

// Rest returns the keys nobody took, sorted.
func (t *Table) Rest() []api.Field {
	fields, err := fieldsFromLibrary(t.keys)
	if t.Err == nil {
		t.Err = err
	}
	return fields
}

func (t *Table) fail(key string, err error) {
	if err != nil && t.Err == nil {
		t.Err = fmt.Errorf("%s: %w", key, err)
	}
}

// entityKey makes an api.KindEntity of a struct that has nothing else. Package value refuses
// structs of a game that would look the same.
const entityKey = "entity"

func fromLibrary(raw any) (api.Value, error) {
	switch x := raw.(type) {
	case bool, int64, float64, string:
		return value.Of(x)
	case []any:
		list := api.Value{Kind: api.KindList}
		for i, item := range x {
			v, err := fromLibrary(item)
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
		return fromLibrary(items)
	case map[string]any:
		if id, ok := x[entityKey].(string); ok && len(x) == 1 {
			return api.Value{Kind: api.KindEntity, String: id}, nil
		}
		fields, err := fieldsFromLibrary(x)
		return api.Value{Kind: api.KindStruct, Fields: fields}, err
	}
	return api.Value{}, fmt.Errorf("%T is not supported", raw)
}

func fieldsFromLibrary(table map[string]any) ([]api.Field, error) {
	var fields []api.Field
	for key, raw := range table {
		v, err := fromLibrary(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", key, err)
		}
		fields = append(fields, api.Field{Name: api.NewFieldName(key), Value: v})
	}
	slices.SortFunc(fields, func(a, b api.Field) int { return cmp.Compare(a.Name, b.Name) })
	return fields, nil
}

// LowerFirst turns the name of a Go field into that in a file.
func LowerFirst(name api.FieldName) api.FieldName { return mapFirst(name, unicode.ToLower) }

// UpperFirst is the reverse of LowerFirst.
func UpperFirst(name api.FieldName) api.FieldName { return mapFirst(name, unicode.ToUpper) }

func mapFirst(name api.FieldName, change func(rune) rune) api.FieldName {
	r, size := utf8.DecodeRuneInString(string(name))
	if size == 0 {
		return name
	}
	return api.NewFieldName(string(change(r)) + string(name[size:]))
}
