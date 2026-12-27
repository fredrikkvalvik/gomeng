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

// sceneDocument is a scene with its file.
type sceneDocument struct {
	*scene.Scene
	file
}

// sceneEdit is an edit to a scene.
type sceneEdit struct {
	doc  *sceneDocument
	edit scene.Edit
}

func (e sceneEdit) document() document { return e.doc }

func (e sceneEdit) apply() (undo documentEdit, err error) {
	back, err := e.doc.Apply(e.edit)
	return sceneEdit{e.doc, back}, err
}

func openScene(path string) (*sceneDocument, error) {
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
	return &sceneDocument{Scene: loaded, file: file{path: path, disk: data, saved: saved}}, nil
}

// use replaces the editor's scene. Call it with mu held.
func (s *Session) use(opened *sceneDocument) {
	s.forgetEdits(s.scene)
	s.scene, s.changes, s.live = opened, nil, nil
	s.problems.edit = ""
}

// Save writes the scene to its file. If something else has changed the file, it
// returns ErrChangedOnDisk, unless replace is set.
func (s *Session) Save(replace bool) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errors.New("there is no scene to save yet")
			return
		}
		disk, readErr := os.ReadFile(s.scene.path)
		if !replace && readErr == nil && !bytes.Equal(disk, s.scene.disk) {
			err = ErrChangedOnDisk
			return
		}
		var data []byte
		if data, err = s.scene.Encode(); err != nil {
			return
		}
		if err = os.WriteFile(s.scene.path, data, 0o644); err != nil {
			err = fmt.Errorf("save scene: %w", err)
			return
		}
		s.scene.disk, s.scene.saved, s.scene.unsaved = data, data, false
		s.scene.problem = ""
	})
	return err
}

// Revert goes back to the scene as it is on disk, and forgets all edits since.
func (s *Session) Revert() (err error) {
	s.update(func() {
		if s.scene == nil {
			return
		}
		var opened *sceneDocument
		if opened, err = openScene(s.scene.path); err == nil {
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
	disk, err := os.ReadFile(s.scene.path)
	// Programs may replace a file by removing it first, so a missing one is no
	// news.
	return err == nil && (s.scene.problem != "" || !bytes.Equal(disk, s.scene.disk))
}

// compareWithDisk takes over a changed scene file, or says why not. Call it
// with mu held.
func (s *Session) compareWithDisk() {
	disk, err := os.ReadFile(s.scene.path)
	if err != nil {
		return
	}
	if bytes.Equal(disk, s.scene.disk) {
		s.scene.problem = ""
		return
	}
	if s.scene.unsaved {
		s.scene.problem = fmt.Sprintf("%s has changed on disk, and you have unsaved edits. Save to choose which to keep.", filepath.Base(s.scene.path))
		return
	}
	opened, err := openScene(s.scene.path)
	if err != nil {
		s.scene.problem = err.Error()
		return
	}
	s.use(opened)
	s.loadScene()
}
