package engine

import (
	"fmt"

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
	return g.scene.Apply(edit)
}

// ScriptFields returns the fields of a running script as they are now.
func (g *game) ScriptFields(c *scene.Component) ([]api.Field, error) {
	id, ok := g.scriptIDs[c]
	if !ok {
		return nil, fmt.Errorf("the %s component has no running script", c.Type)
	}
	return g.scripts.Fields(id)
}
