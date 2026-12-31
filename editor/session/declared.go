package session

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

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

// setting is something that somebody can choose. All there are is in declared.
type setting struct {
	name  string   // as in the files, with a dot between tables. A * stands for any text.
	start any      // what counts until somebody chooses: a bool, a float64 or a string
	about string   // what it is for
	in    []place  // the files that it may be in
	parts []string // of name
}

// anyName is for settings that there is one of for each name, such as what a scene is
// listed under. They start with nothing.
const anyName = "*"

// The names of the settings, or of the tables they are in.
const (
	codeSetting      = "code-command"
	unfocusedSetting = "update-unfocused"
	layoutSetting    = "panels"
	layoutOfSetting  = layoutSetting + " of " // and the name of a workbench
	snappingSetting  = "snapping"
	colorsSetting    = "colors"
	scenesSetting    = "scenes"
	templatesSetting = "templates"
	overlaysSetting  = "overlays"
	openSetting      = "open"
)

var (
	// StartLayout is that of the main window until somebody chooses another.
	StartLayout = Layout{
		Left:    Panel{View: "project", Size: 17},
		Right:   Panel{View: "inspector", Size: 31},
		Bottom:  Panel{View: "files", Size: 30},
		Preview: 30,
	}
	// StartSnapping is where things stop until somebody chooses something else: in 2D at the
	// size of many tiles.
	StartSnapping = Snapping{Step: 16, Step3D: 0.5}
)

// declared are all settings, in the order that they are shown in.
var declared = declare()

func declare() (all []setting) {
	add := func(name string, start any, about string, in ...place) {
		all = append(all, setting{name: name, start: start, about: about, in: in, parts: strings.Split(name, ".")})
	}
	// Both files of a game can come from somebody else, who must not choose what runs here.
	add(codeSetting, "", "The command that opens code", yours)
	add(unfocusedSetting, false, "If the scene and the previews go on while another program has the focus", yours)
	layout := func(table, of string, start Layout) {
		for _, p := range []struct {
			name  string
			start Panel
		}{{"left", start.Left}, {"right", start.Right}, {"bottom", start.Bottom}} {
			add(table+"."+p.name+".view", p.start.View, "What the "+p.name+" panel"+of+" shows", places...)
			add(table+"."+p.name+".size", p.start.Size, "How large it is, in percent", places...)
			add(table+"."+p.name+".hidden", p.start.Hidden, "If it is hidden", places...)
		}
		add(table+".preview", start.Preview, "How high the preview in the inspector"+of+" is, in percent", places...)
	}
	layout(layoutSetting, "", StartLayout)
	layout(layoutOfSetting+anyName, " of a workbench", Layout{})
	add(snappingSetting+".on", StartSnapping.On, "If places stop at steps", places...)
	add(snappingSetting+".step", StartSnapping.Step, "The step in 2D. Until somebody chooses one, a game with units has 1.", places...)
	add(snappingSetting+".step-3d", StartSnapping.Step3D, "The step in 3D", places...)
	add(colorsSetting+".numbers", RGBA, "How a color is written in numbers: "+strings.Join(ColorWays, " or "), places...)
	add(scenesSetting+"."+anyName, "", "What a scene is listed under", ofGame)
	add(templatesSetting+"."+anyName, "", "What a template is listed under", ofGame)
	add(overlaysSetting+".on", false, "If the chosen overlays show over the game", yoursInGame)
	add(overlaysSetting+".hide-pictures", false, "If nothing but those shows then", yoursInGame)
	add(overlaysSetting+".chosen."+anyName, false, "If an overlay is chosen", yoursInGame)
	add(openSetting, "", "The scene that was open last", yoursInGame)
	return all
}

// isFamily says if there is one of these for each name.
func (s setting) isFamily() bool { return strings.Contains(s.name, anyName) }

// is says if a value in a file, by the names of the tables it is in, is for this setting.
func (s setting) is(path []string) bool { return len(path) == len(s.parts) && s.begins(path) }

// begins says if the names are those of the setting as far as they go.
func (s setting) begins(path []string) bool {
	if len(path) > len(s.parts) {
		return false
	}
	for i, name := range path {
		before, family := strings.CutSuffix(s.parts[i], anyName)
		if name != s.parts[i] && !(family && strings.HasPrefix(name, before)) {
			return false
		}
	}
	return true
}

// SettingProblem is a setting that does not count, or a whole file.
type SettingProblem struct{ File, Text string }

func (p SettingProblem) Error() string { return p.File + ": " + p.Text }

// said is what a file says about a setting.
type said struct {
	of   setting
	path []string
	is   any
}

// readPlace returns what one of the files says, in the order of the settings. What is
// wrong with one value never changes another.
func (s Settings) readPlace(from place) (values []said, problems []SettingProblem) {
	file := s.file(from)
	keys, err := load(file)
	if err != nil {
		return nil, []SettingProblem{{file, err.Error()}}
	}
	wrong := func(path []string, format string, args ...any) {
		problems = append(problems, SettingProblem{file, nameOf(path) + " " + fmt.Sprintf(format, args...) + ", so it does not count"})
	}
	var look func(path []string, table map[string]any)
	look = func(path []string, table map[string]any) {
		for _, name := range slices.Sorted(maps.Keys(table)) {
			path, found := append(slices.Clone(path), name), table[name]
			if inside, ok := found.(map[string]any); ok {
				look(path, inside)
				continue
			}
			i := slices.IndexFunc(declared, func(d setting) bool { return d.is(path) })
			if i < 0 {
				if slices.ContainsFunc(declared, func(d setting) bool { return d.begins(path) }) {
					wrong(path, "must be a table, written as [%s]", nameOf(path))
				} else {
					wrong(path, "is no setting")
				}
				continue
			}
			d := declared[i]
			is, fits := fitting(found, d.start)
			switch {
			case !slices.Contains(d.in, from):
				wrong(path, "may only be in %s", s.filesOf(d))
			case !fits:
				wrong(path, "must be %s", kindOf(d.start))
			default:
				values = append(values, said{d, path, is})
			}
		}
	}
	look(nil, keys)
	slices.SortStableFunc(values, func(a, b said) int {
		return slices.IndexFunc(declared, func(d setting) bool { return d.name == a.of.name }) -
			slices.IndexFunc(declared, func(d setting) bool { return d.name == b.of.name })
	})
	return values, problems
}

// load reads a file with settings. Without one, there are no keys.
func load(file string) (map[string]any, error) {
	text, err := os.ReadFile(file)
	if file == "" || errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	keys, err := toml.Read(text)
	if keys == nil {
		keys = map[string]any{} // the file is empty
	}
	return keys, err
}

// fitting returns a value of a file as a setting with a start value has it.
func fitting(found, start any) (is any, ok bool) {
	switch start.(type) {
	case bool:
		is, ok = found.(bool)
	case string:
		is, ok = found.(string)
	case float64:
		number, isNumber := found.(float64)
		if whole, isWhole := found.(int64); isWhole {
			number, isNumber = float64(whole), true // people write 8, not 8.0
		}
		is, ok = number, isNumber && number > 0 && !math.IsInf(number, 0)
	}
	return is, ok
}

func kindOf(start any) string {
	switch start.(type) {
	case bool:
		return "true or false"
	case string:
		return `a text, written as "…"`
	}
	return "a number above 0"
}

// filesOf names the files that a setting may be in.
func (s Settings) filesOf(d setting) string {
	var names []string
	for _, p := range d.in {
		names = append(names, map[place]string{yours: "your own " + configFile, ofGame: editorFile, yoursInGame: editorLocalFile}[p])
	}
	return strings.Join(names, " or ")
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

// table returns what the files say about the settings in a table, up to a place. In
// there, the later ones have won.
func (s Settings) table(name string, last place) map[string]any {
	table := map[string]any{}
	for _, p := range places[:last+1] {
		values, _ := s.readPlace(p)
		for _, v := range values {
			if v.path[0] != name || len(v.path) == 1 {
				continue
			}
			in := table
			for _, name := range v.path[1 : len(v.path)-1] {
				if in[name] == nil {
					in[name] = map[string]any{}
				}
				in = in[name].(map[string]any)
			}
			in[v.path[len(v.path)-1]] = v.is
		}
	}
	return table
}

// Problems returns what in the files does not count, and why.
func (s Settings) Problems() (all []SettingProblem) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	for _, p := range places {
		_, problems := s.readPlace(p)
		all = append(all, problems...)
	}
	return all
}

// Chosen is a setting with the value that counts.
type Chosen struct {
	Name  string
	Value string // as a file has it
	From  string // the file that says so, or empty if nobody has chosen
	About string
}

// All returns every setting with its value. Outside of a game, these are the ones that a
// user can choose for every game.
func (s Settings) All() (all []Chosen) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	chosen := map[string][]Chosen{} // by the name of the declaration
	for _, p := range places {
		values, _ := s.readPlace(p)
		for _, v := range values {
			now := Chosen{nameOf(v.path), textOfValue(v.is), s.file(p), v.of.about}
			same := func(c Chosen) bool { return c.Name == now.Name }
			chosen[v.of.name] = append(slices.DeleteFunc(chosen[v.of.name], same), now)
		}
	}
	for _, d := range declared {
		switch {
		case len(chosen[d.name]) > 0:
			all = append(all, chosen[d.name]...)
		case !d.isFamily() && (s.dir != "" || slices.Contains(d.in, yours)):
			all = append(all, Chosen{d.name, textOfValue(d.start), "", d.about})
		}
	}
	return all
}

func textOfValue(is any) string {
	switch is := is.(type) {
	case string:
		return toml.String(is)
	case float64:
		return strconv.FormatFloat(is, 'g', -1, 64)
	}
	return fmt.Sprint(is)
}

// The files in the folder of a game, as people name them.
var (
	editorFile      = filepath.Join(settingsDir, editorSet+settingsExt)
	editorLocalFile = filepath.Join(settingsDir, editorSet+localExt)
)
