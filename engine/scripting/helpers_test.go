package scripting_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// scriptsPath is the package that the hosts of these tests have.
const scriptsPath = "github.com/fredrikkvalvik/gomeng/engine/scripting/testdata/scripts"

// entity is a Context that records what a script does. It panics on what it
// does not have.
type entity struct {
	api.Context

	id   string
	pos  api.Vec2
	logs []string
}

func (e *entity) Ref() api.EntityRef     { return api.RefTo[api.EntityRef](e.id) }
func (e *entity) Position() api.Vec2     { return e.pos }
func (e *entity) SetPosition(p api.Vec2) { e.pos = p }
func (e *entity) Log(msg string)         { e.logs = append(e.logs, msg) }

func valueOf(t *testing.T, v any) api.Value {
	t.Helper()
	out, err := value.Of(v)
	require.NoError(t, err)
	return out
}

// load gives a host data and makes it the one that counts, as a Manager does.
func load(t *testing.T, h scripting.Host, tables []api.DataTable) {
	t.Helper()
	require.NoError(t, h.LoadData(tables))
	require.NoError(t, h.UseData())
}

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}

// nobodyNew is for updates without new entities.
func nobodyNew() bool { return false }

// steady lets the same time pass for every script.
func steady(dt float64) func(api.Context) float64 {
	return func(api.Context) float64 { return dt }
}
