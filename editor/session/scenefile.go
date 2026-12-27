package session

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// fileInterval is how often the session looks if the scene file has changed.
const fileInterval = 250 * time.Millisecond

// ErrChangedOnDisk means that saving would replace changes that something else
// made to the scene file.
var ErrChangedOnDisk = errors.New("the scene file has changed on disk")

// sceneFile is where the scene is stored.
type sceneFile struct {
	path string
	disk []byte // the contents as last read or written
	// saved is the scene of that time, encoded. It differs from disk if someone
	// wrote the file by hand.
	saved []byte
}

// openedScene is a scene fresh from its file.
type openedScene struct {
	scene *scene.Scene
	file  sceneFile
}

func openScene(path string) (*openedScene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("open scene: %w", err)
	}
	loaded, _, err := scene.Decode(data) // the game logs the warnings
	if err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	saved, err := loaded.Encode()
	if err != nil {
		return nil, fmt.Errorf("open scene %s: %w", path, err)
	}
	return &openedScene{scene: loaded, file: sceneFile{path: path, disk: data, saved: saved}}, nil
}

// use replaces the editor's scene. The history was about the old one, so it
// ends. Call it with mu held.
func (s *Session) use(opened *openedScene) {
	s.scene, s.file, s.unsaved = opened.scene, opened.file, false
	s.past, s.future, s.changes, s.live = nil, nil, nil, nil
	s.problems.edit, s.problems.file = "", ""
}

// compareWithFile finds out if there are unsaved edits. Call it with mu held
// after every edit.
func (s *Session) compareWithFile() {
	now, err := s.scene.Encode()
	s.unsaved = err != nil || !bytes.Equal(now, s.file.saved)
}

// Save writes the scene to its file. If something else has changed the file, it
// returns ErrChangedOnDisk, unless replace is set.
func (s *Session) Save(replace bool) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errors.New("there is no scene to save yet")
			return
		}
		disk, readErr := os.ReadFile(s.file.path)
		if !replace && readErr == nil && !bytes.Equal(disk, s.file.disk) {
			err = ErrChangedOnDisk
			return
		}
		var data []byte
		if data, err = s.scene.Encode(); err != nil {
			return
		}
		if err = os.WriteFile(s.file.path, data, 0o644); err != nil {
			err = fmt.Errorf("save scene: %w", err)
			return
		}
		s.file.disk, s.file.saved, s.unsaved = data, data, false
		s.problems.file = ""
	})
	return err
}

// Revert goes back to the scene as it is on disk, and forgets all edits since.
func (s *Session) Revert() (err error) {
	s.update(func() {
		if s.scene == nil {
			return
		}
		var opened *openedScene
		if opened, err = openScene(s.file.path); err == nil {
			s.use(opened)
			s.loadScene()
		}
	})
	return err
}

// followFile keeps an eye on the scene file until ctx ends.
func (s *Session) followFile(ctx context.Context) {
	ticker := time.NewTicker(fileInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if s.fileNeedsAttention() {
				s.update(s.compareWithDisk)
			}
			s.followScenes()
			s.followData()
		}
	}
}

func (s *Session) fileNeedsAttention() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.scene == nil {
		return false
	}
	disk, err := os.ReadFile(s.file.path)
	// Programs may replace a file by removing it first, so a missing one is no
	// news.
	return err == nil && (s.problems.file != "" || !bytes.Equal(disk, s.file.disk))
}

// compareWithDisk takes over a changed scene file, or says why not. Call it
// with mu held.
func (s *Session) compareWithDisk() {
	disk, err := os.ReadFile(s.file.path)
	if err != nil {
		return
	}
	if bytes.Equal(disk, s.file.disk) {
		s.problems.file = ""
		return
	}
	if s.unsaved {
		s.problems.file = fmt.Sprintf("%s has changed on disk, and you have unsaved edits. Save to choose which to keep.", filepath.Base(s.file.path))
		return
	}
	opened, err := openScene(s.file.path)
	if err != nil {
		s.problems.file = err.Error()
		return
	}
	s.use(opened)
	s.loadScene()
}
