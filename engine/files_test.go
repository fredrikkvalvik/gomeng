package engine

import (
	"io/fs"
	"os"
)

// anywhere has every file of the computer, by its path, so that tests can make some.
type anywhere struct{}

func (anywhere) Open(path string) (fs.File, error) { return os.Open(path) }
