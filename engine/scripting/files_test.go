package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// filer spawns, so that the name gets to the engine.
type filer struct {
	entity
	spawned []api.TemplateName
}

func (f *filer) Spawn(name api.TemplateName, _ api.Vec2) string {
	f.spawned = append(f.spawned, name)
	return "id"
}

func TestFilesInScripts(t *testing.T) {
	const file = `

[[entry]]
key = "a"
one = "enemy"
many = ["x", "y"]
in = [
  { noise = "assets/n.wav" },
]
own = "assets/s.wav"
`
	table := tableOf(t, "stock", file)
	assert.Equal(t, "format = 1"+file, string(data.Encode(table.Entries)))
	h := newHost(t)
	require.NoError(t, h.LoadData([]api.DataTable{table}))
	e := &filer{}
	require.NoError(t, h.Create(9, "Filer", e))
	require.NoError(t, h.SetField(9, "Many", valueOf(t, []string{"m", "n"})))
	require.NoError(t, h.SetField(9, "ByName", valueOf(t, map[string]string{"a": "a.wav"})))
	require.NoError(t, h.SetField(9, "ByFile", valueOf(t, map[string]int{"b.wav": 4})))
	require.NoError(t, h.SetField(9, "Stock", valueOf(t, "a")))
	require.NoError(t, h.Update(9, 0))
	want := []string{
		`enemy [m n] "enemy"`, `2a.wav4 trueenemy-large`, "cardlevel3x3", "truetemplatestringsound",
		"stringTemplateNametemplateenemy", "true {enemy [x y] [{assets/n.wav}] assets/s.wav}sound", "is enemy", "[] 0",
	}
	assert.Equal(t, want, e.logs)
	assert.Equal(t, []api.TemplateName{"enemy"}, e.spawned)

	snap, err := h.Save(9)
	require.NoError(t, err)
	require.NoError(t, h.Remove(9))
	again, e2 := newReloadedHost(t), &filer{}
	require.NoError(t, again.LoadData([]api.DataTable{table}))
	left, err := again.Restore(9, snap, e2)
	require.NoError(t, err)
	assert.Empty(t, left)
	require.NoError(t, again.Update(9, 0))
	want[7] = "enemy[a.wav] 2"
	assert.Equal(t, want, e2.logs)
	require.NoError(t, again.Remove(9))
}

func TestMissingFilesInData(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	all := []api.DataTable{tableOf(t, "stock", "[[entry]]\nkey = \"a\"\none = \"gone\"\nmany = [\"here\", \"away\"]\nown = \"\"\n")}
	has := func(kind, name string) bool { return kind == api.FileTemplate && name == "here" }
	assert.Equal(t, []string{`stock a, One: there is no template "gone"`, `stock a, Many, item 2: there is no template "away"`},
		texts(data.MissingFiles(types, all, has)))
	assert.Empty(t, data.Check(types, all), "a name can be there before its file")
}
