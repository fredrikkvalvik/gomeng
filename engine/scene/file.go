package scene

import (
	"fmt"
	"os"
)

// Load reads a scene file. Warnings are about content that is kept but not
// used.
func Load(path string) (s *Scene, warnings []string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene: %w", err)
	}
	doc, err := decodeTOML(data)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene %s: %w", path, err)
	}
	s, warnings, err = FromDocument(doc)
	if err != nil {
		return nil, nil, fmt.Errorf("load scene %s: %w", path, err)
	}
	return s, warnings, nil
}

// Save writes a scene file.
func (s *Scene) Save(path string) error {
	doc, err := s.Document()
	if err != nil {
		return fmt.Errorf("save scene %s: %w", path, err)
	}
	if err := os.WriteFile(path, encodeTOML(doc), 0o644); err != nil {
		return fmt.Errorf("save scene: %w", err)
	}
	return nil
}
