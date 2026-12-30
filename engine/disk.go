package engine

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// disk keeps what must be there the next time the game starts, in one file for each name. It
// does not know what is in them.
type disk struct {
	dir    string            // empty if the game has no ID
	forget bool              // nothing is written: it all stays until the game ends
	known  map[string][]byte // what was read or written already
}

var errNoID = errors.New("the game has no ID in its settings, so there is no place to save")

// newDisk finds the directory of the game with an ID.
func newDisk(id string) (*disk, error) {
	if id == "" {
		return diskIn(""), nil
	}
	if err := data.CheckName(id); err != nil {
		return nil, fmt.Errorf("the ID of the game: %w", err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find a place to save: %w", err)
	}
	return diskIn(filepath.Join(config, id)), nil
}

func diskIn(dir string) *disk { return &disk{dir: dir, known: map[string][]byte{}} }

// noDisk is for a game that must not leave anything behind.
func noDisk() *disk { return &disk{forget: true, known: map[string][]byte{}} }

// path returns the file for a name, which is a folder and a name in it.
func (d *disk) path(name string) (string, error) {
	folder, file, _ := strings.Cut(name, "/")
	if err := errors.Join(data.CheckName(folder), data.CheckName(file)); err != nil {
		return "", fmt.Errorf("the name %q must be a folder, a slash and a file: %w", name, err)
	}
	if d.dir == "" && !d.forget {
		return "", errNoID
	}
	return filepath.Join(d.dir, folder, file), nil
}

// write puts content in a file. The old file stays whole until the new one is.
func (d *disk) write(name string, content []byte) (err error) {
	path, err := d.path(name)
	if err != nil {
		return err
	}
	if old, ok := d.known[name]; ok && bytes.Equal(old, content) {
		return nil
	}
	if !d.forget {
		if err := replaceFile(path, content); err != nil {
			return err
		}
	}
	d.known[name] = bytes.Clone(content)
	return nil
}

func replaceFile(path string, content []byte) (err error) {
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
	_, err = file.Write(content)
	if err := errors.Join(err, file.Sync(), file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

// read returns what a file has. If there is none, the error is fs.ErrNotExist.
func (d *disk) read(name string) ([]byte, error) {
	path, err := d.path(name)
	if err != nil {
		return nil, err
	}
	content, ok := d.known[name]
	if !ok {
		if d.forget {
			return nil, fs.ErrNotExist
		}
		if content, err = os.ReadFile(path); err != nil {
			return nil, err
		}
		d.known[name] = content
	}
	return bytes.Clone(content), nil
}

func (d *disk) delete(name string) error {
	path, err := d.path(name)
	if err != nil {
		return err
	}
	delete(d.known, name)
	if d.forget {
		return nil
	}
	if err := os.Remove(path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// diskPart is the disk as packages see it.
type diskPart struct{ game *game }

func (p diskPart) Write(name string, content []byte) bool {
	return p.worked("written", name, p.game.disk.write(name, content))
}

func (p diskPart) Read(name string) ([]byte, bool) {
	content, err := p.game.disk.read(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNoID) {
		return nil, false // without an ID, nothing can be there
	}
	return content, p.worked("read", name, err)
}

func (p diskPart) Delete(name string) bool {
	return p.worked("deleted", name, p.game.disk.delete(name))
}

// worked logs what went wrong, once, or a script that tries again all the time would fill the
// log.
func (p diskPart) worked(done, name string, err error) bool {
	if err == nil {
		return true
	}
	if problem := fmt.Sprintf("%s not %s: %v", name, done, err); !p.game.warned[problem] {
		p.game.warned[problem] = true
		p.game.logger().Error("file of the player not "+done, "name", name, "error", err)
	}
	return false
}
