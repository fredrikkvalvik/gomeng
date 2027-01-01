package filewatch

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestCodeOf(t *testing.T) {
	t.Parallel()
	temporary, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	dir := paths.OnDisk(temporary)
	const engine = "github.com/fredrikkvalvik/gomeng/engine/script"
	for name, text := range map[string]string{
		"game/go.mod":                    "module mygame\n\ngo 1.27\n\nrequire github.com/fredrikkvalvik/gomeng v0.0.0\n\nreplace github.com/fredrikkvalvik/gomeng => ../engine\n",
		"game/scripts/a.go":              "package scripts\n\nimport (\n\t_ \"mygame/wind\"\n\t_ \"mygame/paths\"\n\t_ \"mygame/shared\"\n\t_ \"github.com/fredrikkvalvik/gomeng/packages/hop\"\n)\n",
		"game/paths/paths.go":            "package paths\n\n// script.Compile() is not called.\nimport _ \"" + engine + "\"\n",
		"game/shared/shared.go":          "package shared\n",
		"game/air/air.go":                "package air\n",
		"game/wind/wind.go":              "package wind\n\nimport (\n\t_ \"mygame/air\"\n\t_ \"mygame/shared\"\n)\n",
		"game/wind/system.go":            "package wind\n\nimport s \"" + engine + "\"\n\nfunc init() { s.Compile() }\n",
		"engine/go.mod":                  "module github.com/fredrikkvalvik/gomeng\n\ngo 1.27\n",
		"engine/engine/script/script.go": "package script\n\nfunc Compile(...any) {}\n",
		"engine/packages/hop/hop.go":     "package hop\n\nimport \"" + engine + "\"\n\nfunc init() { script.Compile() }\n",
	} {
		path := filepath.Join(temporary, name)
		require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
		require.NoError(t, os.WriteFile(path, []byte(text), 0o644))
	}
	game := dir.Join("game")
	code := CodeOf(t.Context(), game)
	assert.ElementsMatch(t, []paths.OnDisk{game.Join("scripts"), game.Join("paths"), game.Join("shared")}, code.Interpreted)
	assert.ElementsMatch(t, []string{"mygame/wind", "github.com/fredrikkvalvik/gomeng/packages/hop"}, code.Compiled)
	assert.ElementsMatch(t, []paths.OnDisk{game.Join("wind"), game.Join("air"), game.Join("shared")}, code.CompiledDirs)
	assert.ElementsMatch(t, []string{"mygame/air"}, code.Beneath)

	assert.Equal(t, Code{Interpreted: []paths.OnDisk{dir.Join("scripts")}}, CodeOf(t.Context(), dir), "there is no game")
}
