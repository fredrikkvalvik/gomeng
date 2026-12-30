package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// sailing are the types of a game with a component of a package.
var sailing = api.Types{Components: []api.ComponentType{{
	Name: "wind.Sail",
	Fields: []api.FieldShape{
		{Name: "Weight", Shape: api.Shape{Kind: api.KindFloat}},
		{Name: "Far", Shape: api.Shape{Kind: api.KindFloat}},
	},
	Fresh: []api.Field{{Name: "Weight", Value: float(2)}, {Name: "Far", Value: float(0)}},
}}}

func TestFieldsThatTheFileLacksAreNoEdit(t *testing.T) {
	s, p := running(t)
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(s.path), "sea.toml"), []byte("format = 1\n\n[[entity]]\nid = \"boat\"\nname = \"Boat\"\n\n[[entity.component]]\ntype = \"wind.Sail\"\nfar = 3\n"), 0o644))
	require.NoError(t, s.OpenScene("sea.toml"))
	s.Select("boat")
	fields := func(v View) []api.Field { return v.Selected.Components[0].Fields }
	assert.Equal(t, []api.Field{{Name: "Far", Value: api.Value{Kind: api.KindInt, Int: 3}}}, fields(s.viewer.view()))
	require.NoError(t, s.Edit(scene.SetField{Entity: "boat", Field: "Weight", Value: float(5)}))

	require.NoError(t, p.conn.Send(protocol.Types{Types: sailing}))
	view := s.waitFor(t, "the types", func(v View) bool { return v.Told })
	assert.Equal(t, []api.Field{{Name: "Weight", Value: float(5)}, {Name: "Far", Value: float(3)}}, fields(view))
	assert.True(t, view.Unsaved)
	s.Undo()
	view = s.viewer.view()
	assert.Equal(t, []api.Field{{Name: "Weight", Value: float(2)}, {Name: "Far", Value: float(3)}}, fields(view))
	assert.False(t, view.Unsaved, "only what the user changed counts")
	assert.False(t, view.CanUndo)
}
