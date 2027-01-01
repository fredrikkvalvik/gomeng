// Package paths has the types for where files are, so that a path in a game cannot be taken for one
// on the computer.
package paths

import (
	"errors"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// InGame is the path of a file or a folder in the folder of a game. It has slashes on every
// system, as fs.FS wants them, and scenes, data and messages have it like this.
type InGame string

// NoFile is the path that says that no file is meant.
const NoFile InGame = ""

// NewInGame returns the path in a text from elsewhere. Only the files of a game know if there is
// such a file.
func NewInGame(text string) InGame { return InGame(text) }

// IsSet says if it is the path of any file.
func (p InGame) IsSet() bool { return p != NoFile }

// Folder returns the folder that it is in.
func (p InGame) Folder() InGame { return InGame(path.Dir(string(p))) }

// Base returns its last part: what a file is called in its folder.
func (p InGame) Base() InGame { return InGame(path.Base(string(p))) }

// In returns the path in the game of what has this path in a folder.
func (p InGame) In(folder InGame) InGame { return InGame(path.Join(string(folder), string(p))) }

// OnDisk returns where the file is on the computer, for a game in a folder.
func (p InGame) OnDisk(game OnDisk) OnDisk { return game.Join(OnDisk(filepath.FromSlash(string(p)))) }

// IsIn says if it is somewhere in a folder.
func (p InGame) IsIn(folder InGame) bool { return strings.HasPrefix(string(p), string(folder)+"/") }

// From returns the path from a folder that it is in. It is the reverse of In.
func (p InGame) From(folder InGame) InGame {
	return InGame(strings.TrimPrefix(string(p), string(folder)+"/"))
}

// OnDisk is the path of a file or a folder on the computer, as the system writes it. It is what the
// packages os and filepath take.
type OnDisk string

const (
	// Nowhere is the path that says that no file or folder is meant.
	Nowhere OnDisk = ""
	// Here is the folder that the program runs in.
	Here OnDisk = "."
)

// NewOnDisk returns the path in a text from elsewhere, such as the system or the user. Only the
// system knows if there is something.
func NewOnDisk(text string) OnDisk { return OnDisk(text) }

// IsSet says if it is the path of anything.
func (p OnDisk) IsSet() bool { return p != Nowhere }

// Folder returns the folder that it is in.
func (p OnDisk) Folder() OnDisk { return OnDisk(filepath.Dir(string(p))) }

// Base returns its last part: what a file is called in its folder.
func (p OnDisk) Base() OnDisk { return OnDisk(filepath.Base(string(p))) }

// Join returns the path of what has the other path in this folder.
func (p OnDisk) Join(other OnDisk) OnDisk { return OnDisk(filepath.Join(string(p), string(other))) }

// From returns the path from a folder, or the same path if it is not in that one. Messages are
// shorter with it.
func (p OnDisk) From(folder OnDisk) OnDisk {
	if !folder.IsSet() {
		return p
	}
	return OnDisk(strings.TrimPrefix(string(p), string(folder)+string(filepath.Separator)))
}

// Replace writes a new file and then puts it in the place of the old one, so
// that nobody ever finds half a file.
func (p OnDisk) Replace(contents []byte) (err error) {
	mode, path := os.FileMode(0o644), string(p)
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	if old, err := os.Stat(path); err == nil {
		mode = old.Mode().Perm()
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".new-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(file.Name()))
		}
	}()
	_, err = file.Write(contents)
	if err := errors.Join(err, file.Chmod(mode), file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
