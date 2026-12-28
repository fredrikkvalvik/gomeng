package session

import (
	"path/filepath"

	"github.com/fredrikkvalvik/gomeng/project"
)

// Export makes releases of the game from the files on disk, and returns the folder
// they are in. It takes a few seconds, and ends early if the session is closed.
func (s *Session) Export() (folder string, err error) {
	s.exports.Add(1)
	defer s.exports.Done()
	if _, err := project.Export(s.ctx, s.dir, project.Targets()...); err != nil {
		return "", err
	}
	return filepath.Join(s.dir, project.Dir), nil
}
