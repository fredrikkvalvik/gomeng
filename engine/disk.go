package engine

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// disk keeps what must be there the next time the game starts, in one file for each name. It
// does not know what is in them.
type disk struct {
	dir    paths.OnDisk      // empty if the game has no PlayerFolder
	forget bool              // nothing is written: it all stays until the game ends
	known  map[string][]byte // what was read or written already
}

var (
	errNoFolder = errors.New("the game has no playerFolder in game.toml, so there is no place to save")
	errName     = errors.New("must be a folder, a slash and a file")
)

// newDisk finds the PlayerFolder with a name.
func newDisk(folder string) (*disk, error) {
	if folder == "" {
		return diskIn(paths.Nowhere), nil
	}
	if err := data.CheckName(folder); err != nil {
		return nil, fmt.Errorf("the playerFolder of the game: %w", err)
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("find a place to save: %w", err)
	}
	return diskIn(paths.NewOnDisk(config).Join(paths.NewOnDisk(folder))), nil
}

func diskIn(dir paths.OnDisk) *disk { return &disk{dir: dir, known: map[string][]byte{}} }

// noDisk is for a game that must not leave anything behind.
func noDisk() *disk { return &disk{forget: true, known: map[string][]byte{}} }

// path returns the file for a name, which is a folder and a name in it.
func (d *disk) path(name string) (paths.OnDisk, error) {
	folder, file, _ := strings.Cut(name, "/")
	if err := errors.Join(data.CheckName(folder), data.CheckName(file)); err != nil {
		return paths.Nowhere, fmt.Errorf("the name %q %w: %w", name, errName, err)
	}
	if !d.dir.IsSet() && !d.forget {
		return paths.Nowhere, errNoFolder
	}
	return d.dir.Join(paths.NewOnDisk(folder)).Join(paths.NewOnDisk(file)), nil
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

func replaceFile(path paths.OnDisk, content []byte) (err error) {
	folder := string(path.Folder())
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	file, err := os.CreateTemp(folder, ".new-*")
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
	return os.Rename(file.Name(), string(path))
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
		if content, err = os.ReadFile(string(path)); err != nil {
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
	if err := os.Remove(string(path)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// diskPart is the disk as packages see it.
type diskPart struct{ game *game }

func (p diskPart) Write(name string, content []byte) bool {
	p.game.changes()
	return p.worked("written", name, p.game.disk.write(name, content))
}

func (p diskPart) Read(name string) ([]byte, bool) {
	content, err := p.game.disk.read(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, errNoFolder) {
		return nil, false // without a PlayerFolder, nothing can be there
	}
	return content, p.worked("read", name, err)
}

func (p diskPart) Delete(name string) bool {
	p.game.changes()
	return p.worked("deleted", name, p.game.disk.delete(name))
}

// worked logs what went wrong. A wrong name is a mistake in code, so it stops the script.
func (p diskPart) worked(done, name string, err error) bool {
	if err == nil {
		return true
	}
	if errors.Is(err, errName) {
		panic(err.Error())
	}
	p.game.failOnce(name+" not "+done, err)
	return false
}
