package engine

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// These methods make game an editorlink.Game.

// Scene returns the running scene.
func (g *game) Scene() *scene.Scene { return g.scene }

// Apply makes an edit to the scene and to what was made from it: a running
// script or a loaded image. If it fails, nothing has changed.
func (g *game) Apply(edit scene.Edit) error {
	if e := g.scene.Entity(edit.Entity); e != nil && edit.Component >= 0 && edit.Component < len(e.Components) {
		c := e.Components[edit.Component]
		if id, ok := g.scriptIDs[c]; ok {
			if err := g.scripts.SetField(id, edit.Field, edit.Value); err != nil {
				return fmt.Errorf("entity %s: %w", e, err)
			}
		}
		if _, ok := c.Data.(*scene.Sprite); ok && edit.Field == "Image" && edit.Value.Kind == api.KindString {
			if err := g.images.load(edit.Value.String); err != nil {
				return fmt.Errorf("entity %s: %w", e, err)
			}
		}
	}
	_, err := g.scene.Apply(edit)
	return err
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
