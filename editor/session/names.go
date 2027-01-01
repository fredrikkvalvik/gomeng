package session

import (
	"maps"
	"os"
	"time"
)

// nameFile is what the file with the names looked like when it was read.
type nameFile struct {
	size    int64
	changed time.Time
}

// PutUnder lists a scene or template under a name, or under nothing if that is empty.
func (s *Session) PutUnder(template bool, name, under string) error {
	if err := s.settings.PutUnder(template, name, under); err != nil {
		return err
	}
	s.update(func() { s.readNames() })
	return nil
}

// readNames reads the names if their file has changed, and reports if they are others now.
// Call it with mu held.
func (s *Session) readNames() (changed bool) {
	var now nameFile
	if info, err := os.Stat(string(s.settings.GameFile())); err == nil {
		now = nameFile{info.Size(), info.ModTime()}
	}
	if now == s.nameFile {
		return false
	}
	before := s.names
	s.nameFile, s.names = now, s.settings.Names()
	return !maps.Equal(before.Scenes, s.names.Scenes) || !maps.Equal(before.Templates, s.names.Templates)
}
