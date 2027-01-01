package engine

import (
	"io/fs"
	"os"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// packed is what Pack was given, or nil.
var packed fs.FS

// Pack gives the game its files, so that it does not need its directory. The program
// that exports games writes the call, so a game does not call it itself. It must
// come before Run.
func Pack(files fs.FS) { packed = files }

// gameFiles returns the packed files, or else the working directory.
func gameFiles() fs.FS {
	if packed != nil {
		return packed
	}
	return os.DirFS(string(paths.Here))
}
