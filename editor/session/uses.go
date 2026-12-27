package session

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// unused returns an error that lists what refers to an entry of data, if something
// does. An entry that goes can refer to itself. Call it with mu held, and only when
// the types are known.
func (s *Session) unused(table, key string, goes bool) error {
	uses, err := s.usesOf(table, key)
	if err != nil {
		return fmt.Errorf("cannot find out what uses %s %s: %w", table, key, err)
	}
	if goes {
		itself := entryIn(table, key)
		uses = slices.DeleteFunc(uses, func(u use) bool { return u.in == itself })
	}
	if len(uses) == 0 {
		return nil
	}
	lines := []string{fmt.Sprintf("%s cannot be renamed or deleted, because it is used here (Go code can use it too, but is not searched):", entryIn(table, key))}
	for _, u := range uses {
		lines = append(lines, u.in+", "+strings.Join(u.path, ", "))
	}
	return errors.New(strings.Join(lines, "\n"))
}

// use is a field that refers to an entry.
type use struct {
	in   string   // the entry or the entity that has it
	path []string // to the field, as in a data.Problem
}

func entryIn(table, key string) string { return table + " " + key }

// usesOf finds what refers to an entry: other entries, and scripts and components in
// scenes and templates. What is open counts as it is in the editor. Call it with mu held.
func (s *Session) usesOf(table, key string) (uses []use, err error) {
	types := *s.data.types
	look := func(in string, known []api.FieldShape, fields []api.Field) {
		for _, path := range data.UsesOf(types, known, fields, table, key) {
			uses = append(uses, use{in, path})
		}
	}
	for _, t := range s.data.tables {
		if typ := s.typeOf(t); typ != nil {
			for _, e := range t.Entries {
				look(entryIn(t.Name, e.Key), types.Structs[typ.Struct].Fields, e.Fields)
			}
		}
	}
	for _, name := range slices.Concat(s.scenes, s.templates) {
		doc := s.scene
		if path := s.fileOf(name); doc == nil || path != doc.path {
			if doc, err = openScene(path); err != nil {
				return nil, err
			}
		}
		for _, e := range doc.Entities() {
			for _, c := range e.Components {
				label, known := c.Type, scene.ComponentShapes(c.Type)
				fields, err := c.Fields()
				if err != nil {
					return nil, err
				}
				if script, ok := c.Data.(*scene.Script); ok {
					at := slices.IndexFunc(types.Scripts, func(t api.ScriptType) bool { return t.Name == script.Name })
					if at < 0 {
						continue
					}
					label, known, fields = script.Name, types.Scripts[at].Fields, script.Fields.Fields
				}
				look(fmt.Sprintf("%s, %s, %s", name, e.Name, label), known, fields)
			}
		}
	}
	return uses, nil
}
