package ui_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

func TestGiveAnActionAKey(t *testing.T) {
	project := yard.With("data/actions.toml", "format = 1\n\n[[entry]]\nkey = \"jump\"\ninputs = [\"Space\"]\n")
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Table("actions", func(actions *editortest.Table) {
			actions.Entry("jump", func(jump *editortest.Entry) {
				jump.Select()
				e.Panel("Inspector", func(form *editortest.Scope) {
					assert.Equal(t, "Space", form.Value("Inputs"))
					form.Fill("Inputs", "Space, J")
					e.Press("cmd+s")
					assert.Contains(t, e.Read("data/actions.toml"), `inputs = ["Space", "J"]`)
					form.Fill("Inputs", "space")
					assert.Equal(t, "Space, J", form.Value("Inputs"), "there is no such key")
				})
			})
		})
	})
}
