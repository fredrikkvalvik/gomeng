package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

// filer spawns, so that the reference gets to the engine.
type filer struct {
	entity
	spawned []api.TemplateRef
}

func (f *filer) Spawn(template api.TemplateRef, _ api.Vec2) api.EntityRef {
	f.spawned = append(f.spawned, template)
	return api.RefTo[api.EntityRef]("id")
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
`
	table := tableOf(t, "stock", file)
	assert.Equal(t, "format = 1"+file, string(data.Encode(table.Name, table.Entries)))
	h := newHost(t)
	require.NoError(t, h.LoadData([]api.DataTable{table}))
	e := &filer{}
	require.NoError(t, h.Create(9, "Filer", e))
	require.NoError(t, h.SetField(9, "One", valueOf(t, "enemy")))
	require.NoError(t, h.SetField(9, "Many", valueOf(t, []string{"m", "n"})))
	require.NoError(t, h.SetField(9, "ByName", valueOf(t, map[string]string{"a": "a.wav"})))
	require.NoError(t, h.SetField(9, "ByFile", valueOf(t, map[string]int{"b.wav": 4})))
	require.NoError(t, h.SetField(9, "Noise", valueOf(t, "b.wav")))
	require.NoError(t, h.SetField(9, "Level", valueOf(t, "main")))
	require.NoError(t, h.SetField(9, "Stock", valueOf(t, "a")))
	require.NoError(t, h.Update(9, 0))
	want := []string{
		`enemy [m n] "enemy"`, "2 a.wav 4 true false", "template string sound",
		"true {enemy [x y] [{assets/n.wav}]} true false", " [] 0 false",
	}
	assert.Equal(t, want, e.logs)
	assert.Equal(t, []api.TemplateRef{api.RefTo[api.TemplateRef]("enemy")}, e.spawned)

	snap, err := h.Save(9)
	require.NoError(t, err)
	require.NoError(t, h.Remove(9))
	again, e2 := newReloadedHost(t), &filer{}
	require.NoError(t, again.LoadData([]api.DataTable{table}))
	left, err := again.Restore(9, snap, e2)
	require.NoError(t, err)
	assert.Empty(t, left)
	require.NoError(t, again.Update(9, 0))
	want[4] = "enemy [b.wav] 2 true"
	assert.Equal(t, want, e2.logs)
	require.NoError(t, again.Remove(9))
}

func TestWhatDataLacks(t *testing.T) {
	types, err := newHost(t).Types()
	require.NoError(t, err)
	all := []api.DataTable{tableOf(t, "stock", `[[entry]]
key = "a"
one = "gone"
many = ["here", "away", ""]

[[entry]]
key = "b"
`)}
	has := func(to data.Target) bool { return to.Kind.What == api.RefTemplate && to.Name == "here" }
	assert.Equal(t, []string{
		`stock a, One: there is no template "gone"`, `stock a, Many, item 2: there is no template "away"`, "stock a, Many, item 3: it is empty",
		"stock b, One: it is empty",
	}, texts(data.LacksIn(types, all, has)))
	assert.Empty(t, data.Check(types, all), "a name can be there before its file")
}
