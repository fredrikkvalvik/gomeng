package session

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestTheSceneThatWasOpenIsRemembered(t *testing.T) {
	s := &Session{settings: settings.Of(paths.Nowhere, paths.OnDisk(t.TempDir()))}
	assert.Empty(t, s.lastOpen())
	for file, kept := range map[paths.InGame]string{"scenes/caves/boss.toml": "caves/boss.toml", "templates/slime.toml": "templates/slime.toml"} {
		s.scene = &sceneDocument{path: file}
		s.keepOpen()
		assert.Equal(t, kept, sceneOpenLast.Get(s.settings))
		assert.Equal(t, file, s.lastOpen())
	}
}

func TestPuttingScenesUnderNames(t *testing.T) {
	s := newStudio(t)
	require.NoError(t, s.PutUnder(false, "boss 2", "overworld"))
	require.NoError(t, s.PutUnder(false, "boss 10", "overworld"))
	require.NoError(t, s.PutUnder(true, "goblin", "Enemies"))
	assert.Equal(t, "[scenes]\n\"boss 10\" = \"overworld\"\n\"boss 2\" = \"overworld\"\n\n[templates]\ngoblin = \"Enemies\"\n", readFile(t, s.settings.GameFile()))
	assert.Equal(t, Names{Scenes: map[string]string{"boss 2": "overworld", "boss 10": "overworld"}, Templates: map[string]string{"goblin": "Enemies"}}, s.viewer.view().Names)

	require.NoError(t, s.PutUnder(true, "goblin", ""))
	assert.NotContains(t, readFile(t, s.settings.GameFile()), "templates")

	// Another branch, for example.
	path := s.settings.GameFile()
	writeFile(t, path, "[scenes]\nboss = \"cave\"\n")
	s.waitFor(t, "the new names", func(v View) bool { return v.Names.Scenes["boss"] == "cave" })

	writeFile(t, path, "[scenes]\nboss = ")
	assert.Error(t, s.PutUnder(false, "boss", "castle"), "what the user has broken is not lost")
	assert.Equal(t, "[scenes]\nboss = ", readFile(t, s.settings.GameFile()))
}
