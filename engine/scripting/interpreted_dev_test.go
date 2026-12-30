//go:build dev

package scripting_test

import (
	"os"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scripting"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func loadTestScripts() (*scripting.Interpreted, error) {
	return scripting.Load("../..", "github.com/fredrikkvalvik/gomeng/engine/scripting/testdata/scripts")
}

// sharedHost is loaded once, because a load takes half a second.
var sharedHost = sync.OnceValues(loadTestScripts)

// newHost returns a host for a test to use. Tests share it, so they must
// create the scripts they need and not run in parallel.
func newHost(t testing.TB) scripting.Host {
	t.Helper()
	h, err := sharedHost()
	require.NoError(t, err)
	return h
}

var sharedManager = sync.OnceValues(func() (*scripting.Manager, error) {
	return scripting.NewManager("testdata", os.DirFS("testdata"), nil)
})

// newManager returns a manager of the test scripts. Tests share it, so they
// must remove what they attach.
func newManager(t testing.TB) *scripting.Manager {
	t.Helper()
	m, err := sharedManager()
	require.NoError(t, err)
	return m
}

// newReloadedHost returns a host from a separate load, as after a reload.
func newReloadedHost(t testing.TB) scripting.Host {
	t.Helper()
	h, err := loadTestScripts()
	require.NoError(t, err)
	t.Cleanup(func() { h.Close() })
	return h
}

func TestCompiledPackageThatIsNotInTheGame(t *testing.T) {
	_, err := scripting.Load("../../examples/bird", "github.com/fredrikkvalvik/gomeng/examples/bird/scripts")
	assert.ErrorContains(t, err, "start the game again")
}

// An endless loop must come back as an error. Compiled code cannot do this.
func TestEndlessLoopIsStopped(t *testing.T) {
	skipIfShort(t)
	h := newHost(t)
	require.NoError(t, h.Create(1, "Faulty", &entity{}))
	require.NoError(t, h.SetField(1, "Mode", valueOf(t, "loop")))
	start := time.Now()
	require.Error(t, h.Update(1, 0.1))
	t.Logf("stopped after %v", time.Since(start))
}

// A tool that never comes back must not take the game with it.
func TestToolIsStopped(t *testing.T) {
	skipIfShort(t)
	h := newHost(t)
	// Which limit a loop reaches first depends on how busy the computer is.
	for tool, problem := range map[string]string{"Waits": "not done after 2s", "Loops": "budget|not done after 2s"} {
		_, err := h.RunTool(api.ToolCall{Tool: chartTool(t, h, tool)})
		require.Error(t, err)
		require.Regexp(t, problem, err.Error())
		_, err = h.RunTool(api.ToolCall{Tool: chartTool(t, h, "Generate")})
		require.NoError(t, err, "nothing works after it")
	}
}

// Reloading on every save must not pile up memory.
func TestReloadMemory(t *testing.T) {
	skipIfShort(t)
	heap := func() int64 {
		runtime.GC()
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		return int64(m.HeapAlloc)
	}
	reload := func() {
		h, err := loadTestScripts()
		require.NoError(t, err)
		h.Close()
	}
	reload() // fill caches
	before, start := heap(), time.Now()
	const n = 5
	for range n {
		reload()
	}
	perLoad := time.Since(start) / n
	grown := heap() - before
	t.Logf("%v per reload, heap grew %d KB over %d reloads", perLoad, grown/1024, n)
	assert.LessOrEqual(t, grown, int64(n<<20), "reloading leaks memory")
}
