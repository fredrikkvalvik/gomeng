package ui_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// inKit opens the kit of packed.
func inKit(t *testing.T, project editortest.Project, test func(t *testing.T, e *editortest.Editor, kit *editortest.Entry)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("kits", func(kits *editortest.Table) {
			kits.Entry("small", func(kit *editortest.Entry) { test(t, e, kit) })
		})
	})
}

func TestChooseWhatAFieldRefersTo(t *testing.T) {
	for field, c := range map[string]struct {
		all    []string // that the dialog shows at first
		choose string
		want   string // in the game
	}{
		"Tower": {[]string{"archer", "cannon", "wall"}, "cannon", "cannon"},
		"Sheet": {[]string{"hero", "foe", "box"}, "foe", "foe"},
		"Image": {[]string{"rocks", "box.png", "hero.png"}, "grey.png", "assets/rocks/grey.png"},
		"Model": {[]string{"rock.glb", "whale.gltf"}, "rock.glb", "assets/rock.glb"},
		"Swims": {[]string{"whale.gltf:swim", "whale.gltf:dive"}, "whale.gltf:dive", "assets/whale.gltf:dive"},
		"Sound": {[]string{"sounds"}, "click.wav", "assets/sounds/click.wav"},
		"Font":  {[]string{"pixel", "letters.ttf"}, "pixel", api.PixelFont.String()},
		"Rises": {[]string{"rock"}, "rock", "rock"},
		"Leads": {[]string{"boss", "main"}, "boss", "boss"},
	} {
		t.Run(field, func(t *testing.T) {
			inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
				kit.Field(field, func(f *editortest.Field) {
					before := f.Value()
					e.Panel("Inspector", func(form *editortest.Scope) { assert.ElementsMatch(t, c.all, form.Choices(field)) })
					f.Choose(c.choose)
					assert.Equal(t, c.want, f.InGame())
					assert.Equal(t, c.choose, f.Value())
					assert.False(t, e.Sees("There is no such"))

					f.Choose("None")
					assert.Equal(t, "None", f.Value())
					e.Press("cmd+z")
					assert.Equal(t, c.choose, f.Value())

					f.Pick("Clear")
					assert.Nil(t, f.InGame())
					assert.Equal(t, before, f.Value(), "it is what the field starts with")
					e.Press("cmd+z")
					assert.Equal(t, c.want, f.InGame())
				})
			})
		})
	}
}

func TestNone(t *testing.T) {
	inKit(t, packed.With("data/kits.toml", packed["data/kits.toml"]+"tower = \"wall\"\n"), func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.Field("Tower", func(tower *editortest.Field) {
			assert.Equal(t, "wall", tower.Value())
			tower.Choose("None")
			assert.Nil(t, tower.InGame())
			assert.Equal(t, "None", tower.Value())
		})
	})
}

func TestReferencesToWhatIsMissing(t *testing.T) {
	for field, says := range map[string]string{
		"Tower": "There is no such entry", "Sheet": "There is no such entry", "Rises": "There is no such template", "Leads": "There is no such scene",
		"Image": "There is no such image", "Model": "There is no such model", "Sound": "There is no such sound", "Font": "There is no such font",
	} {
		t.Run(field, func(t *testing.T) {
			project := packed.With("data/kits.toml", packed["data/kits.toml"]+strings.ToLower(field)+" = \"gone\"\n")
			inKit(t, project, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
				kit.Field(field, func(f *editortest.Field) {
					assert.Equal(t, "gone", f.Value())
					assert.True(t, e.Sees(says))
					f.Choose("None")
					assert.False(t, e.Sees(says))
				})
			})
		})
	}
}

func TestHearASoundBeforeChoosingIt(t *testing.T) {
	inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.Field("Sound", func(sound *editortest.Field) {
			sound.Click()
			e.Dialog("Choose Sound", func(choose *editortest.Scope) {
				choose.Click("sounds")
				choose.Click("Play or stop bell.ogg")
				assert.Equal(t, []paths.OnDisk{e.Dir.Join("assets/sounds/bell.ogg")}, e.Outside.Played)
				choose.Click("Cancel")
			})
			assert.Len(t, e.Outside.Played, 2)
			assert.Empty(t, e.Outside.Played[1], "it stops with the dialog")
			assert.Nil(t, sound.InGame())
		})
	})
}

func TestChooseWithTheKeyboard(t *testing.T) {
	inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.Field("Sheet", func(sheet *editortest.Field) {
			e.Panel("Inspector", func(form *editortest.Scope) { form.Click("Key") })
			for range 9 {
				if e.Press("tab"); e.Focus() == "Sheet" {
					break
				}
			}
			assert.Equal(t, "Sheet", e.Focus())
			e.Press("enter")
			assert.Equal(t, "Search for a file", e.Focus())
			e.Type("fo")
			e.Press("escape")
			assert.Nil(t, sheet.InGame())
			assert.Equal(t, "Sheet", e.Focus())
			e.Press("enter")
			e.Type("fo")
			e.Press("enter")
			assert.Equal(t, "foe", sheet.InGame())
			assert.Equal(t, "Sheet", e.Focus())
			e.Press("cmd+z")
			assert.Nil(t, sheet.InGame())
		})
	})
}

func TestChooseAReferenceInACell(t *testing.T) {
	inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.Cell("Image", func(image *editortest.Field) {
			image.Choose("grey.png")
			assert.Equal(t, "assets/rocks/grey.png", image.InGame())
			assert.Equal(t, "grey.png", image.Value())
		})
		kit.Cell("Tower", func(tower *editortest.Field) {
			assert.Empty(t, tower.Value())
			tower.Choose("cannon")
			assert.Equal(t, "cannon", tower.InGame())
			assert.Equal(t, "cannon", tower.Value())
			e.Press("cmd+z")
			assert.Nil(t, tower.InGame())

			tower.Click()
			e.Press("enter")
			e.Type("arch")
			e.Press("enter")
			assert.Equal(t, "archer", tower.InGame())
			tower.DoubleClick()
			e.Press("escape")
			assert.Equal(t, "archer", tower.InGame())

			tower.Choose("New")
		})
		e.Table("towers", func(towers *editortest.Table) {
			keys := towers.InGame()
			assert.Len(t, keys, 4)
			assert.Contains(t, keys, kit.InGame("Tower"))
		})
	})
}

func TestAListOfFiles(t *testing.T) {
	inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.List("Sounds", func(sounds *editortest.List) {
			sounds.Click("Add")
			sounds.Row(1, func(first *editortest.Row) { first.Choose("Value", "bell.ogg") })
			assert.Equal(t, []string{"bell.ogg"}, sounds.Column("Value"))
		})
		assert.Equal(t, []any{"assets/sounds/bell.ogg"}, inGame(kit, "Sounds"))
	})
}

func TestAListOfReferencesInAScript(t *testing.T) {
	project := yard.With("scenes/main.toml", yard["scenes/main.toml"]+`
[[entity]]
id = "herald"
name = "Herald"

[[entity.component]]
type = "Script"
name = "Herald"
fields = { Seeks = ["archer", "gone"] }
`)
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Herald", func(herald *editortest.Entity) {
			herald.Select()
			e.Panel("Seeks", func(list *editortest.Scope) {
				seeks := editortest.List{Scope: list}
				assert.Equal(t, []string{"archer", "gone"}, seeks.Column("Value"))
				seeks.Row(2, func(gone *editortest.Row) { gone.Choose("Value", "cannon") })
				assert.Equal(t, []string{"archer", "cannon"}, seeks.Column("Value"))
			})
		})
		e.Press("cmd+s")
		assert.Contains(t, e.Read("scenes/main.toml"), `Seeks = ["archer", "cannon"]`)
	})
}

func TestTheFilesPanelHasNoScenesOrEntries(t *testing.T) {
	editortest.Run(t, packed, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			assert.True(t, files.Sees("hero.png"))
			for _, name := range []string{"boss", "archer", "small", "pixel"} {
				files.Fill("Search for a file", name)
				assert.True(t, files.Sees("Nothing found."), name)
			}
		})
		assert.Equal(t, []string{"All files", "Images", "Models", "Sounds", "Fonts", "Sheets", "Templates"}, e.Choices("Kind of file"))
	})
}

// Files have no list of what uses them in the inspector, as they have no form.
func TestWhatUsesAFile(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		e.Click("Show the project")
		e.Panel("Project", func(list *editortest.Scope) { list.RightClick("rock") })
		e.Click("Used by…")
		assert.True(t, e.Sees("main, Rock"))
		e.Press("enter")
		assert.True(t, e.Sees("Open the template"), "the entity is selected")
	})
}

func TestGoToAScene(t *testing.T) {
	inKit(t, packed, func(t *testing.T, e *editortest.Editor, kit *editortest.Entry) {
		kit.Field("Leads", func(leads *editortest.Field) { leads.Choose("boss") })
		e.Click("Go to Leads")
		assert.Equal(t, []string{"Boss"}, e.Game.Entities())
	})
}
