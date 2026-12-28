//go:build !dev

package scripting_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/scripting/testdata/scripts"
)

func newHost(testing.TB) scripting.Host { return scripts.Host() }

func newManager(t testing.TB) *scripting.Manager {
	t.Helper()
	m, err := scripting.NewManager("testdata", os.DirFS("testdata"), scripts.Host())
	require.NoError(t, err)
	return m
}

func newReloadedHost(testing.TB) scripting.Host { return scripts.Host() }
