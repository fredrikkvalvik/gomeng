package engine

import (
	"errors"
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// These methods make game an editorlink.Game.

// ScenePath is where the scene file is that the game starts with.
func (g *game) ScenePath() string { return g.scenePath }

// Scene returns the running scene.
func (g *game) Scene() *scene.Scene { return g.scene }

// Apply makes an edit to the scene and to what was made from it: running
// scripts and loaded images. If it fails, nothing has changed.
func (g *game) Apply(edit scene.Edit) error {
	if set, ok := edit.(scene.SetField); ok {
		if err := g.setScriptField(set); err != nil {
			return err
		}
	}
	undo, err := g.scene.Apply(edit)
	if err != nil {
		return err
	}
	if err := g.followScene(); err != nil {
		_, undoErr := g.scene.Apply(undo)
		return errors.Join(err, undoErr, g.followScene())
	}
	return nil
}

// setScriptField passes an edit on if it is about a running script.
func (g *game) setScriptField(edit scene.SetField) error {
	e := g.scene.Entity(edit.Entity)
	if e == nil || edit.Component < 0 || edit.Component >= len(e.Components) {
		return nil // it is not, or the scene says what is wrong
	}
	id, ok := g.scriptIDs[e.Components[edit.Component]]
	if !ok {
		return nil
	}
	if err := g.scripts.SetField(id, edit.Field, edit.Value); err != nil {
		return fmt.Errorf("entity %s: %w", e, err)
	}
	return nil
}

// followScene loads and starts what is new in the scene, and removes the
// scripts of what is gone.
func (g *game) followScene() error {
	there := map[*scene.Component]bool{}
	for _, e := range g.scene.Entities() {
		if err := g.addEntity(e, g.scriptIDs); err != nil {
			return fmt.Errorf("entity %s: %w", e, err)
		}
		for _, c := range e.Components {
			there[c] = true
		}
	}
	for c, id := range g.scriptIDs {
		if !there[c] {
			g.scripts.Remove(id)
			delete(g.scriptIDs, c)
		}
	}
	return nil
}

// Load replaces the running scene. If it fails, the old one stays.
func (g *game) Load(state scene.State) error {
	s, warnings, err := scene.FromDocument(state.Document)
	if err != nil {
		return err
	}
	logUnused(warnings)
	return g.setScene(s, state.Scripts)
}

// Save returns the running scene and its scripts, so that Load can continue
// from there.
func (g *game) Save() (state scene.State, err error) {
	if state.Document, err = g.scene.Document(); err != nil {
		return state, err
	}
	for _, e := range g.scene.Entities() {
		for i, c := range e.Components {
			id, ok := g.scriptIDs[c]
			if !ok {
				continue
			}
			if snap, started := g.scripts.Save(id); started {
				state.Scripts = append(state.Scripts, scene.ScriptState{Entity: e.ID(), Component: i, Snapshot: snap})
			}
		}
	}
	return state, nil
}

// ScriptProblem says what is wrong with the scripts now, or nothing.
func (g *game) ScriptProblem() string { return g.scripts.Problem() }

// ScriptNames returns the names of all scripts the game has.
func (g *game) ScriptNames() []string { return g.scripts.Names() }

// WindowPosition is where the game's window is on the screen.
func (g *game) WindowPosition() image.Point { return image.Pt(ebiten.WindowPosition()) }

// ScriptFields returns the fields of a running script as they are now.
func (g *game) ScriptFields(c *scene.Component) ([]api.Field, error) {
	id, ok := g.scriptIDs[c]
	if !ok {
		return nil, fmt.Errorf("the %s component has no running script", c.Type)
	}
	return g.scripts.Fields(id)
}
