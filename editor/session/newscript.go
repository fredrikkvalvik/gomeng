package session

import (
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/project"
)

// awaitedScript is a new script that an entity gets as soon as the game has it.
type awaitedScript struct {
	name   api.ScriptName
	scene  paths.InGame
	entity api.EntityID
	until  time.Time
}

// scriptComesWithin is how long the game can take to load a new script. What comes later is no
// longer what the user waits for.
const scriptComesWithin = 30 * time.Second

// NewScript makes a file with a new script, and gives the script to an entity of the open
// scene once the running game has loaded it, which is one step. If the scripts do not load,
// or the user has gone to another scene by then, no entity gets it. The file stays in any
// case.
func (s *Session) NewScript(typed string, entity api.EntityID) (made project.Script, err error) {
	s.mu.Lock()
	known := slices.Clone(s.scripts)
	s.mu.Unlock()
	if made, err = project.NewScript(s.ctx, s.dir, typed, known...); err != nil || made.Note != "" {
		return made, err
	}
	s.update(func() {
		s.awaited = nil
		if s.scene == nil {
			return
		}
		awaited := &awaitedScript{made.Name, s.scene.path, entity, time.Now().Add(scriptComesWithin)}
		switch {
		case s.game == nil: // the next one has it from the start
			s.give(awaited)
		case s.problems.scripts == "": // or else the user has a mistake to correct first
			s.awaited = awaited
			s.giveAwaited()
		}
	})
	return made, nil
}

// giveAwaited is for when the game has said which scripts it has, and what is wrong with them.
// Call it with mu held.
func (s *Session) giveAwaited() {
	awaited := s.awaited
	if awaited == nil {
		return
	}
	loaded := slices.Contains(s.scripts, awaited.name)
	if s.problems.scripts == "" && !loaded {
		return // it has loaded an earlier change
	}
	s.awaited = nil
	if s.problems.scripts == "" && time.Now().Before(awaited.until) {
		s.give(awaited)
	}
}

// give adds a script to the entity it is for, if that is still in the open scene. Call it with
// mu held.
func (s *Session) give(script *awaitedScript) {
	if s.scene.path != script.scene {
		return
	}
	e := s.scene.Entity(script.entity)
	if e == nil {
		return
	}
	edit := scene.AddComponent{Entity: script.entity, Index: len(e.Components), Component: ScriptComponent(script.name)}
	if err := s.do(&step{do: []documentEdit{sceneEdit{s.scene, edit}}}); err != nil {
		s.refused = err.Error()
	}
}

// ScriptComponent returns the component with a script, by its name.
func ScriptComponent(name api.ScriptName) scene.ComponentData {
	return scene.ComponentData{Type: api.ScriptComponent, Fields: []api.Field{{Name: api.NameField, Value: api.Value{Kind: api.KindString, String: string(name)}}}}
}
