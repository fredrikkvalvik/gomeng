// Package data reads, writes and checks the data files of a game: tables of
// things such as cards and enemies, whose types are in its scripts.
package data

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

const (
	// Dir is where the files are, in the game's directory.
	Dir = "data"
	// Ext is what their names end in.
	Ext = ".toml"

	// Format is the version of the files. Raise it when old ones need converting.
	Format = 1
)

// Files returns the paths of the data files of the game in a directory, sorted.
func Files(game string) ([]string, error) { return filepath.Glob(FileOf(game, "*")) }

// FileOf returns the path of the file with a table.
func FileOf(game, table string) string { return filepath.Join(game, Dir, table+Ext) }

// NameOf returns the name of the table that a file has. It is the reverse of
// FileOf.
func NameOf(path string) string { return strings.TrimSuffix(filepath.Base(path), Ext) }

// Load reads all data from the files of a game, sorted by name. A game without
// data has none.
func Load(files fs.FS) ([]api.DataTable, error) {
	paths, err := fs.Glob(files, Dir+"/*"+Ext)
	if err != nil {
		return nil, err
	}
	var tables []api.DataTable
	for _, path := range paths {
		file, err := fs.ReadFile(files, path)
		if err != nil {
			return nil, fmt.Errorf("load data: %w", err)
		}
		entries, err := Decode(file)
		if err != nil {
			return nil, fmt.Errorf("load data %s: %w", path, err)
		}
		tables = append(tables, api.DataTable{Name: NameOf(path), Entries: entries})
	}
	return tables, nil
}

// Decode reads the contents of a file. The fields keep their order.
func Decode(file []byte) ([]api.DataEntry, error) {
	root, order, err := toml.Decode(file)
	if err != nil {
		return nil, err
	}
	format := 0
	root.Take("format", &format)
	if root.Err == nil && (format < 1 || format > Format) {
		return nil, fmt.Errorf("format %d is not supported: this version reads up to %d", format, Format)
	}
	names := order("entry")
	var entries []api.DataEntry
	for i, keys := range root.Tables("entry") {
		t := toml.TableOf(keys)
		var e api.DataEntry
		t.Take("key", &e.Key)
		if t.Err == nil {
			t.Err = CheckKey(e.Key)
		}
		if t.Err == nil && slices.ContainsFunc(entries, func(other api.DataEntry) bool { return other.Key == e.Key }) {
			t.Err = errors.New("another entry has the same key")
		}
		fields := t.Rest()
		if t.Err != nil {
			return nil, fmt.Errorf("entry %d %q: %w", i+1, e.Key, t.Err)
		}
		place := func(f api.Field) int { return slices.Index(names[i], f.Name) }
		slices.SortStableFunc(fields, func(a, b api.Field) int { return place(a) - place(b) })
		e.Fields = renamed(fields, toml.UpperFirst)
		entries = append(entries, e)
	}
	if rest := root.Rest(); root.Err == nil && len(rest) > 0 {
		return nil, fmt.Errorf("%s does not belong here: every entry begins with [[entry]]", rest[0].Name)
	}
	return entries, root.Err
}

// Encode returns the contents of a file. The same entries always give the same
// bytes.
func Encode(entries []api.DataEntry) []byte {
	var w toml.Writer
	w.Field("format", toml.Int(Format))
	for _, e := range entries {
		w.Header("entry")
		w.Field("key", toml.String(e.Key))
		w.Fields(renamed(e.Fields, toml.LowerFirst))
	}
	return w.Bytes()
}

// renamed gives fields, also those in structs, the names that they have in files,
// or in Go.
func renamed(fields []api.Field, name func(string) string) []api.Field {
	var inside func(v api.Value) api.Value
	inside = func(v api.Value) api.Value {
		v.Fields = renamed(v.Fields, name)
		v.List = slices.Clone(v.List)
		for i := range v.List {
			v.List[i] = inside(v.List[i])
		}
		return v
	}
	fields = slices.Clone(fields)
	for i, f := range fields {
		fields[i] = api.Field{Name: name(f.Name), Value: inside(f.Value)}
	}
	return fields
}

// CheckKey says what is wrong with a key. Keys are in code, scenes and saved
// games, so they are plain.
func CheckKey(key string) error {
	if key == "" {
		return errors.New("it has no key")
	}
	strange := func(r rune) bool { return !strings.ContainsRune("abcdefghijklmnopqrstuvwxyz0123456789-_", r) }
	if strings.ContainsFunc(key, strange) {
		return fmt.Errorf("the key %q can only have a to z, digits, - and _", key)
	}
	return nil
}
