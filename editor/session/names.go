package session

import (
	"maps"
	"os"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

var (
	sceneUnder    = settings.NewFamily[string]("scenes.*", "What a scene is listed under", settings.ProjectOnly)
	templateUnder = settings.NewFamily[string]("templates.*", "What a template is listed under", settings.ProjectOnly)
)

// Names say what scenes and templates are listed under in the editor, both by the name
// that the user sees. That can be one of the same kind, or else it is only a name that
// groups them. The game does not know of it.
type Names struct{ Scenes, Templates map[string]string }

// namesIn returns all names that the project has, also of what does not exist now: it can be
// back with another branch.
func namesIn(s settings.Settings) Names {
	return Names{Scenes: sceneUnder.Get(s), Templates: templateUnder.Get(s)}
}

// nameFile is what the file with the names looked like when it was read.
type nameFile struct {
	size    int64
	changed time.Time
}

// PutUnder lists a scene or template under a name, or under nothing if that is empty.
func (s *Session) PutUnder(template bool, name, under string) error {
	of := sceneUnder.Of(name)
	if template {
		of = templateUnder.Of(name)
	}
	choice := of.To(under)
	if under == "" {
		choice = of.Unset()
	}
	if err := s.settings.Share(choice); err != nil {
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
	s.nameFile, s.names = now, namesIn(s.settings)
	return !maps.Equal(before.Scenes, s.names.Scenes) || !maps.Equal(before.Templates, s.names.Templates)
}
