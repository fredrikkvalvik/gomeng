// Package settings has what somebody can choose in the editor: for all games, for one game, and for
// one game on this computer. It reads the files of these, checks them and writes them.
package settings

import (
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

const (
	// settingsDir has files about the game that only the editor uses. For every name.toml
	// there can be a name.local.toml, which counts more and stays on this computer.
	settingsDir     paths.InGame = ".gomeng"
	editorFile      paths.InGame = settingsDir + "/editor.toml"
	editorLocalFile paths.InGame = settingsDir + "/editor.local.toml"
	ignoreFile      paths.InGame = settingsDir + "/.gitignore"
	ignoreLocals                 = "*.local.toml\n"
)

// settingsFiles is held while using files with settings. The window and the session both do.
var settingsFiles sync.Mutex

// Settings are those of the editor for one game.
type Settings struct {
	own paths.OnDisk // the user's file for every game, or paths.Nowhere to go without
	dir paths.OnDisk // of the game, or paths.Nowhere outside of one
}

// Of returns the settings for the game in a directory. own is the file with what the
// user has chosen for every game. Both can be paths.Nowhere.
func Of(own, dir paths.OnDisk) Settings { return Settings{own, dir} }

// ViewName is the name of something that a panel can show.
type ViewName string

// noView is for a panel that nothing has been chosen for.
const noView ViewName = ""

// The views that are always there. The window also has some for the data and for the workbenches
// of the game, and makes their names with NewViewName.
const (
	ProjectView   ViewName = "project"
	InspectorView ViewName = "inspector"
	FilesView     ViewName = "files"
	PreviewView   ViewName = "preview"
	LogView       ViewName = "log"
)

// NewViewName returns the name in a text. It can be that of a view that the game no longer has.
func NewViewName(text string) ViewName { return ViewName(text) }

// IsSet says if it is the name of any view.
func (v ViewName) IsSet() bool { return v != noView }

// Panel is what the user has made of a panel around the middle of the window.
type Panel struct {
	View   ViewName `toml:"view"`
	Size   float64  `toml:"size"` // in percent of the window, or of the middle for the one below it
	Hidden bool     `toml:"hidden"`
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

// Colors says how the picker for a color looks.
type Colors struct {
	Numbers ColorWay `toml:"numbers"`
}

// ColorWay is a way to write a color as numbers.
type ColorWay string

// The ways to write a color as numbers.
const (
	RGBA ColorWay = "rgba"
	HSLA ColorWay = "hsla"
)

// ColorWays are all of them, and the first one is what counts until somebody chooses.
var ColorWays = []ColorWay{RGBA, HSLA}

// NewColorWay returns the way with a name, or the first one if there is none with that.
func NewColorWay(text string) ColorWay {
	if way := ColorWay(text); slices.Contains(ColorWays, way) {
		return way
	}
	return ColorWays[0]
}

// KeptLayout is what the settings have about the layout of one kind of window.
type KeptLayout struct {
	s     Settings
	name  string // of the setting
	first Layout
}

// LayoutOf returns the layout for a workbench of the game, by its name, or for the main
// window without one. first is what counts for all that nobody has chosen.
func (s Settings) LayoutOf(workbench string, first Layout) KeptLayout {
	name := layoutSetting
	if workbench != "" {
		name = layoutOfSetting + workbench
	}
	return KeptLayout{s, name, first}
}

// Get returns the layout for the game.
func (l KeptLayout) Get() Layout {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	return l.upTo(yoursInGame)
}

// Keep remembers a layout for this game on this computer: only what differs from what counts
// without that, so that the rest goes on following it.
func (l KeptLayout) Keep(now Layout) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	l.s.keep(l.name, differing(asMap(now), asMap(l.upTo(ofGame))))
}

// Reset forgets the layout for this game on this computer, and returns the one that counts now.
func (l KeptLayout) Reset() Layout {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	l.s.keep(l.name, nil)
	return l.upTo(ofGame)
}

// upTo returns the layout by the files up to a place. Call it with settingsFiles held.
func (l KeptLayout) upTo(last place) Layout {
	layout := l.first
	fill(&layout, l.s.table(l.name, last))
	return layout
}

// Share makes a layout that of the project.
func (l KeptLayout) Share(now Layout) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	if err := l.s.change(ofGame, l.name, asMap(now)); err != nil {
		return err
	}
	return l.s.change(yoursInGame, l.name, nil)
}

// Snapping returns what counts for the game.
func (s Settings) Snapping() Snapping {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	return s.snappingUpTo(yoursInGame)
}

// KeepSnapping remembers what the user has chosen, like KeptLayout.Keep.
func (s Settings) KeepSnapping(chosen Snapping) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(snappingSetting, differing(asMap(chosen), asMap(s.snappingUpTo(ofGame))))
}

func (s Settings) snappingUpTo(last place) Snapping {
	snapping := StartSnapping
	snapping.Step = 0 // the window has to know that nobody has chosen, because of units
	fill(&snapping, s.table(snappingSetting, last))
	return snapping
}

// Colors returns what counts for the game.
func (s Settings) Colors() Colors {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	return s.colorsUpTo(yoursInGame)
}

// KeepColors remembers what the user has chosen, like KeptLayout.Keep.
func (s Settings) KeepColors(chosen Colors) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(colorsSetting, differing(asMap(chosen), asMap(s.colorsUpTo(ofGame))))
}

func (s Settings) colorsUpTo(last place) (colors Colors) {
	fill(&colors, s.table(colorsSetting, last))
	colors.Numbers = NewColorWay(string(colors.Numbers)) // the file can have any text
	return colors
}

// Overlays returns which overlays the user has chosen.
func (s Settings) Overlays() (chosen Overlays) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	fill(&chosen, s.table(overlaysSetting, yoursInGame))
	maps.DeleteFunc(chosen.Chosen, func(_ string, on bool) bool { return !on })
	return chosen
}

// KeepOverlays remembers what the user has chosen.
func (s Settings) KeepOverlays(chosen Overlays) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(overlaysSetting, differing(asMap(chosen), asMap(Overlays{})))
}

// LastScene returns the scene or template that was open last, or nothing. The setting has a
// scene without its folder.
func (s Settings) LastScene() paths.InGame {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	last := paths.NewInGame(filepath.ToSlash(valueOf[string](s, openSetting, yoursInGame)))
	if !last.IsSet() || last.IsIn(filekind.TemplateDir) {
		return last
	}
	return last.In(filekind.SceneDir)
}

// KeepScene remembers which scene or template is open.
func (s Settings) KeepScene(file paths.InGame) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	s.keep(openSetting, string(file.From(filekind.SceneDir)))
}

// valueOf returns a setting that may be in one place and starts with nothing.
func valueOf[T string | bool](s Settings, name string, in place) (is T) {
	values, _ := s.readPlace(in)
	for _, v := range values {
		if v.of.name == name {
			return v.is.(T)
		}
	}
	return is
}

// GameFile returns the path of the file with the settings of the game, for everybody who works on
// it. The file need not be there.
func (s Settings) GameFile() paths.OnDisk { return s.file(ofGame) }

// file returns the path of a file with settings, or nothing if there can be none.
func (s Settings) file(in place) paths.OnDisk {
	switch {
	case in == yours:
		return s.own
	case !s.dir.IsSet():
		return paths.Nowhere
	case in == ofGame:
		return editorFile.OnDisk(s.dir)
	}
	return editorLocalFile.OnDisk(s.dir)
}

// keep changes a setting for this game on this computer.
func (s Settings) keep(name string, value any) {
	if err := s.change(yoursInGame, name, value); err != nil {
		slog.Warn("settings not saved", "error", err) // they count until the editor closes
	}
}

// change writes a file in the folder of the game with another value for a setting. Without
// one, or with an empty table, the setting goes away. A file that cannot be read stays as it
// is, and what no setting is for stays in it.
func (s Settings) change(in place, name string, value any) error {
	keys, err := load(s.file(in))
	if err != nil {
		return Problem{s.file(in), err.Error()}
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
	return s.file(in).Replace(data)
}

// ignoreLocal keeps the files of this computer out of git. A file that is there already
// is the user's.
func (s Settings) ignoreLocal() error {
	path := ignoreFile.OnDisk(s.dir)
	if _, err := os.Stat(string(path)); err == nil {
		return nil
	}
	return path.Replace([]byte(ignoreLocals))
}

// fill puts values of settings in a struct.
func fill(into any, table map[string]any) {
	if err := toml.Fill(into, table); err != nil {
		panic(err) // the values have the right types already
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
