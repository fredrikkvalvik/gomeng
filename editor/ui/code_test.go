package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// newCoder shows an entity with the script Mover. Its header has the key a/0.
func newCoder(t *testing.T, command string) *screen {
	t.Helper()
	s := newScreen(t)
	s.r.opened = make(chan string, 9)
	s.m.code.command = func() string { return command }
	s.m.code.keep = func(now string) error { command = now; return nil }
	s.show(session.View{Phase: session.Running, SceneFile: "main.toml", Scripts: []string{"Mover"}, Selected: &protocol.EntityState{
		ID: "a", Transform: scene.NewTransform(), Components: []protocol.ComponentState{{Type: "Script", Script: "Mover"}},
	}})
	return s
}

func TestOpenAScript(t *testing.T) {
	s := newCoder(t, "ed")
	s.press("a/0/code")
	assert.Equal(t, "ed scripts/Mover.go:7", <-s.r.opened)

	folded := func() bool { return s.m.folded["Script: Mover"] }
	s.press("a/0")
	assert.True(t, folded())
	assert.Empty(t, s.r.opened, "one click folds")
	s.press("a/0")
	assert.Equal(t, "ed scripts/Mover.go:7", <-s.r.opened)
	assert.False(t, folded(), "a double click leaves it as it was")

	s.r.openFails = errors.New("no such editor")
	s.press("a/0/code")
	s.eventually("the problem", func() bool { return s.m.problem.Get() == "no such editor" })
}

func TestOpenTheCodeOfAnError(t *testing.T) {
	s := newCoder(t, "ed")
	s.m.report(errors.New("scripts/mover.go:42:14: syntax error"))
	s.frame()
	s.press("problem-code")
	assert.Equal(t, "ed scripts/mover.go:42", <-s.r.opened)
	assert.False(t, s.m.openNamed("script panic: oops"))
}

func TestAskForTheEditorFirst(t *testing.T) {
	s := newCoder(t, "")
	s.press("a/0/code")
	assert.True(t, s.m.code.open.Get())
	assert.Empty(t, s.m.code.text.Get())
	s.typeOver("settings-command", "vi")
	s.press("settings-try")
	assert.Equal(t, "vi scripts/Mover.go:7", <-s.r.opened)
	assert.Empty(t, s.m.code.command(), "trying is not saving")

	s.press("settings-save")
	assert.False(t, s.m.code.open.Get())
	assert.Equal(t, "vi", s.m.code.command())
	assert.Equal(t, "vi scripts/Mover.go:7", <-s.r.opened, "what the user wanted at first")

	s.m.showSettings()
	s.frame()
	s.r.openFails = errors.New("exit status 1")
	s.press("settings-try")
	s.eventually("the problem", func() bool { return s.m.code.problem.Get() == "exit status 1" })
	s.press("settings-cancel")
	assert.False(t, s.m.code.open.Get())
}
