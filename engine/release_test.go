package engine_test

import (
	"os/exec"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Release builds must not contain the interpreter.
func TestReleaseBuildHasNoInterpreter(t *testing.T) {
	deps := func(args ...string) string {
		t.Helper()
		out, err := exec.Command("go", append([]string{"list", "-deps"}, args...)...).CombinedOutput()
		require.NoError(t, err, "go list: %s", out)
		return string(out)
	}
	const interpreter = "github.com/traefik/yaegi"
	assert.NotContains(t, deps("../examples/mover"), interpreter)
	assert.Contains(t, deps("-tags=dev", "../examples/mover"), interpreter,
		"the dev build has no Yaegi either, so this test proves nothing")
}
