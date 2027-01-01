// Package paths has the types for where files are, so that a path in a game cannot be taken for one
// on the computer.
package paths

import (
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
func (p InGame) OnDisk(game string) string { return filepath.Join(game, filepath.FromSlash(string(p))) }

// IsIn says if it is somewhere in a folder.
func (p InGame) IsIn(folder InGame) bool { return strings.HasPrefix(string(p), string(folder)+"/") }

// From returns the path from a folder that it is in. It is the reverse of In.
func (p InGame) From(folder InGame) InGame {
	return InGame(strings.TrimPrefix(string(p), string(folder)+"/"))
}
