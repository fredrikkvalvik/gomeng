package engine_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Release builds must not contain the interpreter or the link to the editor.
func TestReleaseBuildHasNoDevCode(t *testing.T) {
	deps := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("go", append([]string{"list", "-deps"}, args...)...).CombinedOutput()
		require.NoError(t, err, "go list: %s", out)
		return string(out)
	}
	release, dev := deps("../examples/mover"), deps("-tags=dev", "../examples/mover")
	for _, pkg := range []string{"github.com/traefik/yaegi", "github.com/fredrikkvalvik/gomeng/protocol"} {
		assert.NotContains(t, release, pkg)
		assert.Contains(t, dev, pkg, "the dev build does not have it either, so this test proves nothing")
	}
}
