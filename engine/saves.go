package engine

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// These are the versions of the files below. Raise one when old files can no longer
// be read.
const (
	saveFormat = 1 // values and volumes
	gameFormat = 3 // whole games, which have the components of a scene in them
)

// volumeDelay is how many seconds the volumes must be left alone before they
// are written, so that dragging a slider does not write all the time.
const volumeDelay = 0.5

// saves keeps what must be there the next time the game starts: whole games,
// and single values. Each has a file of its own.
type saves struct {
	dir    string // empty if the game has no ID
	forget bool   // nothing is written: values stay until the game ends, and games are not kept
	values map[string]api.Value

	volume volume  // as in its file
	still  float64 // seconds since the volumes last changed
	latest volume
}

// volume is how loud sounds and music are, from 0 to 1.
type volume struct{ Sounds, Music float64 }

// games is the kind of the files that have a whole game.
const games = "games"

var errNoID = errors.New("the game has no ID in its engine.Config, so there is no place to save")

// errNewer means that a later version of the game has written a file.
var errNewer = errors.New("a newer version of the game has saved it")

// newSaves finds the directory of the game with an ID.
func newSaves(id string) (*saves, error) {
	s := &saves{values: map[string]api.Value{}}
	if id == "" {
		return s, nil
	}
	if err := checkName(id); err != nil {
		return nil, fmt.Errorf("the ID of the game: %w", err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find a place to save: %w", err)
	}
	s.dir = filepath.Join(config, id)
	return s, nil
}

// checkName allows what works as a file name everywhere.
func checkName(name string) error {
	odd := strings.Trim(strings.ToLower(name), "abcdefghijklmnopqrstuvwxyz0123456789-_")
	if name == "" || odd != "" {
		return fmt.Errorf("%q must have only the letters a to z, digits, - and _", name)
	}
	return nil
}

// noSaves is for a game that must not leave anything behind.
func noSaves() *saves { return &saves{forget: true, values: map[string]api.Value{}} }

func (s *saves) path(kind, name string) (string, error) {
	if s.dir == "" {
		return "", errNoID
	}
	return filepath.Join(s.dir, kind, name), checkName(name)
}

// formatOf returns the version of the files of a kind.
func formatOf(kind string) int {
	if kind == games {
		return gameFormat
	}
	return saveFormat
}

// write puts v in a file. The old file stays whole until the new one is.
func (s *saves) write(kind, name string, v any) (err error) {
	if s.forget {
		return checkName(name)
	}
	path, err := s.path(kind, name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(file.Name()))
		}
	}()
	out := gob.NewEncoder(file)
	if err := errors.Join(out.Encode(formatOf(kind)), out.Encode(v), file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// read fills what v points to from a file. If there is none, the error is
// fs.ErrNotExist.
func (s *saves) read(kind, name string, v any) error {
	if s.forget {
		return errors.Join(checkName(name), fs.ErrNotExist)
	}
	path, err := s.path(kind, name)
	if err != nil {
		return err
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	in, format := gob.NewDecoder(file), 0
	if err := in.Decode(&format); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	if want := formatOf(kind); format > want {
		return fmt.Errorf("%s has format %d, but this version of the game reads %d: %w", path, format, want, errNewer)
	} else if format != want {
		return fmt.Errorf("%s has format %d, but this version of the game reads %d", path, format, want)
	}
	if err := in.Decode(v); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	return nil
}

func (s *saves) has(name string) bool {
	path, err := s.path(games, name)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func (s *saves) delete(name string) error {
	if s.forget {
		return checkName(name)
	}
	path, err := s.path(games, name)
	if err != nil {
		return err
	}
	if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// store keeps a value, and writes it if it is a new one.
func (s *saves) store(name string, v api.Value) error {
	if old, ok, _ := s.recall(name); ok && reflect.DeepEqual(old, v) {
		return nil
	}
	if err := s.write("values", name, v); err != nil {
		return err
	}
	s.values[name] = v
	return nil
}

func (s *saves) recall(name string) (v api.Value, ok bool, err error) {
	if v, ok = s.values[name]; ok {
		return v, true, nil
	}
	if err := s.read("values", name, &v); errors.Is(err, fs.ErrNotExist) {
		return v, false, nil
	} else if err != nil {
		return v, false, err
	}
	s.values[name] = v
	return v, true, nil
}

// loadVolume returns the volumes of the last time, or full ones.
func (s *saves) loadVolume() volume {
	v := volume{1, 1}
	if s.dir != "" {
		var stored volume
		if err := s.read("engine", "volume", &stored); err == nil {
			v = stored
		} else if !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("volumes not read", "error", err)
		}
	}
	s.volume, s.latest = v, v
	return v
}

// keepVolume writes the volumes once they have been left alone.
func (s *saves) keepVolume(v volume, dt float64) {
	if v != s.latest {
		s.latest, s.still = v, 0
		return
	}
	if s.still += dt; v == s.volume || s.dir == "" || s.still < volumeDelay {
		return
	}
	s.volume = v // also if it fails, or it would try again on every update
	if err := s.write("engine", "volume", v); err != nil {
		slog.Error("volumes not saved", "error", err)
	}
}

// saveGame writes the whole game as it is now.
func (g *game) saveGame(name string) error {
	state, err := g.Save()
	if err != nil {
		return err
	}
	state.Version = g.config.Version
	return g.saves.write(games, name, state)
}

// loadGame goes on with a game that was saved. If it fails, the one that runs
// stays.
func (g *game) loadGame(name string) error {
	var state scene.GameState
	if err := g.saves.read(games, name, &state); err != nil {
		return err
	}
	if state.Version > g.config.Version {
		return fmt.Errorf("version %d, and this is %d: %w", state.Version, g.config.Version, errNewer)
	}
	state.Editing = g.editing // that is for the editor to say
	return g.Load(state)
}
