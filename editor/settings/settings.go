// Package settings has what somebody can choose in the editor: for all games, for one game, and for
// one game on this computer. It reads the files of these, checks them and writes them.
package settings

import (
	"os"
	"sync"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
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

// valueOf returns a setting that may be in one place and starts with nothing.
func valueOf[T string | bool](s Settings, name string, in place) (is T) {
	values, _ := s.readPlace(in, declared)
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

// ignoreLocal keeps the files of this computer out of git. A file that is there already
// is the user's.
func (s Settings) ignoreLocal() error {
	path := ignoreFile.OnDisk(s.dir)
	if _, err := os.Stat(string(path)); err == nil {
		return nil
	}
	return path.Replace([]byte(ignoreLocals))
}
