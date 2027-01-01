package session

import (
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// Export makes releases of the game from the files on disk, and returns the folder
// they are in. It takes a few seconds, and ends early if the session is closed.
func (s *Session) Export() (folder paths.OnDisk, err error) {
	s.exports.Add(1)
	defer s.exports.Done()
	if err := s.launcher.Export(s.ctx); err != nil {
		return paths.Nowhere, err
	}
	return project.Dir.OnDisk(s.dir), nil
}
