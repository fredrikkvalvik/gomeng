package settings

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"reflect"
	"regexp"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

// KeepInEveryGame remembers choices in the user's own file: all of them, or none. People write that
// by hand, so only the lines of these settings change. They cannot be in a table.
func (s Settings) KeepInEveryGame(choices ...Choice) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	text, err := os.ReadFile(string(s.own))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	changed := false
	for _, to := range s.all(choices) {
		if err := to.check(yours); err != nil {
			return Problem{s.own, err.Error()}
		}
		if to.is == s.upTo(to.of, yours) {
			continue
		}
		if text, err = setLine(text, to.of.name, to.is); err != nil {
			return Problem{s.own, err.Error()}
		}
		changed = true
	}
	if !changed {
		return nil
	}
	return s.own.Replace(text)
}

// setLine changes the line of a setting that is in no table, or adds one, and keeps all the
// rest of a file that somebody has written by hand. If that cannot be done, it says so.
func setLine(text []byte, name Name, value any) ([]byte, error) {
	want, err := readKeys(text)
	if err != nil {
		return nil, err
	}
	line := string(name) + " = " + textOfValue(value)
	var changed string
	if at := lineOf(text, name); at != nil {
		changed = string(text[:at[0]]) + line + commentOf(string(text[at[0]:at[1]])) + string(text[at[1]:])
	} else {
		// Before any table, but after what the file says about itself.
		top := len(regexp.MustCompile(`\A(#[^\n]*\n)+\r?\n`).Find(text))
		changed = string(text[:top]) + line + "\n" + string(text[top:])
	}
	want[string(name)] = value
	if now, err := readKeys([]byte(changed)); err != nil || !reflect.DeepEqual(now, want) {
		return nil, fmt.Errorf("the editor cannot change %s without changing more, so write it there yourself: %s", name, line)
	}
	return []byte(changed), nil
}

// lineOf returns where the line of a setting begins and ends, or else the one with its old name.
func lineOf(text []byte, name Name) []int {
	names := []Name{name}
	for old, now := range oldNames {
		if now == name {
			names = append(names, old)
		}
	}
	for _, name := range names {
		if at := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(string(name)) + `[ \t]*=[^\r\n]*`).FindIndex(text); at != nil {
			return at
		}
	}
	return nil
}

// commentOf returns the comment at the end of a line with a setting, with the space before it.
func commentOf(line string) string {
	for i, r := range line {
		if r != '#' {
			continue
		}
		if _, err := toml.Read([]byte(line[:i])); err == nil { // or it is inside of the text
			return line[len(strings.TrimRight(line[:i], " \t")):]
		}
	}
	return ""
}
