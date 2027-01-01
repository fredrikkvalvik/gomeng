package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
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

// setting is something that somebody can choose, as the files have it: without its type in Go.
type setting struct {
	name  string   // as in the files, with a dot between tables. A * stands for any text.
	start any      // what counts until somebody chooses: a bool, a float64 or a string
	about string   // what it is for
	in    Files    // the files that it may be in
	parts []string // of name
	rule  rule     // what it can be
}

// rule says which values of the right type count, and how a message puts that.
type rule struct {
	fits func(is any) bool
	text string
}

// ruleFor returns what holds for a setting without an option about its values.
func ruleFor(start any) rule {
	switch start.(type) {
	case bool:
		return rule{func(any) bool { return true }, "true or false"}
	case string:
		return rule{func(any) bool { return true }, `a text, written as "…"`}
	}
	return rule{func(is any) bool { return is.(float64) > 0 }, "a number above 0"}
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
	colorsSetting    = "colors"
	scenesSetting    = "scenes"
	templatesSetting = "templates"
	overlaysSetting  = "overlays"
	openSetting      = "open"
)

// StartLayout is that of the main window until somebody chooses another.
var StartLayout = Layout{
	Left:    Panel{View: ProjectView, Size: 17},
	Right:   Panel{View: InspectorView, Size: 31},
	Bottom:  Panel{View: FilesView, Size: 30},
	Preview: 30,
}

// The settings that no feature declares yet, before and after those of snapping. They go away
// with plan 070.
var (
	OldFirst, OldLast = declare()
	declared          = slices.Concat(OldFirst, OldLast).settings()
)

func declare() (first, last List) {
	to := &first
	add := func(name string, start any, about string, in Files) {
		*to = append(*to, setting{name, start, about, in, strings.Split(name, "."), ruleFor(start)})
	}
	// Both files of a game can come from somebody else, who must not choose what runs here.
	add(codeSetting, "", "The command that opens code", UserOnly)
	add(unfocusedSetting, false, "If the scene and the previews go on while another program has the focus", UserOnly)
	layout := func(table, of string, start Layout) {
		for _, p := range []struct {
			name  string
			start Panel
		}{{"left", start.Left}, {"right", start.Right}, {"bottom", start.Bottom}} {
			add(table+"."+p.name+".view", string(p.start.View), "What the "+p.name+" panel"+of+" shows", AnyFile)
			add(table+"."+p.name+".size", p.start.Size, "How large it is, in percent", AnyFile)
			add(table+"."+p.name+".hidden", p.start.Hidden, "If it is hidden", AnyFile)
		}
		add(table+".preview", start.Preview, "How high the preview in the inspector"+of+" is, in percent", AnyFile)
	}
	layout(layoutSetting, "", StartLayout)
	layout(layoutOfSetting+anyName, " of a workbench", Layout{})
	to = &last
	add(colorsSetting+".numbers", string(RGBA), fmt.Sprintf("How a color is written in numbers: %s or %s", RGBA, HSLA), AnyFile)
	add(scenesSetting+"."+anyName, "", "What a scene is listed under", ProjectOnly)
	add(templatesSetting+"."+anyName, "", "What a template is listed under", ProjectOnly)
	add(overlaysSetting+".on", false, "If the chosen overlays show over the game", LocalOnly)
	add(overlaysSetting+".hide-pictures", false, "If nothing but those shows then", LocalOnly)
	add(overlaysSetting+".chosen."+anyName, false, "If an overlay is chosen", LocalOnly)
	add(openSetting, "", "The scene that was open last", LocalOnly)
	return first, last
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

// Problem is a setting that does not count, or a whole file.
type Problem struct {
	File paths.OnDisk
	Text string
}

func (p Problem) Error() string { return string(p.File) + ": " + p.Text }

// said is what a file says about a setting.
type said struct {
	of   setting
	path []string
	is   any
}

// readPlace returns what one of the files says about the known settings, in the order of those.
// What is wrong with one value never changes another.
func (s Settings) readPlace(from place, known []setting) (values []said, problems []Problem) {
	file := s.file(from)
	keys, err := load(file)
	if err != nil {
		return nil, []Problem{{file, err.Error()}}
	}
	wrong := func(path []string, format string, args ...any) {
		problems = append(problems, Problem{file, nameOf(path) + " " + fmt.Sprintf(format, args...) + ", so it does not count"})
	}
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
				if slices.ContainsFunc(known, func(d setting) bool { return d.begins(path) }) {
					wrong(path, "must be a table, written as [%s]", nameOf(path))
				} else {
					wrong(path, "is no setting")
				}
				continue
			}
			d := known[i]
			is, fits := d.fitting(found)
			switch {
			case !d.in.has(from):
				wrong(path, "may only be in %s", d.in)
			case !fits:
				wrong(path, "must be %s", d.rule.text)
			default:
				values = append(values, said{d, path, is})
			}
		}
	}
	look(nil, keys)
	slices.SortStableFunc(values, func(a, b said) int {
		return slices.IndexFunc(known, func(d setting) bool { return d.name == a.of.name }) -
			slices.IndexFunc(known, func(d setting) bool { return d.name == b.of.name })
	})
	return values, problems
}

// load reads a file with settings, with the names that they have now. Without one, there are no
// keys.
func load(file paths.OnDisk) (map[string]any, error) {
	text, err := os.ReadFile(string(file))
	if !file.IsSet() || errors.Is(err, fs.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	keys, err := toml.Read(text)
	if keys == nil {
		keys = map[string]any{} // the file is empty
	}
	rename(keys)
	return keys, err
}

// fitting returns a value of a file as the setting has it, and if that can count.
func (s setting) fitting(found any) (is any, ok bool) {
	switch s.start.(type) {
	case bool:
		is, ok = found.(bool)
	case string:
		is, ok = found.(string)
	case float64:
		number, isNumber := found.(float64)
		if whole, isWhole := found.(int64); isWhole {
			number, isNumber = float64(whole), true // people write 8, not 8.0
		}
		is, ok = number, isNumber && !math.IsInf(number, 0)
	}
	return is, ok && s.rule.fits(is)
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
		values, _ := s.readPlace(p, declared)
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

// Problems returns what in the files does not count, and why. known has all settings there are.
func (s Settings) Problems(known List) (all []Problem) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	for _, p := range places {
		_, problems := s.readPlace(p, known.settings())
		all = append(all, problems...)
	}
	return all
}

// Chosen is a setting with the value that counts.
type Chosen struct {
	Name  string
	Value string       // as a file has it
	From  paths.OnDisk // the file that says so, or paths.Nowhere if nobody has chosen
	About string
}

// All returns every setting of a list with its value. Outside of a game, these are the ones that a
// user can choose for every game.
func (s Settings) All(known List) (all []Chosen) {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	chosen := map[string][]Chosen{} // by the name of the declaration
	for _, p := range places {
		values, _ := s.readPlace(p, known.settings())
		for _, v := range values {
			now := Chosen{nameOf(v.path), textOfValue(v.is), s.file(p), v.of.about}
			same := func(c Chosen) bool { return c.Name == now.Name }
			chosen[v.of.name] = append(slices.DeleteFunc(chosen[v.of.name], same), now)
		}
	}
	for _, d := range known.settings() {
		switch {
		case len(chosen[d.name]) > 0:
			all = append(all, chosen[d.name]...)
		case !d.isFamily() && (s.dir.IsSet() || d.in.has(yours)):
			all = append(all, Chosen{d.name, textOfValue(d.start), paths.Nowhere, d.about})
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
