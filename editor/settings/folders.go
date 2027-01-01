package settings

import (
	"encoding/gob"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// UserFolder is what the editor's folders are called in those of the user.
const UserFolder paths.OnDisk = "gomeng"

const (
	// configFile has what the user has chosen for every game. People write it by hand.
	configFile paths.OnDisk = "config.toml"
	// recentFile and placeFile have what the editor remembers.
	recentFile paths.OnDisk = "recent"
	placeFile  paths.OnDisk = "new-games"
	// commandFile is where older versions had the command that opens code.
	commandFile paths.OnDisk = "code-command"
)

// Folders are where the editor keeps what belongs to the user and to no game.
type Folders struct {
	Settings paths.OnDisk // what the user has chosen
	State    paths.OnDisk // what has just happened, such as which projects were open
}

// UserFolders returns the folders of the user. The first time, it takes over what older
// versions had elsewhere. One of these things is the command that opens code, which is a setting
// now.
func UserFolders(codeCommand Setting[string]) (Folders, error) {
	f, old, err := foldersOn(runtime.GOOS, os.Getenv)
	if err != nil {
		return f, fmt.Errorf("find the folder for settings: %w", err)
	}
	if err := f.takeOver(old, codeCommand); err != nil {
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
		f = Folders{settings.Join(UserFolder), state.Join(UserFolder)}
		return f, f.Settings, nil
	}
	home := paths.NewOnDisk(env("HOME"))
	if !home.IsSet() {
		return f, paths.Nowhere, errors.New("$HOME is not set")
	}
	folder := func(variable string, standard paths.OnDisk) paths.OnDisk {
		if dir := env(variable); filepath.IsAbs(dir) { // others do not count, by the rules for these
			return paths.NewOnDisk(dir).Join(UserFolder)
		}
		return home.Join(standard).Join(UserFolder)
	}
	const config, state, library paths.OnDisk = ".config", ".local/state", "Library/Application Support"
	f = Folders{folder("XDG_CONFIG_HOME", config), folder("XDG_STATE_HOME", state)}
	old = f.Settings
	if system == "darwin" {
		old = home.Join(library).Join(UserFolder)
	}
	return f, old, nil
}

// takeOver copies what older versions had in one folder, once. That folder stays as it is.
func (f Folders) takeOver(old paths.OnDisk, codeCommand Setting[string]) error {
	recent := f.State.Join(recentFile)
	if _, err := os.Stat(string(recent)); !errors.Is(err, fs.ErrNotExist) {
		return err // it is there, so this is not the first time
	}
	var problems []error
	own := f.SettingsOf(paths.Nowhere)
	if command := readAs[string](old.Join(commandFile)); command != "" && codeCommand.Get(own) == "" {
		problems = append(problems, own.KeepInEveryGame(codeCommand.To(command)))
	}
	if place, err := os.ReadFile(string(old.Join(placeFile))); err == nil {
		problems = append(problems, f.State.Join(placeFile).Replace(place))
	}
	problems = append(problems, writeAs(recent, readAs[[]string](old.Join(recentFile))))
	return errors.Join(problems...)
}

// ConfigFile returns the path of the user's own settings. The file need not be there.
func (f Folders) ConfigFile() paths.OnDisk { return f.Settings.Join(configFile) }

// MakeConfigFile makes the user's own settings if there are none, for somebody who wants to write
// in them.
func (f Folders) MakeConfigFile() error {
	if _, err := os.Stat(string(f.ConfigFile())); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return f.ConfigFile().Replace([]byte("# Your settings for every game. To see all there are, run gomeng config\n\n"))
}

// SettingsOf returns the settings for the game in a directory, or outside of one if that is
// paths.Nowhere.
func (f Folders) SettingsOf(dir paths.OnDisk) Settings { return Of(f.ConfigFile(), dir) }

// Remembered returns the files with what the editor remembers, if they are there or not.
func (f Folders) Remembered() []paths.OnDisk {
	return []paths.OnDisk{f.State.Join(recentFile), f.State.Join(placeFile)}
}

// RecentGames returns the directories of the last projects, the newest first.
func (f Folders) RecentGames() []paths.OnDisk {
	return readAs[[]paths.OnDisk](f.State.Join(recentFile))
}

// KeepRecentGames remembers them.
func (f Folders) KeepRecentGames(dirs []paths.OnDisk) error {
	var texts []string // what other versions of the editor have in this file
	for _, dir := range dirs {
		texts = append(texts, string(dir))
	}
	return writeAs(f.State.Join(recentFile), texts)
}

// PlaceOfNewGames returns the directory that the last new game went in, or paths.Nowhere.
func (f Folders) PlaceOfNewGames() paths.OnDisk {
	place, _ := os.ReadFile(string(f.State.Join(placeFile))) // without the file, there is none
	return paths.NewOnDisk(string(place))
}

// KeepPlaceOfNewGames remembers it.
func (f Folders) KeepPlaceOfNewGames(parent paths.OnDisk) error {
	return f.State.Join(placeFile).Replace([]byte(parent))
}

// readAs reads something that writeAs has written. What cannot be read is as if it had never
// been there.
func readAs[T any](path paths.OnDisk) (what T) {
	file, err := os.Open(string(path))
	if err == nil {
		defer file.Close()
		err = gob.NewDecoder(file).Decode(&what)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		slog.Warn("what the editor remembers not read", "file", path, "error", err)
	}
	return what
}

func writeAs[T any](path paths.OnDisk, what T) error {
	if err := os.MkdirAll(string(path.Folder()), 0o755); err != nil {
		return err
	}
	file, err := os.Create(string(path))
	if err != nil {
		return err
	}
	return errors.Join(gob.NewEncoder(file).Encode(what), file.Close())
}
