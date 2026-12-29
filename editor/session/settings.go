package session

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

const (
	// settingsDir has files about the game that only the editor uses. For every name.toml
	// there can be a name.local.toml, which counts more and stays on this computer.
	settingsDir  = ".gomeng"
	settingsExt  = ".toml"
	localExt     = ".local.toml"
	editorSet    = "editor"
	ignoreLocals = "*" + localExt + "\n"
)

// settingsFiles is held while using files with settings. The window and the session both do.
var settingsFiles sync.Mutex

// Settings are those of the editor for one game.
type Settings struct{ dir string }

// SettingsOf returns the settings for the game in a directory.
func SettingsOf(dir string) Settings { return Settings{dir} }

// Panel is what the user has made of a panel around the middle of the window.
type Panel struct {
	View   string  `toml:"view"`
	Size   float64 `toml:"size"` // in percent of the window, or of the middle for the one below it
	Hidden bool    `toml:"hidden"`
}

// Layout is what the window looks like.
type Layout struct {
	Left   Panel `toml:"left"`
	Right  Panel `toml:"right"`
	Bottom Panel `toml:"bottom"`
	// Preview is how high the preview above the fields is, in percent of the inspector.
	Preview float64 `toml:"preview"`
}

// Snapping says where things stop while the user drags them.
type Snapping struct {
	On     bool    `toml:"on"`
	Step   float64 `toml:"step"`    // between two places in 2D; 0 if never chosen
	Step3D float64 `toml:"step-3d"` // the same in the 3D world
}

// The names of the settings in the file.
const (
	layoutSetting   = "panels"
	snappingSetting = "snapping"
	openSetting     = "open"
)

// Layout returns the layout for the game. first is what counts for all that nobody has
// chosen.
func (s Settings) Layout(first Layout) Layout {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	shared, local := s.read(true), s.read(false)
	fill(&first, shared[layoutSetting])
	fill(&first, local[layoutSetting])
	return first
}

// KeepLayout remembers a layout on this computer: only what differs from that of the
// project, so that the rest goes on following it.
func (s Settings) KeepLayout(now, first Layout) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	fill(&first, s.read(true)[layoutSetting])
	s.keep(layoutSetting, differing(asMap(now), asMap(first)))
}

// ResetLayout forgets the layout of this computer, and returns the one of the project.
func (s Settings) ResetLayout(first Layout) Layout {
	s.KeepLayout(s.projectLayout(first), first)
	return s.Layout(first)
}

func (s Settings) projectLayout(first Layout) Layout {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	fill(&first, s.read(true)[layoutSetting])
	return first
}

// ShareLayout makes a layout that of the project.
func (s Settings) ShareLayout(now Layout) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	if err := s.change(true, layoutSetting, asMap(now)); err != nil {
		return err
	}
	return s.change(false, layoutSetting, nil)
}

// Snapping returns what the user has chosen for the game.
func (s Settings) Snapping() (chosen Snapping) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	fill(&chosen, s.read(true)[snappingSetting])
	fill(&chosen, s.read(false)[snappingSetting])
	return chosen
}

// KeepSnapping remembers what the user has chosen.
func (s Settings) KeepSnapping(chosen Snapping) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(snappingSetting, asMap(chosen))
}

// lastScene returns the name of the scene or template that was open last, or nothing.
func (s Settings) lastScene() string {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	name, _ := s.read(false)[openSetting].(string)
	return name
}

func (s Settings) keepScene(name string) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(openSetting, name)
}

func (s Settings) file(shared bool) string {
	if shared {
		return filepath.Join(s.dir, settingsDir, editorSet+settingsExt)
	}
	return filepath.Join(s.dir, settingsDir, editorSet+localExt)
}

// load reads the file of the project, or that of this computer. Without one, there are no
// keys.
func (s Settings) load(shared bool) (map[string]any, error) {
	path := s.file(shared)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	var keys map[string]any
	if err == nil {
		keys, err = toml.Read(data)
	}
	if err != nil {
		return nil, fmt.Errorf("read the settings in %s: %w", path, err)
	}
	return keys, nil
}

// read is load for when the editor can go on without.
func (s Settings) read(shared bool) map[string]any {
	keys, err := s.load(shared)
	if err != nil {
		slog.Warn("settings not used", "error", err)
	}
	return keys
}

// keep changes a setting on this computer.
func (s Settings) keep(name string, value any) {
	if err := s.change(false, name, value); err != nil {
		slog.Warn("settings not saved", "error", err) // they count until the editor closes
	}
}

// change writes a file with another value for a setting. Without one, or with an empty
// table, the setting goes away. A file that cannot be read stays as it is.
func (s Settings) change(shared bool, name string, value any) error {
	keys, err := s.load(shared)
	if err != nil {
		return err
	}
	before := keys[name]
	if table, ok := value.(map[string]any); value == nil || ok && len(table) == 0 {
		if before == nil {
			return nil
		}
		delete(keys, name)
	} else {
		if reflect.DeepEqual(before, value) {
			return nil
		}
		keys[name] = value
	}
	data, err := toml.Write(keys)
	if err != nil {
		return err
	}
	if err := s.ignoreLocal(); err != nil {
		return err
	}
	return replaceFile(s.file(shared), data)
}

// ignoreLocal keeps the files of this computer out of git. A file that is there already
// is the user's.
func (s Settings) ignoreLocal() error {
	path := filepath.Join(s.dir, settingsDir, ".gitignore")
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return replaceFile(path, []byte(ignoreLocals))
}

// fill puts a table of a file in a struct. What does not fit is left out.
func fill(into any, table any) {
	if keys, ok := table.(map[string]any); ok {
		if err := toml.Fill(into, keys); err != nil {
			slog.Warn("settings not used", "error", err)
		}
	}
}

// asMap returns a struct as its file has it.
func asMap(from any) map[string]any {
	data, err := toml.Write(from)
	var keys map[string]any
	if err == nil {
		keys, err = toml.Read(data)
	}
	if err != nil {
		panic(err) // only a type that no file can have
	}
	return keys
}

// differing returns what is not the same in base, also inside of tables.
func differing(keys, base map[string]any) map[string]any {
	left := map[string]any{}
	for name, value := range keys {
		table, isTable := value.(map[string]any)
		other, _ := base[name].(map[string]any)
		switch {
		case isTable:
			if inside := differing(table, other); len(inside) > 0 {
				left[name] = inside
			}
		case !reflect.DeepEqual(value, base[name]):
			left[name] = value
		}
	}
	return left
}
