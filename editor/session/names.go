package session

import (
	"maps"
	"os"
	"time"
)

// Names say what scenes and templates are listed under in the editor, both by the name
// that the user sees. That can be one of the same kind, or else it is only a name that
// groups them. The game does not know of it.
type Names struct{ Scenes, Templates map[string]string }

// The names of the settings with those. Only the file of the project has them.
const (
	scenesSetting    = "scenes"
	templatesSetting = "templates"
)

// nameFile is what the file with the names looked like when it was read.
type nameFile struct {
	size    int64
	changed time.Time
}

// names returns all names that the project has, also of what does not exist now: it can be
// back with another branch.
func (s Settings) names() Names {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	keys := s.read(true)
	return Names{Scenes: namesIn(keys[scenesSetting]), Templates: namesIn(keys[templatesSetting])}
}

func namesIn(table any) map[string]string {
	keys, _ := table.(map[string]any)
	names := map[string]string{}
	for name, under := range keys {
		if text, ok := under.(string); ok && text != "" {
			names[name] = text
		}
	}
	return names
}

// putUnder changes what a scene or template is listed under. Nothing takes it out.
func (s Settings) putUnder(template bool, name, under string) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	setting := scenesSetting
	if template {
		setting = templatesSetting
	}
	keys, err := s.load(true)
	if err != nil {
		return err
	}
	old, _ := keys[setting].(map[string]any)
	table := map[string]any{}
	maps.Copy(table, old)
	if under == "" {
		delete(table, name)
	} else {
		table[name] = under
	}
	return s.change(true, setting, table)
}

// PutUnder lists a scene or template under a name, or under nothing if that is empty.
func (s *Session) PutUnder(template bool, name, under string) error {
	if err := s.settings.putUnder(template, name, under); err != nil {
		return err
	}
	s.update(func() { s.readNames() })
	return nil
}

// readNames reads the names if their file has changed, and reports if they are others now.
// Call it with mu held.
func (s *Session) readNames() (changed bool) {
	var now nameFile
	if info, err := os.Stat(s.settings.file(true)); err == nil {
		now = nameFile{info.Size(), info.ModTime()}
	}
	if now == s.nameFile {
		return false
	}
	before := s.names
	s.nameFile, s.names = now, s.settings.names()
	return !maps.Equal(before.Scenes, s.names.Scenes) || !maps.Equal(before.Templates, s.names.Templates)
}
