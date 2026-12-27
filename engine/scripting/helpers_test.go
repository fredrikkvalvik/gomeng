package scripting_test

import (
	"testing"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// entity is a Context that records what a script does.
type entity struct {
	pos  api.Vec2
	logs []string
}

func (e *entity) Position() api.Vec2     { return e.pos }
func (e *entity) SetPosition(p api.Vec2) { e.pos = p }
func (e *entity) Log(msg string)         { e.logs = append(e.logs, msg) }

// skipIfShort marks a test as slow.
func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow")
	}
}
