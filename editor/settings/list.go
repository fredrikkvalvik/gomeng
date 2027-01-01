package settings

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// List has settings in the order that they are shown in.
type List []Declared

// Declared is a Setting or a Family.
type Declared interface {
	declared() setting
	check() error // says what is wrong with the declaration by itself
}

func (l List) settings() (all []setting) {
	for _, d := range l {
		all = append(all, d.declared())
	}
	return all
}

// Check says what is wrong with the declarations, for a test.
func (l List) Check() error {
	var problems []error
	for i, d := range l {
		problems = append(problems, d.check())
		one := d.declared()
		one.parts = lower(one.parts)
		for j, other := range l.settings() {
			if i != j && one.begins(lower(other.parts)) {
				problems = append(problems, fmt.Errorf("%s and %s have the same name, or one is a table with the other", one.name, other.name))
			}
		}
	}
	return errors.Join(problems...)
}

func lower(parts []string) []string {
	return strings.Split(strings.ToLower(strings.Join(parts, ".")), ".")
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
	chosen := map[Name][]Chosen{} // by the name of the declaration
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
			all = append(all, Chosen{string(d.name), textOfValue(d.start), paths.Nowhere, d.about})
		}
	}
	return all
}
