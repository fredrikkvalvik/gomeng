package scene

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// Load reads a scene from the files of a game. Warnings are about content that is kept but not
// used.
func (c *Catalogue) Load(files fs.FS, path paths.InGame) (s *Scene, warnings []string, err error) {
	data, err := fs.ReadFile(files, string(path))
	if err != nil {
		return nil, nil, fmt.Errorf("load scene: %w", err)
	}
	s, warnings, err = c.Decode(files, path, data)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene %s: %w", path, err)
	}
	return s, warnings, nil
}

// Save writes a scene file.
func (s *Scene) Save(path paths.OnDisk) error {
	data, err := s.Encode()
	if err != nil {
		return fmt.Errorf("save scene %s: %w", path, err)
	}
	if err := os.WriteFile(string(path), data, 0o644); err != nil {
		return fmt.Errorf("save scene: %w", err)
	}
	return nil
}

// Decode reads a scene from the contents of a scene file. The templates that are placed in
// it come from the files of the game, where path is that of the scene.
func (c *Catalogue) Decode(files fs.FS, path paths.InGame, data []byte) (s *Scene, warnings []string, err error) {
	return filler{types: c, files: files, open: []paths.InGame{path}}.decode(data)
}

func (f filler) decode(data []byte) (s *Scene, warnings []string, err error) {
	doc, err := decodeTOML(data)
	if err != nil {
		return nil, nil, err
	}
	warnings = f.fill(&doc)
	s, unused, err := f.types.FromDocument(doc)
	return s, append(warnings, unused...), err
}

// Encode returns the contents of a scene file. The same scene always gives the
// same bytes.
func (s *Scene) Encode() ([]byte, error) {
	doc, err := s.Document()
	if err != nil {
		return nil, err
	}
	return encodeTOML(doc), nil
}
