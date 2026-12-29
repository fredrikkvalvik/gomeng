package ui_test

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/project"
)

// These tests are about new games and releases. What Go does for them is tested in the package
// project.

func TestExport(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Speed", func(speed *editortest.Field) { speed.Fill("7") })
		})
		e.Outside.GoFails = "scenes/main.toml: Hero, Sprite: assets/hero.png is not there"
		e.Command("Export…")
		assert.False(t, e.Sees("Show Folder"), "it asks about the edits first")
		e.Click("Save")
		e.Dialog("Export", func(export *editortest.Scope) {
			assert.True(t, export.Sees("assets/hero.png is not there"))
			assert.True(t, export.IsDisabled("Show Folder"))
			e.Press("escape")
		})
		assert.False(t, e.Sees("Show Folder"))

		e.Outside.GoFails = ""
		e.Command("Export…")
		folder := filepath.Join(e.Dir, project.Dir)
		e.Dialog("Export", func(export *editortest.Scope) {
			assert.True(t, export.Sees("The releases are in "+folder))
			export.Click("Show Folder")
			e.Press("escape")
		})
		assert.Equal(t, []string{folder}, e.Outside.Shown)
		assert.Contains(t, e.Read("build/scenes/main.toml"), "Speed = 7.0", "it has what was saved")
	})
}

func TestExportWithoutAProject(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		e.Command("Export…")
		assert.True(t, e.Sees("open a project first"))
	})
}

func TestNewProject(t *testing.T) {
	editortest.Run(t, nil, func(t *testing.T, e *editortest.Editor) {
		place := t.TempDir()
		e.Outside.Folder, e.Outside.GoFails = place, "no internet"
		e.Click("New Project…")
		e.Dialog("New project", func(dialog *editortest.Scope) {
			dialog.Click("Choose…")
			dialog.Fill("Name", "My Game")
			assert.True(t, dialog.Sees("Folder: "+filepath.Join(place, "my-game")))
			dialog.Click("Create")
			assert.True(t, dialog.Sees("no internet"))
			e.Outside.GoFails = ""
			dialog.Click("Create")
		})
		assert.False(t, e.Sees("no internet"))
		assert.Equal(t, filepath.Join(place, "my-game"), e.Dir)
		assert.True(t, e.Game.IsWatched())
	})
}
