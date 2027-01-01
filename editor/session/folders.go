package session

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/toml"
)

const (
	// userFolder is what the editor's folders are called in those of the user.
	userFolder paths.OnDisk = "gomeng"
	// configFile has what the user has chosen for every game. People write it by hand.
	configFile paths.OnDisk = "config.toml"
	// recentFile and placeFile have what the editor remembers.
	recentFile paths.OnDisk = "recent"
	placeFile  paths.OnDisk = "new-games"
)

// Folders are where the editor keeps what belongs to the user and to no game.
type Folders struct {
	Settings paths.OnDisk // what the user has chosen
	State    paths.OnDisk // what has just happened, such as which projects were open
}

// UserFolders returns the folders of the user. The first time, it takes over what older
// versions had elsewhere.
func UserFolders() (Folders, error) {
	f, old, err := foldersOn(runtime.GOOS, os.Getenv)
	if err != nil {
		return f, fmt.Errorf("find the folder for settings: %w", err)
	}
	if err := f.takeOver(old); err != nil {
		slog.Warn("not everything taken over from "+string(old), "error", err) // the editor works without
	}
	return f, nil
}

// foldersOn returns the folders on a system, and the one where older versions had everything.
func foldersOn(system string, env func(string) string) (f Folders, old paths.OnDisk, err error) {
	if system == "windows" {
		settings, state := paths.NewOnDisk(env("AppData")), paths.NewOnDisk(env("LocalAppData"))
		if !settings.IsSet() || !state.IsSet() {
			return f, paths.Nowhere, errors.New("%AppData% or %LocalAppData% is not set")
		}
		f = Folders{settings.Join(userFolder), state.Join(userFolder)}
		return f, f.Settings, nil
	}
	home := paths.NewOnDisk(env("HOME"))
	if !home.IsSet() {
		return f, paths.Nowhere, errors.New("$HOME is not set")
	}
	folder := func(variable string, standard paths.OnDisk) paths.OnDisk {
		if dir := env(variable); filepath.IsAbs(dir) { // others do not count, by the rules for these
			return paths.NewOnDisk(dir).Join(userFolder)
		}
		return home.Join(standard).Join(userFolder)
	}
	const config, state, library paths.OnDisk = ".config", ".local/state", "Library/Application Support"
	f = Folders{folder("XDG_CONFIG_HOME", config), folder("XDG_STATE_HOME", state)}
	old = f.Settings
	if system == "darwin" {
		old = home.Join(library).Join(userFolder)
	}
	return f, old, nil
}

// takeOver copies what older versions had in one folder, once. That folder stays as it is.
func (f Folders) takeOver(old paths.OnDisk) error {
	recent := f.State.Join(recentFile)
	if _, err := os.Stat(string(recent)); !errors.Is(err, fs.ErrNotExist) {
		return err // it is there, so this is not the first time
	}
	var problems []error
	const commandFile paths.OnDisk = codeSetting
	if command := readAs[string](old.Join(commandFile)); command != "" && f.CodeCommand() == "" {
		problems = append(problems, f.KeepCodeCommand(command))
	}
	if place, err := os.ReadFile(string(old.Join(placeFile))); err == nil {
		problems = append(problems, replaceFile(f.State.Join(placeFile), place))
	}
	problems = append(problems, writeAs(recent, readAs[[]string](old.Join(recentFile))))
	return errors.Join(problems...)
}

// ConfigFile returns the path of the user's own settings. The file need not be there.
func (f Folders) ConfigFile() paths.OnDisk { return f.Settings.Join(configFile) }

// SettingsOf returns the settings for the game in a directory, or outside of one if that is
// paths.Nowhere.
func (f Folders) SettingsOf(dir paths.OnDisk) Settings { return SettingsOf(f.ConfigFile(), dir) }

// CodeCommand returns the command that the user opens code with, or nothing.
func (f Folders) CodeCommand() string { return ownSetting[string](f, codeSetting) }

// KeepCodeCommand remembers it for all games.
func (f Folders) KeepCodeCommand(command string) error {
	return keepOwnSetting(f, codeSetting, command)
}

// UpdateUnfocused says if the scene and the previews go on while the editor does not have the
// focus.
func (f Folders) UpdateUnfocused() bool { return ownSetting[bool](f, unfocusedSetting) }

// KeepUpdateUnfocused remembers it for all games.
func (f Folders) KeepUpdateUnfocused(on bool) error { return keepOwnSetting(f, unfocusedSetting, on) }

// ownSetting returns a setting that may only be in the user's own file, and is in no table.
func ownSetting[T string | bool](f Folders, name string) T {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	return valueOf[T](f.SettingsOf(paths.Nowhere), name, yours)
}

// keepOwnSetting changes one in the file.
func keepOwnSetting[T string | bool](f Folders, name string, to T) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	if to == valueOf[T](f.SettingsOf(paths.Nowhere), name, yours) {
		return nil
	}
	text, err := os.ReadFile(string(f.ConfigFile()))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if text, err = setLine(text, name, to); err != nil {
		return SettingProblem{f.ConfigFile(), err.Error()}
	}
	return replaceFile(f.ConfigFile(), text)
}

// setLine changes the line of a setting that is in no table, or adds one, and keeps all the
// rest of a file that somebody has written by hand. If that cannot be done, it says so.
func setLine(text []byte, name string, value any) ([]byte, error) {
	want, err := toml.Read(text)
	if err != nil {
		return nil, err
	}
	if want == nil {
		want = map[string]any{}
	}
	line := name + " = " + textOfValue(value)
	var changed string
	if at := regexp.MustCompile(`(?m)^[ \t]*` + regexp.QuoteMeta(name) + `[ \t]*=[^\r\n]*`).FindIndex(text); at != nil {
		changed = string(text[:at[0]]) + line + commentOf(string(text[at[0]:at[1]])) + string(text[at[1]:])
	} else {
		// Before any table, but after what the file says about itself.
		top := len(regexp.MustCompile(`\A(#[^\n]*\n)+\r?\n`).Find(text))
		changed = string(text[:top]) + line + "\n" + string(text[top:])
	}
	want[name] = value
	if now, err := toml.Read([]byte(changed)); err != nil || !reflect.DeepEqual(now, want) {
		return nil, fmt.Errorf("the editor cannot change %s without changing more, so write it there yourself: %s", name, line)
	}
	return []byte(changed), nil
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

// EditConfig returns a command that opens the user's own settings, and makes the file if
// there is none. It takes the terminal's editor, by VISUAL or EDITOR in env, or else the
// command that opens code.
func (f Folders) EditConfig(env func(string) string) (*exec.Cmd, error) {
	path := f.ConfigFile()
	if _, err := os.Stat(string(path)); errors.Is(err, fs.ErrNotExist) {
		err = replaceFile(path, []byte("# Your settings for every game. To see all there are, run gomeng config\n\n"))
		if err != nil {
			return nil, err
		}
	}
	command := env("VISUAL")
	if command == "" {
		command = env("EDITOR")
	}
	var words []string
	var err error
	if strings.TrimSpace(command) == "" {
		words, err = codeCommand(f.CodeCommand(), f.Settings, CodeLine{File: path, Line: 1})
	} else {
		words, err = wordsOf(command)
		words = append(words, string(path))
	}
	if err != nil {
		return nil, fmt.Errorf("%w: set EDITOR to the name of your editor, or open the file yourself: %s", err, path)
	}
	return exec.Command(words[0], words[1:]...), nil
}
