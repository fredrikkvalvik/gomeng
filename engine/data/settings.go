package data

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// The settings of a game are a table as well, so that everything that edits, checks and
// searches data does the same with them. Only the file is different: it is not in Dir, and
// has the fields of the one entry without a header.

// AddSettings adds the type of the settings to the types of a game. It is the same for all.
func AddSettings(types *api.Types) error {
	fields, err := value.EngineFields(reflect.TypeFor[api.GameSettings]())
	if err != nil {
		return fmt.Errorf("type of %s: %w", api.SettingsTable, err)
	}
	fresh := api.NewGameSettings()
	values, err := value.DataFields(&fresh)
	if err != nil {
		return fmt.Errorf("type of %s: %w", api.SettingsTable, err)
	}
	types.Data = append(slices.Clone(types.Data), api.DataType{Name: api.SettingsTable, Struct: len(types.Structs), Fresh: values})
	types.Structs = append(slices.Clone(types.Structs), api.StructShape{Fields: fields})
	return nil
}

// SettingsIn returns the settings that are in the tables of a game, or false if there are
// none.
func SettingsIn(tables []api.DataTable) (api.GameSettings, bool) {
	settings := api.NewGameSettings()
	at := slices.IndexFunc(tables, func(t api.DataTable) bool { return t.Name == api.SettingsTable })
	if at < 0 || len(tables[at].Entries) == 0 {
		return settings, false
	}
	return settings, value.Fill(&settings, tables[at].Entries[0].Fields) == nil
}

// LoadSettings reads the settings from the files of a game, and says what is wrong with
// them. If the scenes are there does not count.
func LoadSettings(files fs.FS) (api.GameSettings, error) {
	none := api.GameSettings{}
	file, err := fs.ReadFile(files, api.SettingsTable)
	if errors.Is(err, fs.ErrNotExist) {
		return none, fmt.Errorf("the game has no %s, which has its settings: %w", api.SettingsTable, err)
	} else if err != nil {
		return none, fmt.Errorf("load settings: %w", err)
	}
	entries, err := Decode(api.SettingsTable, file)
	if err != nil {
		return none, fmt.Errorf("load %s: %w", api.SettingsTable, err)
	}
	var types api.Types
	if err := AddSettings(&types); err != nil {
		return none, err
	}
	tables := []api.DataTable{{Name: api.SettingsTable, Entries: entries}}
	if problems := Check(types, tables); len(problems) > 0 {
		return none, errors.New(problems[0].String())
	}
	settings, _ := SettingsIn(tables)
	return settings, nil
}

// EncodeSettings returns the contents of the file with some settings.
func EncodeSettings(settings api.GameSettings) ([]byte, error) {
	fresh := api.NewGameSettings()
	usual, err := value.DataFields(&fresh)
	if err != nil {
		return nil, err
	}
	fields, err := value.DataFields(&settings)
	if err != nil {
		return nil, err
	}
	fields = slices.DeleteFunc(fields, func(f api.Field) bool {
		return slices.ContainsFunc(usual, func(u api.Field) bool { return reflect.DeepEqual(u, f) })
	})
	return Encode(api.SettingsTable, []api.DataEntry{{Key: api.SettingsKey, Fields: fields}}), nil
}

func decodeSettings(root *toml.Table) ([]api.DataEntry, error) {
	fields := root.Rest()
	if root.Err != nil {
		return nil, root.Err
	}
	fields = renamed(fields, func(name string) string {
		if name == "id" {
			return "ID"
		}
		return toml.UpperFirst(name)
	})
	place := func(f api.Field) int {
		settings := reflect.TypeFor[api.GameSettings]()
		if known, ok := settings.FieldByName(f.Name); ok {
			return known.Index[0]
		}
		return settings.NumField()
	}
	slices.SortStableFunc(fields, func(a, b api.Field) int { return place(a) - place(b) })
	return []api.DataEntry{{Key: api.SettingsKey, Fields: fields}}, nil
}

func encodeSettings(w *toml.Writer, entries []api.DataEntry) {
	for _, e := range entries {
		w.Fields(renamed(e.Fields, func(name string) string {
			if name == "ID" {
				return "id"
			}
			return toml.LowerFirst(name)
		}))
	}
}

// CheckName allows what works as the name of a file everywhere, as the ID of a game needs it.
func CheckName(name string) error {
	odd := strings.Trim(strings.ToLower(name), "abcdefghijklmnopqrstuvwxyz0123456789-_")
	if name == "" || odd != "" {
		return fmt.Errorf("%q must have only the letters a to z, digits, - and _", name)
	}
	return nil
}
