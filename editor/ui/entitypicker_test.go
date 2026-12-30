package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// leads opens the field Leads of the Herald of heralded.
func leads(t *testing.T, project editortest.Project, test func(e *editortest.Editor, herald *editortest.Entity, leads *editortest.Field)) {
	t.Helper()
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Entity("Herald", func(herald *editortest.Entity) {
			herald.Field("Leads", func(field *editortest.Field) { test(e, herald, field) })
		})
	})
}

func TestChooseAnEntity(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, herald *editortest.Entity, leads *editortest.Field) {
		assert.Equal(t, "None", leads.Value())
		leads.Choose("Child")
		assert.Equal(t, "child", leads.InGame())
		assert.Equal(t, "Child", leads.Value())

		leads.Click()
		e.Dialog("Choose Leads", func(all *editortest.Scope) {
			assert.True(t, all.Sees("Moss"), "a part of a placed template can be chosen too")
			assert.Equal(t, "Search for an entity", e.Focus())
			e.Type("mos")
			assert.True(t, all.Sees("Rock"), "that is where it is")
			assert.False(t, all.Sees("Square"))
			e.Press("enter")
		})
		assert.Equal(t, "rock1.moss", leads.InGame())
		e.Press("cmd+z")
		assert.Equal(t, "child", leads.InGame())
		e.Press("cmd+s")
		assert.Contains(t, e.Read("scenes/main.toml"), `Leads = { entity = "child" }`)

		leads.Choose("None")
		assert.Equal(t, "None", leads.Value())
	})
}

func TestARenamedEntityIsStillChosen(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, herald *editortest.Entity, leads *editortest.Field) {
		leads.Choose("Square")
		e.Entity("Square", func(square *editortest.Entity) {
			square.Field("Name", func(name *editortest.Field) { name.Fill("Box") })
		})
		herald.Select()
		assert.Equal(t, "Box", leads.Value())
		assert.Equal(t, "square", leads.InGame())
	})
}

func TestDragAnEntityToAField(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, herald *editortest.Entity, leads *editortest.Field) {
		e.Entity("Other", func(other *editortest.Entity) { other.DropOnField(leads) })
		assert.True(t, herald.IsSelected(), "a drag is no click")
		assert.Equal(t, "other", leads.InGame())
		e.Press("cmd+z")
		assert.Equal(t, "None", leads.Value())
	})
}

func TestGoToAnEntityAndBack(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, herald *editortest.Entity, leads *editortest.Field) {
		leads.Choose("Square")
		leads.Button("Go to")
		e.Entity("Square", func(square *editortest.Entity) {
			assert.True(t, square.IsSelected())
			square.Choose("Used by…")
			assert.True(t, e.Sees("main, Herald, Herald, Leads"))
			e.Press("enter")
		})
		assert.True(t, herald.IsSelected())
	})
}

func TestAnEntityThatIsMissing(t *testing.T) {
	project := yard.With("scenes/main.toml", yard["scenes/main.toml"]+`
[[entity]]
id = "herald"
name = "Herald"

[[entity.component]]
type = "Script"
name = "Herald"
fields = { Leads = { entity = "gone" }, Posts = [{ entity = "square" }] }
`)
	leads(t, project, func(e *editortest.Editor, _ *editortest.Entity, leads *editortest.Field) {
		assert.True(t, e.Sees("There is no such entity"))
		leads.Choose("Child")
		assert.False(t, e.Sees("There is no such entity"))

		e.Panel("Posts", func(list *editortest.Scope) {
			posts := editortest.List{Scope: list}
			assert.Equal(t, []string{"Square"}, posts.Column("Value"))
			posts.Row(1, func(first *editortest.Row) { first.Choose("Value", "Herald") })
			assert.Equal(t, []string{"Herald"}, posts.Column("Value"))
		})
	})
}
