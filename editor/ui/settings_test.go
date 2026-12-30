package ui

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

func TestTheUsersOwnSettingsCountInEveryGame(t *testing.T) {
	folders := session.Folders{Settings: t.TempDir(), State: t.TempDir()}
	m := NewWindow(Outside{Folders: folders}).m
	assert.Equal(t, session.StartLayout, m.panels.first, "gomeng config shows these")
	m.loadSettings(t.TempDir())
	assert.Equal(t, session.StartLayout, m.panels.layout.Get())

	require.NoError(t, os.WriteFile(folders.ConfigFile(), []byte("[panels.left]\nsize = 25\n[snapping]\nstep = 8\n"), 0o644))
	m.loadSettings(t.TempDir())
	assert.Equal(t, 25., m.panels.layout.Get().Left.Size)
	assert.Equal(t, 8., m.snapping.step.size.Get())
}
