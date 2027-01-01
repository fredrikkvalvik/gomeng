package settings

import (
	"errors"
	"log/slog"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// Choice is what a setting becomes: see Setting.To, Setting.Unset and Family.To. Settings.Keep,
// Settings.Share and Settings.KeepInEveryGame each write choices in one of the files.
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
	if err := s.write(yoursInGame, s.all(choices)); err != nil {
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
	shared := s.all(choices)
	if err := s.write(ofGame, shared); err != nil {
		return err
	}
	var forgotten []said
	for _, v := range shared {
		if v.of.in.has(yoursInGame) {
			forgotten = append(forgotten, said{v.of, v.path, nil})
		}
	}
	if len(forgotten) == 0 {
		return nil // whatever is wrong with the other file
	}
	return s.write(yoursInGame, forgotten)
}

// all returns what the choices come to.
func (s Settings) all(choices []Choice) (all []said) {
	for _, choice := range choices {
		all = append(all, choice(s)...)
	}
	return all
}

// write changes settings in one of the game's files: all of them, or none. Those without a value go
// out of it. What no setting is for stays in it, and a file that cannot be read stays as it is.
func (s Settings) write(in place, all []said) error {
	file := s.file(in)
	keys, err := load(file)
	if err != nil {
		return Problem{file, err.Error()}
	}
	changed := false
	for _, v := range all {
		if err := v.check(in); err != nil {
			return Problem{file, err.Error()}
		}
		before, was := find(keys, v.path)
		if v.is == nil || in == yoursInGame && v.is == s.upTo(v.of, ofGame) {
			drop(keys, v.path)
			changed = changed || was
			continue
		}
		put(keys, v.path, v.is)
		changed = changed || !reflect.DeepEqual(before, v.is)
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

// find returns what is at a path in the tables of a file.
func find(table map[string]any, path []string) (is any, ok bool) {
	for _, name := range path[:len(path)-1] {
		table, _ = table[name].(map[string]any) // without one, nothing is in it
	}
	is, ok = table[path[len(path)-1]]
	return is, ok
}

// put makes the tables that are not there yet.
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
