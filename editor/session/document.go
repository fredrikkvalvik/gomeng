package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// fileInterval is how often the session looks if files have changed.
const fileInterval = 250 * time.Millisecond

// ErrChangedOnDisk means that saving would replace changes that something else
// made to a file.
var ErrChangedOnDisk = errors.New("a file has changed on disk")

// document is something that the user edits and that has a file of its own: a
// scene or template, or the data of one type.
type document interface {
	// Encode returns what belongs in the file.
	Encode() ([]byte, error)
	stored() *file
}

// file is where a document is stored.
type file struct {
	game paths.OnDisk // the folder of the game that has it
	path paths.InGame
	disk []byte // the contents as last read or written; nil if there is no file
	// saved is the document of that time, encoded. It differs from disk if someone
	// wrote the file by hand.
	saved   []byte
	unsaved bool   // the document differs from saved
	problem string // the file has changed and cannot be loaded
}

func (f *file) stored() *file { return f }

func (f *file) onDisk() paths.OnDisk { return f.path.OnDisk(f.game) }

// hasChanged says if something else has changed the file. Programs may replace a
// file by removing it first, so a missing one does not count.
func (f *file) hasChanged() bool {
	disk, err := os.ReadFile(string(f.onDisk()))
	return err == nil && !bytes.Equal(disk, f.disk)
}

// conflict describes a file that has changed when its document has too.
func (f *file) conflict() string {
	return fmt.Sprintf("%s has changed on disk, and you have unsaved edits. Save to choose which to keep.", f.path.Base())
}

// compareWithFile finds out if a document has unsaved edits. Call it after every
// edit.
func compareWithFile(doc document) {
	now, err := doc.Encode()
	f := doc.stored()
	f.unsaved = err != nil || !bytes.Equal(now, f.saved)
}

// write stores a document in its file.
func write(doc document) error {
	f := doc.stored()
	contents, err := doc.Encode()
	if err == nil {
		err = replaceFile(f.onDisk(), contents)
	}
	if err != nil {
		return fmt.Errorf("save %s: %w", f.path.Base(), err)
	}
	f.disk, f.saved, f.unsaved, f.problem = contents, contents, false, ""
	return nil
}

// replaceFile writes a new file and then puts it in the place of the old one, so
// that nobody ever finds half a file.
func replaceFile(at paths.OnDisk, contents []byte) (err error) {
	mode, path := os.FileMode(0o644), string(at)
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

// documents returns everything that can be edited now. Call it with mu held.
func (s *Session) documents() (all []document) {
	for _, doc := range s.open {
		all = append(all, doc)
	}
	for _, t := range s.data.tables {
		all = append(all, t)
	}
	return all
}

func isUnsaved(doc document) bool { return doc.stored().unsaved }

// Save writes everything with unsaved edits to its file. If something else has
// changed one of the files, it returns ErrChangedOnDisk and writes none, unless
// replace is set. A data file that cannot be read is never replaced.
func (s *Session) Save(replace bool) (err error) {
	s.update(func() {
		s.compareData(false) // finds files that have become unreadable just now
		var ready []document
		for _, doc := range s.documents() {
			if !isUnsaved(doc) {
				continue
			}
			if t, ok := doc.(*table); ok && t.broken {
				err = errors.Join(err, fmt.Errorf("your edits to %s are not saved, because that would replace what is in the file", t.Name))
				continue
			}
			ready = append(ready, doc)
		}
		if !replace && slices.ContainsFunc(ready, func(doc document) bool { return doc.stored().hasChanged() }) {
			err = ErrChangedOnDisk
			return
		}
		for _, doc := range ready {
			err = errors.Join(err, write(doc))
		}
		s.closeUnused()
	})
	return err
}

// Revert loads the files that something else has changed, and forgets the edits to
// them.
func (s *Session) Revert() (err error) {
	s.update(func() {
		s.compareData(true)
		for _, doc := range slices.Clone(s.open) {
			if doc.hasChanged() {
				err = errors.Join(err, s.readAgain(doc))
			}
		}
	})
	return err
}

// followFiles keeps an eye on all files until ctx ends.
func (s *Session) followFiles(ctx context.Context) {
	ticker := time.NewTicker(fileInterval)
	defer ticker.Stop()
	files := &assets{dir: s.dir}
	s.followAssets(files)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.followScene()
			s.followScenes()
			s.followData()
			s.followAssets(files)
			s.keepOpen()
		}
	}
}
