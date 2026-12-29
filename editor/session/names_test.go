package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPuttingScenesUnderNames(t *testing.T) {
	s := newStudio(t)
	require.NoError(t, s.PutUnder(false, "boss 2", "overworld"))
	require.NoError(t, s.PutUnder(false, "boss 10", "overworld"))
	require.NoError(t, s.PutUnder(true, "goblin", "Enemies"))
	assert.Equal(t, "[scenes]\n\"boss 10\" = \"overworld\"\n\"boss 2\" = \"overworld\"\n\n[templates]\ngoblin = \"Enemies\"\n", settingsFile(t, s.dir, "editor.toml"))
	assert.Equal(t, Names{Scenes: map[string]string{"boss 2": "overworld", "boss 10": "overworld"}, Templates: map[string]string{"goblin": "Enemies"}}, s.viewer.view().Names)

	require.NoError(t, s.PutUnder(true, "goblin", ""))
	assert.NotContains(t, settingsFile(t, s.dir, "editor.toml"), "templates")

	// Another branch, for example.
	path := filepath.Join(s.dir, ".gomeng", "editor.toml")
	require.NoError(t, os.WriteFile(path, []byte("[scenes]\nboss = \"cave\"\n"), 0o644))
	s.waitFor(t, "the new names", func(v View) bool { return v.Names.Scenes["boss"] == "cave" })

	require.NoError(t, os.WriteFile(path, []byte("[scenes]\nboss = "), 0o644))
	assert.Error(t, s.PutUnder(false, "boss", "castle"), "what the user has broken is not lost")
	assert.Equal(t, "[scenes]\nboss = ", settingsFile(t, s.dir, "editor.toml"))
}
