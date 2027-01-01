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
	return Names{Scenes: namesIn(s.table(scenesSetting, ofGame)), Templates: namesIn(s.table(templatesSetting, ofGame))}
}

func namesIn(table map[string]any) map[string]string {
	names := map[string]string{}
	for name, under := range table {
		if text := under.(string); text != "" {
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
	keys, err := load(s.file(ofGame))
	if err != nil {
		return SettingProblem{s.file(ofGame), err.Error()}
	}
	old, _ := keys[setting].(map[string]any)
	table := map[string]any{}
	maps.Copy(table, old)
	if under == "" {
		delete(table, name)
	} else {
		table[name] = under
	}
	return s.change(ofGame, setting, table)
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
	if info, err := os.Stat(string(s.settings.file(ofGame))); err == nil {
		now = nameFile{info.Size(), info.ModTime()}
	}
	if now == s.nameFile {
		return false
	}
	before := s.names
	s.nameFile, s.names = now, s.settings.names()
	return !maps.Equal(before.Scenes, s.names.Scenes) || !maps.Equal(before.Templates, s.names.Templates)
}
