package scene

import (
	"fmt"
	"io/fs"
	"os"
)

// Load reads a scene from the files of a game. Warnings are about content that is kept but not
// used.
func Load(files fs.FS, path string) (s *Scene, warnings []string, err error) {
	data, err := fs.ReadFile(files, path)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene: %w", err)
	}
	s, warnings, err = Decode(data)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene %s: %w", path, err)
	}
	return s, warnings, nil
}

// Save writes a scene file.
func (s *Scene) Save(path string) error {
	data, err := s.Encode()
	if err != nil {
		return fmt.Errorf("save scene %s: %w", path, err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("save scene: %w", err)
	}
	return nil
}

// Decode reads a scene from the contents of a scene file.
func Decode(data []byte) (s *Scene, warnings []string, err error) {
	doc, err := decodeTOML(data)
	if err != nil {
		return nil, nil, err
	}
	return FromDocument(doc)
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
