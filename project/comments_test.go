package project

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestReadComments(t *testing.T) {
	dir := folder(t, map[paths.InGame]string{
		"enemy.go": `package scripts

// Enemy runs after
// the hero.
type Enemy struct {
	// Speed is how fast it goes,
	// in pixels per second.
	Speed float64
	Sight float64 // how far it sees
	// Two of them.
	Low, High int // in points
	Plain int

	// This is about nothing.

	//nolint:unused
	Quiet int //nolint
	Loud  int // what it says //nolint:unused
	//go:generate something
	Made int
	Drops []struct {
		Chance float64 // from 0 to 1
	}
}

// These are about all of them.
type (
	// Boss is the last one.
	Boss Enemy
	Lone struct{} // has no fields
	Pair[T any] struct {
		First T // the one on the left
	}
)
`,
		"broken.go":     "package scripts\n\ntype Half struct {\n\tA int // still there\n}\n\nfunc (",
		"enemy_test.go": "package scripts\n\ntype Tested struct {\n\tA int // not of the game\n}\n",
	})
	comments := ReadComments(map[string]paths.OnDisk{"a.b/game.v2": dir, "a.b/gone": dir.Join("gone")})
	for field, want := range map[[2]string]string{
		{"Enemy", "Speed"}:        "Speed is how fast it goes, in pixels per second.",
		{"Enemy", "Sight"}:        "how far it sees",
		{"Enemy", "Low"}:          "Two of them. in points",
		{"Enemy", "High"}:         "Two of them. in points",
		{"Enemy", "Plain"}:        "",
		{"Enemy", "Quiet"}:        "",
		{"Enemy", "Loud"}:         "what it says",
		{"Enemy", "Made"}:         "",
		{"Enemy:Drops", "Chance"}: "from 0 to 1",
		{"Boss", "Sight"}:         "how far it sees",
		{"Pair", "First"}:         "the one on the left",
		{"Half", "A"}:             "still there",
		{"Tested", "A"}:           "",
	} {
		in := "a.b/game.v2." + field[0]
		assert.Equal(t, want, comments.Of(api.FieldShape{In: in, Name: api.FieldName(field[1])}), "%s", field)
		assert.Equal(t, "a.b/game.v2", PackageOf(in))
	}
	assert.Empty(t, PackageOf(""))
	for name, want := range map[string]string{
		"Enemy": "Enemy runs after the hero.", "Boss": "Boss is the last one.", "Lone": "has no fields", "Pair": "", "Half": "", "Tested": "",
	} {
		assert.Equal(t, want, comments.OfType("a.b/game.v2."+name), name)
	}
}

func TestFolders(t *testing.T) {
	const scripts, physics = engineModule + "/examples/ferry/scripts", engineModule + "/packages/physics2d"
	folders, err := Folders(t.Context(), "../examples/ferry", []string{scripts, physics, engineModule + "/nowhere"})
	require.NoError(t, err)
	require.Len(t, folders, 2)
	engine, err := realDir("..")
	require.NoError(t, err)
	assert.Equal(t, engine.Join("examples/ferry/scripts"), folders[scripts])
	assert.Equal(t, engine.Join("packages/physics2d"), folders[physics])
}

func BenchmarkReadComments(b *testing.B) {
	root, err := realDir("..")
	require.NoError(b, err)
	folders := map[string]paths.OnDisk{}
	for _, path := range []string{"engine/api", "engine/scene", "packages/physics2d", "packages/sound", "packages/camera", "examples/ferry/scripts"} {
		folders[engineModule+"/"+path] = root.Join(paths.OnDisk(path))
	}
	for b.Loop() {
		ReadComments(folders)
	}
}
