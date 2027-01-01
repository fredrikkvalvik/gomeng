package settings

import "maps"

// Names say what scenes and templates are listed under in the editor, both by the name
// that the user sees. That can be one of the same kind, or else it is only a name that
// groups them. The game does not know of it.
type Names struct{ Scenes, Templates map[string]string }

// Names returns all names that the project has, also of what does not exist now: it can be
// back with another branch.
func (s Settings) Names() Names {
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

// PutUnder changes what a scene or template is listed under. Nothing takes it out.
func (s Settings) PutUnder(template bool, name, under string) error {
	settingsFiles.Lock()
	defer settingsFiles.Unlock()
	setting := scenesSetting
	if template {
		setting = templatesSetting
	}
	keys, err := load(s.file(ofGame))
	if err != nil {
		return Problem{s.file(ofGame), err.Error()}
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
