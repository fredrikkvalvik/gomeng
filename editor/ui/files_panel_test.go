package ui_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

// These tests are about the panel Files, and about what is dropped in a scene.

func TestTheFilesPanel(t *testing.T) {
	project := quarry.With("data/sheets.toml", animated["data/sheets.toml"]).With("assets/sounds/click.wav", "RIFF").With("assets/box.png", editortest.Image(8, 8))
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Choose("Kind of file", "Sheets")
			assert.True(t, files.Sees("hero"))
			assert.False(t, files.Sees("box.png"))
			files.Choose("Kind of file", "Templates")
			assert.True(t, files.Sees("rock"))
			assert.False(t, files.Sees("hero"))
			files.Choose("Kind of file", "Sounds")
			files.Click("sounds")
			files.Click("Play or stop click.wav")
			assert.Equal(t, []paths.OnDisk{e.Dir.Join("assets/sounds/click.wav")}, e.Outside.Played)
			files.Click("Go to the folder above")
			assert.True(t, files.Sees("sounds"))
			files.Click("Hide this panel")
		})
		assert.False(t, e.Sees("Kind of file"))
		e.Click("Bottom panel")
		assert.True(t, e.Sees("Kind of file"))
	})
}

func TestEnterPicksTheFirstFileFound(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Image", func(image *editortest.Field) {
				image.Click()
				e.Dialog("Choose Image", func(choose *editortest.Scope) {
					choose.Click("Search for a file")
					e.Type("gre")
					e.Press("enter")
				})
				assert.Equal(t, "assets/rocks/grey.png", image.InGame())
			})
		})
	})
}

func TestDropASheet(t *testing.T) {
	editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Choose("Kind of file", "Sheets")
			files.Drag("foe", editortest.At(400, 300))
		})
		e.Entity("foe", func(foe *editortest.Entity) {
			assert.True(t, foe.IsSelected())
			assert.InDelta(t, 400, foe.Place().X, 1)
			foe.Field("Sheet", func(sheet *editortest.Field) { assert.Equal(t, "foe", sheet.InGame()) })
		})
	})
}

func TestDropIn3D(t *testing.T) {
	editortest.Run(t, valley.With("assets/tree.glb", "glTF").With("assets/box.png", editortest.Image(8, 8)), func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Drag("tree.glb", editortest.InWorld(3, 0, -2))
			files.Drag("box.png", editortest.InWorld(-2, 0, 1))
		})
		e.Entity("tree", func(tree *editortest.Entity) {
			assert.InDelta(t, 0, tree.Place3D().Sub(api.Vec3{X: 3, Z: -2}).Length(), 0.1)
			tree.Field("File", func(file *editortest.Field) { assert.Equal(t, "assets/tree.glb", file.InGame()) })
		})
		e.Entity("box", func(box *editortest.Entity) {
			assert.InDelta(t, 0, box.Place3D().Sub(api.Vec3{X: -2, Z: 1}).Length(), 0.1, "it is in the world, because that is what the user sees")
		})
	})
}

func TestWhatCannotBeDropped(t *testing.T) {
	project := yard.With("assets/tree.glb", "glTF").With("assets/click.wav", "RIFF").
		With("templates/ball.toml", valley["scenes/main.toml"])
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		before := e.Game.Entities()
		e.Panel("Files", func(files *editortest.Scope) {
			files.Drag("tree.glb", editortest.At(400, 300))
			assert.True(t, e.Sees("tree.glb is 3D"))
			files.Drag("click.wav", editortest.At(400, 300))
			assert.True(t, e.Sees("click.wav has nothing to see"))
			files.Choose("Kind of file", "Templates")
			files.Drag("ball", editortest.At(400, 300))
			assert.True(t, e.Sees("ball is 3D"))
		})
		assert.Equal(t, before, e.Game.Entities())
	})
}

func TestPlaceATemplate(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		e.Panel("Files", func(files *editortest.Scope) {
			files.Choose("Kind of file", "Templates")
			files.Drag("rock", editortest.At(400, 300))
			assert.Len(t, e.Game.Entities(), 4)
			files.Click("rock")
			e.Wait(time.Second)
			assert.Len(t, e.Game.Entities(), 4, "one click does nothing")
			files.DoubleClick("rock")
			assert.Len(t, e.Game.Entities(), 5)
		})
		e.Entities(editortest.Named("Rock"), func(rocks []*editortest.Entity) {
			assert.InDelta(t, 400, rocks[3].Place().X, 1)
			assert.InDelta(t, 300, rocks[3].Place().Y, 1)
		})
	})
}

func TestANewEntityIsInTheMiddleOfTheView(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Swipe(editortest.At(300, 200), 100, 40)
		middle := e.Game.Look().Middle
		e.Press("cmd+n")
		e.Entity("Entity", func(entity *editortest.Entity) {
			assert.InDelta(t, middle.X, entity.Place().X, 1)
			assert.InDelta(t, middle.Y, entity.Place().Y, 1)
		})
	})
}

func TestANewEntityIsOnTheGround(t *testing.T) {
	editortest.Run(t, valley, func(t *testing.T, e *editortest.Editor) {
		e.Press("cmd+n")
		e.Entity("Entity", func(entity *editortest.Entity) {
			assert.InDelta(t, 0, entity.Place3D().Y, 0.01, "on the ground")
			eye := e.Game.Eye()
			way := entity.Place3D().Sub(eye.Place().Origin()).Unit()
			assert.InDelta(t, 1, way.Dot(eye.Middle.Sub(eye.Place().Origin()).Unit()), 0.001, "where the user looks")
		})
	})
}

func TestValuesOfAnInstance(t *testing.T) {
	editortest.Run(t, quarry, func(t *testing.T, e *editortest.Editor) {
		e.Entities(editortest.Named("Rock"), func(rocks []*editortest.Entity) {
			rocks[0].Select()
			const follow = "Follow the template for "
			assert.False(t, e.Sees(follow))
			assert.False(t, e.Sees("Add component"), "the template decides which there are")
			assert.False(t, e.Sees("Remove Walker"))

			e.Fill("Layer", "2")
			rocks[0].Field("Speed", func(speed *editortest.Field) {
				speed.Fill("5")
				e.Click(follow + "Speed")
				assert.Equal(t, 2.0, speed.InGame())
			})
			assert.True(t, e.Sees(follow+"Layer"))
			e.Click("Reset all: follow the template in everything but the place")
			assert.Zero(t, rocks[0].Transform().Layer)
			assert.Equal(t, api.Vec2{X: 100, Y: 100}, rocks[0].Place())
			assert.False(t, e.Sees(follow))

			e.Click("Unlink: make ordinary entities of it")
			assert.True(t, e.Sees("Add component"))
			rocks[1].Select()
			e.Click("Open the template")
			assert.Len(t, e.Game.Entities(), 1)
		})
	})
}

func TestAnInstanceOfNothing(t *testing.T) {
	editortest.Run(t, quarry.Without("templates/rock.toml"), func(t *testing.T, e *editortest.Editor) {
		e.Entities(editortest.Named("rock"), func(rocks []*editortest.Entity) { rocks[0].Select() })
		assert.True(t, e.Sees("there is no template rock"))
	})
}

func TestDropCloseToTheHorizon(t *testing.T) {
	editortest.Run(t, valley.With("assets/box.png", editortest.Image(8, 8)), func(t *testing.T, e *editortest.Editor) {
		from := editortest.Point("Scene", 300, 100)
		e.Drag(from, editortest.Beside(from, 0, -20), "alt")
		for _, y := range []float64{2, 70, 120} { // in the sky, hundreds of metres away, and near
			e.Drag("box.png", editortest.Point("Scene", 300, y))
			e.Entity("box", func(box *editortest.Entity) {
				middle := e.Game.Eye().Middle
				away := box.Place3D().Sub(api.Vec3{X: middle.X, Z: middle.Z}).Length()
				if y < 100 {
					assert.InDelta(t, 0, away, 0.01, "in the middle, and not out of sight: %v", y)
				} else {
					assert.Greater(t, away, 20.)
				}
			})
			e.Press("cmd+z")
		}
	})
}

func TestAMissingFileIsMarked(t *testing.T) {
	project := modelled.With("assets/rock.glb", "glTF")
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Statue", func(statue *editortest.Entity) {
			statue.Select()
			const missing = "There is no such model"
			assert.False(t, e.Sees(missing), "none is chosen")
			statue.Field("File", func(file *editortest.Field) {
				file.Choose("rock.glb")
				assert.False(t, e.Sees(missing))
				e.Remove("assets/rock.glb")
				assert.True(t, e.Sees(missing))
				e.Write("assets/rock.glb", "glTF")
				assert.False(t, e.Sees(missing))
			})
		})
	})
}

func TestTheAnimationsOfAModel(t *testing.T) {
	project := modelled.With("assets/whale.gltf", modelWith("swim"))
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Statue", func(statue *editortest.Entity) {
			statue.Select()
			const missing = "There is no such model animation"
			statue.Field("Animation", func(animation *editortest.Field) {
				animation.Choose("whale.gltf:swim")
				assert.Equal(t, "assets/whale.gltf:swim", animation.InGame())
				assert.False(t, e.Sees(missing))
				e.Write("assets/whale.gltf", modelWith("dive", "sing"))
				assert.True(t, e.Sees(missing), "it has another name in the file now")
				animation.Choose("whale.gltf:sing")
				assert.False(t, e.Sees(missing))
				e.Press("cmd+z")
				assert.Equal(t, "whale.gltf:swim", animation.Value())
				e.Remove("assets/whale.gltf")
				assert.True(t, e.Sees(missing))
			})
		})
	})
}

func TestChooseAScene(t *testing.T) {
	project := deck.With("data/cards.toml", "format = 1\n\n[[entry]]\nkey = \"wall\"\nleads = \"attic\"\n")
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry("wall", func(wall *editortest.Entry) {
				wall.Field("Leads", func(leads *editortest.Field) {
					const missing = "There is no such scene"
					assert.True(t, e.Sees(missing), "attic is not a scene")
					e.Write("scenes/attic.toml", "format = 1\n")
					assert.False(t, e.Sees(missing))
					leads.Choose("main")
					assert.Equal(t, "main", leads.InGame())
					assert.False(t, e.Sees(missing))
				})
			})
		})
	})
}
