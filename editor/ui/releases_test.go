package ui_test

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/project"
)

// These tests are about new games, releases and the builds of games. What Go does for them is
// tested in the package project.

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
		folder := project.Dir.OnDisk(e.Dir)
		e.Dialog("Export", func(export *editortest.Scope) {
			assert.True(t, export.Sees("The releases are in "+string(folder)))
			export.Click("Show Folder")
			e.Press("escape")
		})
		assert.Equal(t, []paths.OnDisk{folder}, e.Outside.Shown)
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
		place := paths.OnDisk(t.TempDir())
		e.Outside.Folder, e.Outside.GoFails = place, "no internet"
		e.Click("New Project…")
		e.Dialog("New project", func(dialog *editortest.Scope) {
			dialog.Click("Choose…")
			dialog.Fill("Name", "My Game")
			assert.True(t, dialog.Sees("Folder: "+string(place.Join("my-game"))))
			dialog.Click("Create")
			assert.True(t, dialog.Sees("no internet"))
			e.Outside.GoFails = ""
			dialog.Click("Create")
		})
		assert.False(t, e.Sees("no internet"))
		assert.Equal(t, place.Join("my-game"), e.Dir)
		assert.True(t, e.Game.IsWatched())
		e.Click("Log")
		e.Panel("Log", func(log *editortest.Scope) { assert.True(t, log.Sees(editortest.NewGameNote)) })
	})
}

func TestClearTheBuildCache(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		put := func(build string, size int) string {
			path := filepath.Join(string(e.Outside.Cache), "builds", build, "game-1")
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, make([]byte, size), 0o644))
			return path
		}
		const nobody = math.MaxInt32 // too large for a process
		left, mine := put(fmt.Sprintf("%d-1", nobody), 2_400_000), put(fmt.Sprintf("%d-1", os.Getpid()), 5)
		clear := func(answer string) {
			t.Helper()
			e.Command("Settings…")
			e.Dialog("Settings", func(settings *editortest.Scope) {
				settings.Fill("Command that opens scripts", "ed {file}")
				settings.Click("Clear Build Cache…")
			})
			e.Dialog("Clear the build cache?", func(question *editortest.Scope) {
				assert.True(t, question.Sees("2.4 MB"))
				question.Click(answer)
			})
			e.Command("Settings…")
			e.Dialog("Settings", func(settings *editortest.Scope) {
				assert.Equal(t, "ed {file}", settings.Value("Command that opens scripts"), "it is not lost")
				settings.Click("Cancel")
			})
		}
		clear("Cancel")
		assert.FileExists(t, left)
		clear("Clear")
		assert.NoFileExists(t, left)
		assert.FileExists(t, mine, "this editor still runs")
		assert.True(t, e.Game.IsWatched())
		e.Click("Log")
		e.Panel("Log", func(log *editortest.Scope) { assert.True(t, log.Sees("Cleared 2.4 MB from the build cache")) })
	})
}
