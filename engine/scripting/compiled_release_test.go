//go:build !dev

package scripting_test

import (
	"testing"

	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/scripting/testdata/scripts"
)

func newHost(testing.TB) scripting.Host { return scripts.Host() }

func newReloadedHost(testing.TB) scripting.Host { return scripts.Host() }
