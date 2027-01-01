package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// showing returns the overlays that the game shows.
func showing(e *editortest.Editor) []string {
	names, _ := e.Game.Overlays()
	return names
}

func TestChooseOverlaysInTheMenu(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		assert.True(t, e.IsDisabled("Overlays"), "none is chosen")
		e.Command("Show Overlays")
		assert.True(t, e.Sees("choose an overlay"))

		e.Command("Hidden")
		assert.Equal(t, []string{"Hidden"}, showing(e), "choosing one shows it")
		assert.Equal(t, "on", e.Value("Overlays"))
		e.Command("Walker")
		assert.Equal(t, []string{"Hidden", "Walker"}, showing(e))

		e.Click("Overlays")
		assert.Empty(t, showing(e))
		assert.Equal(t, "off", e.Value("Overlays"))
		e.Click("Overlays")
		assert.Equal(t, []string{"Hidden", "Walker"}, showing(e), "they are still chosen")

		e.Command("Hidden")
		e.Command("Walker")
		assert.Empty(t, showing(e))
		assert.True(t, e.IsDisabled("Overlays"))
	})
}

func TestHidePictures(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		hidden := func() bool { _, hidden := e.Game.Overlays(); return hidden }
		e.Command("Hide Pictures")
		assert.True(t, hidden())
		e.Click("Overlays")
		assert.False(t, hidden(), "off means that the game looks as it does for players")
		e.Click("Overlays")
		e.Command("Hide Pictures")
		assert.False(t, hidden())
	})
}

func TestTheSwitchOfAComponent(t *testing.T) {
	editortest.Run(t, afloat, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Boat", func(boat *editortest.Entity) {
			boat.Select()
			assert.False(t, e.Sees("Show Ropes"))
			e.Game.ChangeTypes(func(types *api.Types) {
				types.Overlays = append(types.Overlays, api.OverlayType{Name: "Ropes", Components: []api.ComponentName{"ui_test.Buoy"}})
			})
			assert.Equal(t, "off", e.Value("Show Ropes"))
			e.Click("Show Ropes")
			assert.Equal(t, "on", e.Value("Show Ropes"))
			assert.Equal(t, "on", e.Value("Overlays"), "or nothing would show")
			assert.Equal(t, []string{"Ropes"}, showing(e))

			e.Command("Ropes")
			assert.Equal(t, "off", e.Value("Show Ropes"), "it is the same choice")
			assert.Empty(t, showing(e))
		})
	})
}

func TestAScriptHasASwitchForItsOverlay(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Select()
			assert.False(t, e.Sees("Show Hidden"), "that is for no component")
			e.Click("Show Walker")
			assert.Equal(t, []string{"Walker"}, showing(e))
		})
	})
}

func TestFindAnOverlay(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Command("Go to Anything…")
		e.Type("hidden")
		e.Press("enter")
		assert.Equal(t, []string{"Hidden"}, showing(e))
	})
}

func TestOverlaysStayChosen(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		dir := e.Dir
		e.Command("Hidden")
		assert.Contains(t, e.Read(".gomeng/editor.local.toml"), "Hidden = true")
		e.Game.Reload("")
		assert.Equal(t, []string{"Hidden"}, showing(e), "new code")

		e.Outside.Folder = e.OtherProject(yard)
		e.Command("Open Project…")
		assert.Empty(t, showing(e), "another game has its own")
		assert.Equal(t, "off", e.Value("Overlays"))

		e.Outside.Folder = dir
		e.Command("Open Project…")
		assert.Equal(t, []string{"Hidden"}, showing(e))
		assert.Equal(t, "on", e.Value("Overlays"))
	})
}
