package ui_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// These tests are about the form of an entry in the inspector.

// card opens deck and goes into one of its cards.
func card(t *testing.T, project editortest.Project, key string, test func(t *testing.T, e *editortest.Editor, form *editortest.Scope, card *editortest.Entry)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("cards", func(cards *editortest.Table) {
			cards.Entry(key, func(card *editortest.Entry) {
				card.Select()
				e.Panel("Inspector", func(form *editortest.Scope) { test(t, e, form, card) })
			})
		})
	})
}

func TestTheFormOfAnEntry(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		for field, want := range map[string]string{
			"Key": "shot", "Title": "Shot", "Copies": "2", "Reach": "2.5", "Rare": "on", "Does": "shoots", "Next": "wall",
			"Tags": "fast, wood", "Size X": "1", "Size Y": "2",
		} {
			assert.Equal(t, want, form.Value(field), field)
		}
		shot.List("Levels", func(levels *editortest.List) {
			assert.Equal(t, []string{"1", "2"}, levels.Column("Damage"))
			assert.Equal(t, []string{"", ""}, levels.Column("Wait"))
		})
	})
}

func TestChangeEveryKindOfField(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		form.Fill("Reach", "4")
		assert.Equal(t, 4.0, shot.InGame("Reach"))
		form.Click("Rare")
		assert.Equal(t, false, shot.InGame("Rare"))
		form.RightClick("Rare")
		e.Click("Clear")
		assert.Nil(t, shot.InGame("Rare"))
		form.Choose("Does", "blocks")
		assert.Equal(t, "blocks", shot.InGame("Does"))
		form.Choose("Next", "None")
		assert.Nil(t, shot.InGame("Next"), "it starts with nothing")
		form.Fill("Size Y", "3")
		form.Fill("Tags", "slow")
		form.Fill("Title", "")
		assert.Nil(t, shot.InGame("Title"), "without a text, the file does not have it")
		form.Fill("Key", "bow")
		assert.Equal(t, "bow", form.Value("Key"), "it stays selected")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), "key = \"bow\"")
		assert.Contains(t, e.Read("data/cards.toml"), "size = [1.0, 3.0]")
		assert.Contains(t, e.Read("data/cards.toml"), `tags = ["slow"]`)
	})
}

func TestFieldsThatTheFileDoesNotHave(t *testing.T) {
	card(t, deck, "wall", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, wall *editortest.Entry) {
		assert.Empty(t, form.Value("Copies"))
		assert.Equal(t, "1", form.Hint("Copies"))
		assert.Equal(t, "blocks", form.Value("Does"))

		form.Click("Copies")
		e.Press("enter")
		assert.Nil(t, wall.InGame("Copies"), "looking at it changes nothing")
		form.Click("Copies")
		e.Press("up")
		assert.Equal(t, 2, wall.InGame("Copies"), "it counts from what it starts with")
	})
}

func TestAReferenceInAScript(t *testing.T) {
	scene := strings.Replace(yard["scenes/main.toml"], "Speed = 2.0", `Speed = 2.0, Builds = "gone"`, 1)
	editortest.Run(t, yard.With("scenes/main.toml", scene), func(t *testing.T, e *editortest.Editor) {
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Builds", func(builds *editortest.Field) {
				assert.Equal(t, "gone", builds.Value(), "it must not look like something else")
				assert.True(t, e.Sees("There is no such entry"))
				assert.Equal(t, []string{"archer", "cannon", "wall"}, e.Choices("Builds"))
				builds.Choose("wall")
				assert.Equal(t, "wall", builds.InGame())
				assert.False(t, e.Sees("There is no such entry"))
				builds.Choose("None")
				assert.Equal(t, "", builds.InGame())
			})
		})
	})
}

func TestTheFormOfBlocks(t *testing.T) {
	project := deck.With("data/cards.toml", strings.Replace(deck["data/cards.toml"], `{ kind = "burn" }`, `{ kind = "burn" }, { kind = "melt", far = 5 }`, 1))
	card(t, project, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		shot.Field("Far", func(far *editortest.Field) { assert.Equal(t, "4", far.Value()) })
		assert.Empty(t, form.Value("Seconds"))
		assert.Equal(t, "2", form.Hint("Seconds"), "what the kind starts with")
		assert.True(t, form.Sees("The game has no such kind for this"))
		assert.True(t, form.IsDisabled("Move up burn"))
		assert.True(t, form.IsDisabled("Move down push"))
	})
}

func TestChangeBlocks(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		blocks := func() (kinds []string) {
			for _, block := range shot.InGame("Effects").(api.Value).List {
				at := slices.IndexFunc(block.Fields, func(f api.Field) bool { return f.Name == "Kind" })
				kinds = append(kinds, block.Fields[at].Value.String)
			}
			return kinds
		}
		form.Click("Move down burn")
		assert.Equal(t, []string{"push", "burn"}, blocks())
		form.Click("Move up burn")
		assert.Equal(t, []string{"burn", "push"}, blocks())
		form.Click("Duplicate push")
		assert.Equal(t, []string{"burn", "push", "push"}, blocks())
		e.Press("cmd+z")
		form.Fill("Far", "7")
		form.Click("Remove burn")
		assert.Equal(t, []string{"push"}, blocks())
		form.Choose("Add Effects", "burn")
		assert.Equal(t, []string{"push", "burn"}, blocks())
		form.Fill("Seconds", "5")
		form.Fill("Seconds", "")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), "effects = [\n  { kind = \"push\", far = 7 },\n  { kind = \"burn\" },\n]")
	})
}

func TestAReferenceInABlock(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, _ *editortest.Entry) {
		form.Choose("Into", "wall")
		form.Click("Go to Into")
		assert.Equal(t, "wall", form.Value("Key"))
		assert.Equal(t, "10", form.Value("Cost"), "it is a tower")
	})
}

// A field keeps its row while the blocks around it change, so what it does must fit the
// blocks as they are then.
func TestBlocksThatChangeOnDisk(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		e.Write("data/cards.toml", strings.Replace(deck["data/cards.toml"], `{ kind = "push", far = 4 }`, `{ kind = "push", far = 9 }, { kind = "burn", seconds = 1.0 }`, 1))
		assert.Equal(t, "9", form.Value("Far"))
		form.Fill("Far", "8")
		e.Press("cmd+s")
		assert.Contains(t, e.Read("data/cards.toml"), "effects = [\n  { kind = \"burn\" },\n  { kind = \"push\", far = 8 },\n  { kind = \"burn\", seconds = 1.0 },\n]")
	})
}

func TestAListOfReferences(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, shot *editortest.Entry) {
		shot.List("Parts", func(parts *editortest.List) {
			assert.Equal(t, []string{"archer", "cannon"}, parts.Column("Refers to"))
			assert.Equal(t, []string{"", "towers archer"}, parts.Column("Also used by"))
			assert.Equal(t, []string{"50", "120"}, parts.Column("Cost"))

			parts.Row(1, func(archer *editortest.Row) { archer.Fill("Cost", "70") })
			assert.Equal(t, []string{"70", "120"}, parts.Column("Cost"))
			e.Press("cmd+s")
			assert.Contains(t, e.Read("data/towers.toml"), "cost = 70")
			e.Press("cmd+z")
			assert.Equal(t, []string{"50", "120"}, parts.Column("Cost"), "undo stays where the user was")
		})
	})
}

func TestChangeAListOfReferences(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, form *editortest.Scope, shot *editortest.Entry) {
		shot.List("Parts", func(parts *editortest.List) {
			now := func() []string { return parts.Column("Refers to") }
			parts.Row(2, func(row *editortest.Row) {
				row.Select()
				parts.Click("Move up")
				assert.Equal(t, []string{"cannon", "archer"}, now())
				row.Choose("Refers to", "wall")
				assert.Equal(t, []string{"cannon", "wall"}, now())
			})
			parts.Row(1, func(row *editortest.Row) {
				row.Select()
				e.Press("cmd+d")
				assert.Equal(t, []string{"cannon", "cannon", "wall"}, now(), "the card itself is not duplicated")
				row.Select()
				e.Press("backspace")
				assert.Equal(t, []string{"cannon", "wall"}, now())
			})
			parts.Click("Add")
			require.Len(t, now(), 3)
			added := now()[2]
			parts.Click("Go to the selected one")
			assert.Equal(t, added, form.Value("Key"), "what is new is selected")
		})
		e.Table("towers", func(towers *editortest.Table) { assert.Len(t, towers.InGame(), 4) })
	})
}

func TestUndoTheLastRowOfAList(t *testing.T) {
	card(t, deck, "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, shot *editortest.Entry) {
		shot.List("Parts", func(parts *editortest.List) {
			parts.Row(2, func(row *editortest.Row) { row.Select() })
			e.Press("cmd+d")
			parts.Row(3, func(row *editortest.Row) { row.Select() })
			e.Press("cmd+z")
			assert.Equal(t, []string{"archer", "cannon"}, parts.Column("Refers to"))
		})
	})
}

func TestFollowWhereAnEntryIsUsed(t *testing.T) {
	scene := strings.Replace(yard["scenes/main.toml"], "Speed = 2.0", `Speed = 2.0, Builds = "wall"`, 1)
	editortest.Run(t, yard.With("scenes/main.toml", scene).With("scenes/boss.toml", scene), func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("cannon", func(cannon *editortest.Entry) { cannon.Select() })
			e.Click("towers archer, Next")
			e.Panel("Inspector", func(form *editortest.Scope) { assert.Equal(t, "archer", form.Value("Key")) })
			towers.Entry("wall", func(wall *editortest.Entry) { wall.Select() })
			e.Click("main, Square, Walker, Builds")
		})
		e.Entity("Square", func(square *editortest.Entity) { assert.True(t, square.IsSelected()) })
		e.Click("Back")
		e.Click("boss, Square, Walker, Builds")
		e.Entity("Square", func(square *editortest.Entity) { assert.True(t, square.IsSelected()) })
		e.Panel("Project", func(list *editortest.Scope) { assert.True(t, list.Sees("boss"), "it is in that scene") })
	})
}

func TestMakeAReferredEntry(t *testing.T) {
	card(t, deck, "wall", func(t *testing.T, e *editortest.Editor, _ *editortest.Scope, wall *editortest.Entry) {
		wall.Field("Next", func(next *editortest.Field) { next.Choose("New") })
		e.Table("cards", func(cards *editortest.Table) {
			assert.Len(t, cards.InGame(), 3)
			assert.Contains(t, cards.InGame(), wall.InGame("Next"))
		})
	})
}

func TestRenameToATakenKey(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Table("towers", func(towers *editortest.Table) {
			towers.Entry("cannon", func(cannon *editortest.Entry) { cannon.Rename("wall") })
			assert.False(t, e.Sees("Rename everywhere?"), "there is nothing to ask")
			assert.Equal(t, []string{"archer", "cannon", "wall"}, towers.InGame())
		})
	})
}

func TestDuplicateWhatHasParts(t *testing.T) {
	for answer, want := range map[string][]string{
		"Share":    {"archer", "cannon"},
		"Copy too": {"shot-2-1", "cannon"},
		"Cancel":   nil,
	} {
		t.Run(answer, func(t *testing.T) {
			editortest.Run(t, deck, func(t *testing.T, e *editortest.Editor) {
				e.Table("cards", func(cards *editortest.Table) {
					cards.Entry("shot", func(shot *editortest.Entry) { shot.Choose("Duplicate") })
					e.Dialog("Copy what belongs to it too?", func(question *editortest.Scope) {
						assert.True(t, question.Sees("towers archer"))
						assert.Len(t, cards.InGame(), 2)
						question.Click(answer)
					})
					if want == nil {
						assert.Len(t, cards.InGame(), 2)
						return
					}
					cards.Entry("shot-2", func(twin *editortest.Entry) {
						twin.List("Parts", func(parts *editortest.List) { assert.Equal(t, want, parts.Column("Refers to")) })
					})
				})
			})
		})
	}
}
