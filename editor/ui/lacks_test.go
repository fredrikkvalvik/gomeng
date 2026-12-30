package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestAnEmptyFieldIsMarked(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, _ *editortest.Entity, leads *editortest.Field) {
		assert.True(t, e.Sees("It is empty"))
		leads.Choose("Child")
		assert.False(t, e.Sees("It is empty"))
		e.Press("cmd+z")
		assert.True(t, e.Sees("It is empty"))
	})
}

func TestDeleteAnEntityThatIsUsed(t *testing.T) {
	leads(t, heralded, func(e *editortest.Editor, _ *editortest.Entity, leads *editortest.Field) {
		leads.Choose("Child")
		e.Entity("Other", func(other *editortest.Entity) { other.Choose("Delete") })
		assert.True(t, e.Sees("Other cannot go, because it is used here:\nmain, Herald, Herald, Leads"))
		assert.Contains(t, e.Game.Entities(), "Child")
	})
}
