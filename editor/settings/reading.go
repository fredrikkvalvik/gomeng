package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// place is one of the files with settings. A later one counts more.
type place int

const (
	yours       place = iota // for every game, in the settings folder of the user
	ofGame                   // in the game's folder, for everybody who works on it
	yoursInGame              // in the game's folder, but only on this computer
)

var places = []place{yours, ofGame, yoursInGame}

// Problem is a setting that does not count, or a whole file.
type Problem struct {
	File paths.OnDisk
	Text string
}

func (p Problem) Error() string { return string(p.File) + ": " + p.Text }

// said is what a file says about a setting, or what it will say.
type said struct {
	of   setting
	path []string // of names, where a family has the name of one
	is   any      // nil if the file says nothing
}

// check says why a setting cannot be that in one of the files. Without a value, only the file
// matters.
func (v said) check(in place) error {
	if !v.of.in.has(in) {
		return fmt.Errorf("%s may only be in %s", nameOf(v.path), v.of.in)
	}
	if _, fits := v.of.fitting(v.is); v.is != nil && !fits {
		return fmt.Errorf("%s must be %s", nameOf(v.path), v.of.rule.text)
	}
	return nil
}

// upTo returns what a setting is by the files up to a place. Call it with settingsFiles held.
func (s Settings) upTo(of setting, last place) any {
	is := of.start
	for _, p := range places[:last+1] {
		values, _ := s.readPlace(p, []setting{of})
		for _, v := range values {
			if slices.Equal(v.path, of.parts) { // and not another one, if its name is a *
				is = v.is
			}
		}
	}
	return is
}

// readPlace returns what one of the files says about the known settings. What is wrong with one
// value never changes another.
func (s Settings) readPlace(from place, known []setting) (values []said, problems []Problem) {
	file := s.file(from)
	keys, err := load(file)
	if err != nil {
		return nil, []Problem{{file, err.Error()}}
	}
	wrong := func(why string) { problems = append(problems, Problem{file, why + ", so it does not count"}) }
	var look func(path []string, table map[string]any)
	look = func(path []string, table map[string]any) {
		for _, name := range slices.Sorted(maps.Keys(table)) {
			path, found := append(slices.Clone(path), name), table[name]
			if inside, ok := found.(map[string]any); ok {
				look(path, inside)
				continue
			}
			i := slices.IndexFunc(known, func(d setting) bool { return d.is(path) })
			if i < 0 {
				if name := nameOf(path); slices.ContainsFunc(known, func(d setting) bool { return d.begins(path) }) {
					wrong(name + " must be a table, written as [" + name + "]")
				} else {
					wrong(name + " is no setting")
				}
				continue
			}
			v := said{known[i], path, found}
			if err := v.check(from); err != nil {
				wrong(err.Error())
				continue
			}
			v.is, _ = v.of.fitting(found)
			values = append(values, v)
		}
	}
	look(nil, keys)
	return values, problems
}

// load reads a file with settings. Without one, there are no keys.
func load(file paths.OnDisk) (map[string]any, error) {
	text, err := os.ReadFile(string(file))
	if !file.IsSet() || errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	return readKeys(text)
}

// readKeys reads the text of such a file, with the names that the settings have now.
func readKeys(text []byte) (map[string]any, error) {
	keys, err := toml.Read(text)
	if keys == nil {
		keys = map[string]any{} // the file is empty
	}
	rename(keys)
	return keys, err
}

// nameOf writes the name of a setting as a file has it.
func nameOf(path []string) string {
	names := slices.Clone(path)
	for i, name := range names {
		if strings.ContainsFunc(name, func(r rune) bool {
			return r != '-' && r != '_' && (r < '0' || r > '9') && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z')
		}) {
			names[i] = toml.String(name)
		}
	}
	return strings.Join(names, ".")
}

// textOfValue writes a value as a file has it.
func textOfValue(is any) string {
	switch is := is.(type) {
	case string:
		return toml.String(is)
	case float64:
		return strconv.FormatFloat(is, 'g', -1, 64)
	}
	return fmt.Sprint(is)
}
