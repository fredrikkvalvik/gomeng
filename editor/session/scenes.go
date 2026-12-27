package session

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const sceneExt = ".toml"

// OpenScene edits another scene of the game, by the name of its file. The
// running game loads it, paused. Unsaved edits to the last one are lost.
func (s *Session) OpenScene(name string) (err error) {
	s.update(func() {
		if s.scene == nil {
			err = errNotStarted
			return
		}
		path := filepath.Join(s.scenesDir(), name)
		if path == s.file.path {
			return
		}
		var opened *openedScene
		if opened, err = openScene(path); err != nil {
			return
		}
		s.use(opened)
		s.playing = false
		s.send(protocol.Play{})
		s.loadScene()
		s.scenes = s.sceneNames()
	})
	return err
}

// NewScene makes an empty scene and opens it, as OpenScene does.
func (s *Session) NewScene(name string) error {
	name = strings.TrimSuffix(strings.TrimSpace(name), sceneExt)
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\:`) {
		return fmt.Errorf("%q cannot be the name of a scene", name)
	}
	s.mu.Lock()
	started, dir := s.scene != nil, s.scenesDir()
	s.mu.Unlock()
	if !started {
		return errNotStarted
	}
	data, err := scene.New().Encode()
	if err != nil {
		return err
	}
	file, err := os.OpenFile(filepath.Join(dir, name+sceneExt), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("there is a scene %s already", name)
	} else if err != nil {
		return fmt.Errorf("make a scene: %w", err)
	}
	_, err = file.Write(data)
	if err := errors.Join(err, file.Close()); err != nil {
		return fmt.Errorf("make a scene: %w", err)
	}
	return s.OpenScene(name + sceneExt)
}

// scenesDir is where the game's scenes are: next to the one it starts with.
// Call it with mu held.
func (s *Session) scenesDir() string { return filepath.Dir(s.starts) }

// sceneNames lists the files in scenesDir. Call it with mu held.
func (s *Session) sceneNames() (names []string) {
	files, err := os.ReadDir(s.scenesDir())
	if err != nil {
		return s.scenes // a moment without the directory is no news
	}
	for _, f := range files {
		if !f.IsDir() && filepath.Ext(f.Name()) == sceneExt {
			names = append(names, f.Name())
		}
	}
	return names
}

// followScenes updates the list of scenes when files come and go.
func (s *Session) followScenes() {
	s.mu.Lock()
	changed := s.scene != nil && !slices.Equal(s.sceneNames(), s.scenes)
	s.mu.Unlock()
	if changed {
		s.update(func() { s.scenes = s.sceneNames() })
	}
}
