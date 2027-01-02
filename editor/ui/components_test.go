package ui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about the dialog that chooses a component.

// told is yard with a comment for a script and a component of a package.
var told = saying(yard, `// Walker goes for a walk in the light of the moon.
type Walker struct{}

// Buoy keeps things afloat. It says so to a passing camera.
type Buoy struct{}
`)

const groupFilter = "Group of components"

// addable returns what a search finds among what the selected entity can get.
func addable(e *editortest.Editor, search string) (cards []string) {
	e.Click("Add component")
	e.Dialog("Add component", func(dialog *editortest.Scope) {
		e.Type(search)
		if !dialog.Sees("Nothing found.") {
			cards = dialog.Cards()
		}
		dialog.Click("Cancel")
	})
	return cards
}

// addingTo opens the dialog for an entity. The test has to close it.
func addingTo(t *testing.T, project editortest.Project, name string, test func(t *testing.T, e *editortest.Editor, entity *editortest.Entity, dialog *editortest.Scope)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity(name, func(entity *editortest.Entity) {
			entity.Select()
			e.Click("Add component")
			e.Dialog("Add component", func(dialog *editortest.Scope) { test(t, e, entity, dialog) })
		})
	})
}

func TestGroupsOfComponents(t *testing.T) {
	addingTo(t, yard, "Other", func(t *testing.T, e *editortest.Editor, other *editortest.Entity, dialog *editortest.Scope) {
		assert.Equal(t, []string{"2D", "Camera", "DepthSort"}, dialog.Cards()[:3])
		assert.Equal(t, []string{"All components", "2D", "3D", "Interface", "General", "particles", "ui_test", "Scripts"}, dialog.Choices(groupFilter))
		for group, want := range map[string]string{
			"2D":        "Camera DepthSort Fixed Projection Sprite Text Tilemap",
			"3D":        "Camera3D Facing Light MeshShape Model Shading Shape Surroundings Transform3D View3D",
			"Interface": "Anchor Button Menu Panel Stack Theme Window",
			"General":   "Area Realtime",
			"ui_test":   "Buoy Lid",
		} {
			dialog.Choose(groupFilter, group)
			assert.Equal(t, append([]string{group}, strings.Fields(want)...), dialog.Cards())
		}
		dialog.Choose(groupFilter, "Scripts")
		assert.Equal(t, []string{"Scripts", "Guard", "Herald", "Trail", "Walker", "New Script…"}, dialog.Cards())
		dialog.Click("Walker")
		assert.Equal(t, []string{"Sprite", "Walker"}, other.Components())
	})
}

func TestSearchForAComponent(t *testing.T) {
	addingTo(t, told, "Other", func(t *testing.T, e *editortest.Editor, other *editortest.Entity, dialog *editortest.Scope) {
		search := func(text string) []string {
			dialog.Click("Search for a component")
			e.Press("cmd+a")
			e.Type(text)
			return dialog.Cards()
		}
		assert.Equal(t, []string{"Walker", "Scripts"}, search("walk moon"), "every word, wherever it is")
		cameras := search("Camera")
		assert.Equal(t, []string{"Camera", "2D", "Camera3D", "3D"}, cameras[:4], "names come first")
		assert.Equal(t, []string{"Buoy", "ui_test"}, cameras[len(cameras)-2:], "and at last what only mentions it")
		assert.Equal(t, []string{"Buoy", "ui_test", "Lid", "ui_test"}, search("ui_test"), "a group")
		dialog.Choose(groupFilter, "Interface")
		assert.True(t, dialog.Sees("Nothing found."), "both count")
		dialog.Choose(groupFilter, "All components")
		assert.Equal(t, "Area", search("mouse")[0])
		e.Press("enter")
		assert.Equal(t, []string{"Sprite", "Area"}, other.Components())
	})
}

func TestChooseAComponentWithTheKeys(t *testing.T) {
	addingTo(t, told, "Other", func(t *testing.T, e *editortest.Editor, other *editortest.Entity, dialog *editortest.Scope) {
		const camera = "Camera makes the screen follow the entity"
		e.Press("enter")
		assert.False(t, dialog.Sees(camera), "nothing is highlighted yet")
		e.Press("down")
		assert.True(t, dialog.Sees(camera))
		assert.Equal(t, "Search for a component", e.Focus(), "to go on typing")
		e.Press("right")
		assert.True(t, dialog.Sees("DepthSort draws"))
		e.Press("left")
		e.Press("up")
		assert.True(t, dialog.Sees(camera), "it stays at the edge")

		dialog.Choose(groupFilter, "3D")
		assert.False(t, dialog.Sees(camera))
		e.Press("down")
		assert.True(t, dialog.Sees("Camera3D shows"), "the arrows work after the filter too")
		e.Press("down")
		assert.False(t, dialog.Sees("Camera3D shows") || dialog.Sees("Facing turns"), "it is in the line below, and not the next one")
		e.Press("up")
		assert.True(t, dialog.Sees("Camera3D shows"), "and back")
		dialog.Choose(groupFilter, "All components")
		for range 20 {
			e.Press("down")
		}
		assert.True(t, dialog.Sees("New Script…") || dialog.Sees("Walker"), "the last ones scroll into view")

		e.Type("buoy")
		assert.True(t, dialog.Sees("Buoy keeps things afloat"), "the first one that is found")
		e.Press("enter")
		assert.Equal(t, []string{"Sprite", "ui_test.Buoy"}, other.Components())
	})
}

func TestTheTooltipOfAComponent(t *testing.T) {
	addingTo(t, told, "Other", func(t *testing.T, e *editortest.Editor, _ *editortest.Entity, dialog *editortest.Scope) {
		assert.Contains(t, dialog.Tooltip("Sprite"), "Sprite shows an image")
		e.Type("ui_test")
		assert.Equal(t, "Buoy keeps things afloat. It says so to a passing camera.", dialog.Tooltip("ui_test.Buoy"))
		assert.Equal(t, "Buoy keeps things afloat. It says so to a passing camera.", dialog.Description("ui_test.Buoy"))
		assert.Equal(t, "ui_test.Lid", dialog.Tooltip("ui_test.Lid"), "the code does not say what it is for")
		dialog.Click("Cancel")
	})
}

func TestComponentsThatComeAndGoWhileTheUserChooses(t *testing.T) {
	addingTo(t, told, "Other", func(t *testing.T, e *editortest.Editor, other *editortest.Entity, dialog *editortest.Scope) {
		dialog.Choose(groupFilter, "Scripts")
		e.Write("scripts/bird.go", "package scripts\n\n// Bird flies.\ntype Bird struct{}\n\nfunc (b *Bird) ScriptName() string { return \"Bird\" }\n")
		e.Game.Reload("")
		assert.Equal(t, []string{"Scripts", "Bird", "Guard"}, dialog.Cards()[:3])

		e.Game.ChangeTypes(func(types *api.Types) {
			types.Components = append(slices.Clone(types.Components), api.ComponentType{Name: "wind.Sail"})
		})
		dialog.Choose(groupFilter, "wind")
		e.Press("down")
		assert.Equal(t, []string{"wind", "Sail"}, dialog.Cards())
		e.Game.Reload("")
		assert.Equal(t, "All components", dialog.Value(groupFilter), "its group is gone")
		assert.Equal(t, []string{"2D", "Camera"}, dialog.Cards()[:2])

		e.Type("flees")
		assert.True(t, dialog.Sees("Nothing found."))
		e.Write("scripts/said.go", "package scripts\n\n// Walker flees.\ntype Walker struct{}\n")
		e.Game.Reload("")
		assert.Equal(t, []string{"Walker", "Scripts"}, dialog.Cards(), "comments can change too")
		e.Press("cmd+a")
		e.Type("bird")
		dialog.Click("Bird")
		assert.Equal(t, []string{"Sprite", "Bird"}, other.Components())
	})
}

func TestTheEntityGoesWhileTheUserChooses(t *testing.T) {
	addingTo(t, yard, "Other", func(t *testing.T, e *editortest.Editor, _ *editortest.Entity, dialog *editortest.Scope) {
		before, _, _ := strings.Cut(e.Read("scenes/main.toml"), "[[entity]]\nid = \"other\"")
		e.Game.Reload("")
		assert.True(t, dialog.Sees("Cancel"), "nothing has happened to it")
		e.Write("scenes/main.toml", before)
		assert.False(t, dialog.Sees("Cancel"))
	})
}
