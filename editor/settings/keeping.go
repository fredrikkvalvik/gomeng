package settings

import (
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// Choice is what a setting becomes, see Setting.To and Setting.Unset.
type Choice func(Settings) []said

var errNoGame = errors.New("there is no game to keep settings for")

// Keep remembers what the user has chosen for this game on this computer: only what differs from
// what counts without that, so that the rest goes on following it. Outside of a game, it does
// nothing.
func (s Settings) Keep(choices ...Choice) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	if !s.dir.IsSet() {
		return
	}
	if err := s.keepIn(yoursInGame, choices); err != nil {
		slog.Warn("settings not saved", "error", err) // they count until the editor closes
	}
}

// Share remembers choices for everybody who works on the game, also what is as in the user's own
// settings, because others have other ones. What this computer had instead is forgotten.
func (s Settings) Share(choices ...Choice) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	if !s.dir.IsSet() {
		return errNoGame
	}
	if err := s.keepIn(ofGame, choices); err != nil {
		return err
	}
	var forget []said
	for _, to := range s.all(choices) {
		if to.of.in.has(yoursInGame) {
			forget = append(forget, said{to.of, to.path, nil})
		}
	}
	if len(forget) == 0 {
		return nil // whatever is wrong with the other file
	}
	return s.keepIn(yoursInGame, []Choice{func(Settings) []said { return forget }})
}

// all returns what the choices come to.
func (s Settings) all(choices []Choice) (all []said) {
	for _, choice := range choices {
		all = append(all, choice(s)...)
	}
	return all
}

// keepIn writes all of the choices in one of the game's files, or none of them. What no setting is
// for stays in it, and a file that cannot be read stays as it is.
func (s Settings) keepIn(in place, choices []Choice) error {
	file := s.file(in)
	keys, err := load(file)
	if err != nil {
		return Problem{file, err.Error()}
	}
	changed := false
	for _, to := range s.all(choices) {
		if !to.of.in.has(in) {
			return Problem{file, fmt.Sprintf("%s may only be in %s", nameOf(to.path), to.of.in)}
		}
		before, was := find(keys, to.path)
		if to.is == nil || in == yoursInGame && to.is == s.upTo(to.of, ofGame) {
			drop(keys, to.path)
			changed = changed || was
			continue
		}
		if _, fits := to.of.fitting(to.is); !fits {
			return Problem{file, fmt.Sprintf("%s must be %s", nameOf(to.path), to.of.rule.text)}
		}
		put(keys, to.path, to.is)
		changed = changed || !reflect.DeepEqual(before, to.is)
	}
	if !changed {
		return nil
	}
	data, err := toml.Write(keys)
	if err != nil {
		return err
	}
	if err := s.ignoreLocal(); err != nil {
		return err
	}
	return file.Replace(data)
}

// upTo returns what a setting is by the files up to a place. Call it with settingsFiles held.
func (s Settings) upTo(of setting, last place) any {
	is := of.start
	for _, p := range places[:last+1] {
		values, _ := s.readPlace(p, []setting{of})
		for _, v := range values {
			if slices.Equal(v.path, of.parts) {
				is = v.is
			}
		}
	}
	return is
}

// namesOf returns the names that the files have a setting of a family for.
func (s Settings) namesOf(family setting) (names []string) {
	at := slices.Index(family.parts, anyName)
	for _, p := range places {
		values, _ := s.readPlace(p, []setting{family})
		for _, v := range values {
			names = append(names, v.path[at])
		}
	}
	return names
}

// oldNames are what settings and tables were called before, and what they are called now. Files can
// have both, and a file gets the new ones when the editor writes it. A * at the end stands for the
// same text in both names.
var oldNames = map[Name]Name{
	"snapping.step-3d":       "snapping.step_3d",
	"overlays.hide-pictures": "overlays.hide_pictures",
	"panels of *":            "workbenches.*",
}

// rename gives the settings of a file the names that they have now.
func rename(keys map[string]any) {
	for old, now := range oldNames {
		before, after := strings.Split(string(old), "."), strings.Split(string(now), ".")
		start, isFamily := strings.CutSuffix(string(old), anyName)
		if !isFamily {
			move(keys, before, after)
			continue
		}
		for _, name := range slices.Collect(maps.Keys(keys)) {
			if text, ok := strings.CutPrefix(name, start); ok {
				move(keys, []string{name}, append(slices.Clone(after[:len(after)-1]), text))
			}
		}
	}
}

// move takes what is at a path to another one. Each setting that is there already counts.
func move(keys map[string]any, from, to []string) {
	is, ok := find(keys, from)
	if !ok {
		return
	}
	if table, ok := is.(map[string]any); ok {
		for _, name := range slices.Collect(maps.Keys(table)) {
			move(keys, append(slices.Clone(from), name), append(slices.Clone(to), name))
		}
	} else if _, ok := find(keys, to); !ok {
		put(keys, to, is)
	}
	drop(keys, from)
}

// find returns what is at a path in the tables of a file.
func find(table map[string]any, path []string) (is any, ok bool) {
	for _, name := range path[:len(path)-1] {
		table, _ = table[name].(map[string]any) // without one, nothing is in it
	}
	is, ok = table[path[len(path)-1]]
	return is, ok
}

func put(table map[string]any, path []string, is any) {
	for _, name := range path[:len(path)-1] {
		inside, ok := table[name].(map[string]any)
		if !ok {
			inside = map[string]any{}
			table[name] = inside
		}
		table = inside
	}
	table[path[len(path)-1]] = is
}

// drop also takes away the tables that have nothing else.
func drop(table map[string]any, path []string) {
	if len(path) == 1 {
		delete(table, path[0])
	} else if inside, ok := table[path[0]].(map[string]any); ok {
		if drop(inside, path[1:]); len(inside) == 0 {
			delete(table, path[0])
		}
	}
}
