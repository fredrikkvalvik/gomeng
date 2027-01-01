package settings

import (
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
)

// Files says which files a setting may be in.
type Files int

const (
	// UserOnly is the person's own config.toml. Whatever runs a program has to be there, because a
	// game can come from somebody else.
	UserOnly Files = iota
	// ProjectOnly is the file of the game for everybody who works on it, .gomeng/editor.toml.
	ProjectOnly
	// LocalOnly is the file of the game that stays on this computer, .gomeng/editor.local.toml.
	LocalOnly
	// AnyFile is each of them, and the last one counts.
	AnyFile
)

func (f Files) has(p place) bool {
	return f == AnyFile || p == map[Files]place{UserOnly: yours, ProjectOnly: ofGame, LocalOnly: yoursInGame}[f]
}

// String names the files for a message.
func (f Files) String() string {
	return map[Files]string{UserOnly: "your own " + string(configFile), ProjectOnly: string(editorFile), LocalOnly: string(editorLocalFile), AnyFile: "any file"}[f]
}

// Name is the name of a setting as people write it in a file: up to three parts with a dot between
// them, such as panels.left.size.
//
//gomeng:text
type Name string

const (
	mostParts = 3
	// anyName is a part that stands for any text, in the name of a Family.
	anyName = "*"
)

var partOfName = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func (n Name) parts() []string { return strings.Split(string(n), ".") }

// check says what is wrong with a name that has to have a * in so many places. That is no part
// of it, because a game or a person chooses what is there.
func (n Name) check(stars int) error {
	own := slices.DeleteFunc(n.parts(), func(part string) bool { return part == anyName })
	if len(n.parts())-len(own) != stars {
		return fmt.Errorf("%s must have %d parts that are a *", n, stars)
	}
	if len(own) > mostParts {
		return fmt.Errorf("%s has more than %d parts", n, mostParts)
	}
	for _, part := range own {
		if !partOfName.MatchString(part) {
			return fmt.Errorf("%s: %q must have only letters, digits and _, and no digit first", n, part)
		}
	}
	return nil
}

// Value is what a setting can be.
type Value interface{ bool | float64 | ~string }

// Setting is one that a feature declares, with its type.
type Setting[T Value] struct{ setting }

// Option is something about a setting that not every one has.
type Option[T Value] func(*Setting[T])

// New declares a setting. start is what it is until somebody chooses, and about says what it is
// for. It has to be in the list of its package too, or else it counts as a mistake in a file.
func New[T Value](name Name, start T, about string, in Files, options ...Option[T]) Setting[T] {
	s := Setting[T]{setting{name: name, parts: name.parts(), start: plain(start), about: about, in: in, rule: ruleFor(plain(start))}}
	for _, option := range options {
		option(&s)
	}
	return s
}

// Between is for a number that must not be lower or higher than these.
func Between(low, high float64) Option[float64] {
	return func(s *Setting[float64]) {
		s.rule = rule{
			fits: func(is any) bool { return is.(float64) >= low && is.(float64) <= high },
			text: fmt.Sprintf("a number from %g to %g", low, high),
		}
	}
}

// OneOf is for a setting that can only be one of these.
func OneOf[T Value](all ...T) Option[T] {
	var texts []string
	for _, one := range all {
		texts = append(texts, textOfValue(plain(one)))
	}
	return func(s *Setting[T]) {
		s.rule = rule{
			fits: func(is any) bool { return slices.Contains(all, typed[T](is)) },
			text: strings.Join(texts, " or "),
		}
	}
}

// Get returns what counts.
func (s Setting[T]) Get(from Settings) T {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	return typed[T](from.upTo(s.setting, yoursInGame))
}

// Start returns what it is until somebody chooses.
func (s Setting[T]) Start() T { return typed[T](s.start) }

// Starting returns the setting with another start, for when that depends on the game. Nobody can
// choose a start that does not fit, so it tells that nobody has.
func (s Setting[T]) Starting(start T) Setting[T] {
	s.start = plain(start)
	return s
}

// Fits says if somebody can choose a value.
func (s Setting[T]) Fits(value T) bool {
	_, ok := s.fitting(plain(value))
	return ok
}

// To chooses a value.
func (s Setting[T]) To(value T) Choice {
	return func(Settings) []said { return []said{{s.setting, s.parts, plain(value)}} }
}

// Unset takes the setting out of the file.
func (s Setting[T]) Unset() Choice {
	return func(Settings) []said { return []said{{s.setting, s.parts, nil}} }
}

func (s Setting[T]) check() error {
	if err := s.name.check(0); err != nil {
		return err
	}
	if !s.Fits(s.Start()) {
		return fmt.Errorf("%s starts with %v, but must be %s", s.name, s.start, s.rule.text)
	}
	return nil
}

// Family is a setting that there is one of for each name that a game or a person chooses, such as
// for each overlay. They start with nothing.
type Family[T Value] struct{ setting }

// NewFamily declares one, like New. The name has a * for what can be any text.
func NewFamily[T Value](name Name, about string, in Files) Family[T] {
	var nothing T
	return Family[T]{New(name, nothing, about, in).setting}
}

// Of returns the one for a name.
func (f Family[T]) Of(name string) Setting[T] {
	one := f.setting
	one.parts = slices.Clone(f.parts)
	one.parts[slices.Index(f.parts, anyName)] = name
	return Setting[T]{one}
}

// Get returns all that are something, by their names.
func (f Family[T]) Get(from Settings) map[string]T {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	all := f.inFiles(from)
	var nothing T
	maps.DeleteFunc(all, func(_ string, is T) bool { return is == nothing })
	return all
}

// To chooses all of them. Those that are not in all become nothing.
func (f Family[T]) To(all map[string]T) Choice {
	return func(from Settings) (to []said) {
		now := f.inFiles(from)
		for name := range now {
			now[name] = all[name]
		}
		maps.Copy(now, all)
		for name, value := range now {
			to = append(to, f.Of(name).To(value)(from)...)
		}
		return to
	}
}

// inFiles returns those that any file has. Call it with settingsFiles held.
func (f Family[T]) inFiles(from Settings) map[string]T {
	all, at := map[string]T{}, slices.Index(f.parts, anyName)
	for _, p := range places {
		values, _ := from.readPlace(p, []setting{f.setting})
		for _, v := range values {
			all[v.path[at]] = typed[T](v.is)
		}
	}
	return all
}

func (f Family[T]) check() error { return f.name.check(1) }

// setting is a Setting or a Family as the files have it, without its type in Go.
type setting struct {
	name  Name
	parts []string // of the name; one of a family has its own name in place of the *
	start any      // what counts until somebody chooses: a bool, a float64 or a string
	about string   // what it is for
	in    Files    // the files that it may be in
	rule  rule     // what it can be
}

func (s setting) declared() setting { return s }

// isFamily says if there is one of these for each name.
func (s setting) isFamily() bool { return slices.Contains(s.name.parts(), anyName) }

// is says if a value in a file, by the names of the tables it is in, is for this setting.
func (s setting) is(path []string) bool { return len(path) == len(s.parts) && s.begins(path) }

// begins says if the names are those of the setting as far as they go.
func (s setting) begins(path []string) bool {
	if len(path) > len(s.parts) {
		return false
	}
	for i, name := range path {
		if name != s.parts[i] && s.parts[i] != anyName {
			return false
		}
	}
	return true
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

// plain and typed go between a value in Go and the same in a file.
func plain[T Value](value T) any {
	if v := reflect.ValueOf(value); v.Kind() == reflect.String {
		return v.String()
	}
	return value
}

func typed[T Value](is any) T {
	return reflect.ValueOf(is).Convert(reflect.TypeFor[T]()).Interface().(T)
}
