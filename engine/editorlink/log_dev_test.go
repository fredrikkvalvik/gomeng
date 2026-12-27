//go:build dev

package editorlink

import (
	"errors"
	"log/slog"
	"net"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func TestLogMessagesReachTheEditor(t *testing.T) {
	here, there := net.Pipe()
	defer here.Close()
	defer there.Close()
	log := slog.New(logHandler{conn: protocol.NewConn(here), lost: slog.DiscardHandler})
	e := scene.New().Add("Square")
	go log.With("script", "Mover").Error("script failed", "entity", e, "error", errors.New("too fast"), "times", 2)
	m, err := protocol.NewConn(there).Receive()
	require.NoError(t, err)
	got := m.(protocol.Log)
	assert.False(t, got.Time.IsZero())
	got.Time = protocol.Log{}.Time
	assert.Equal(t, protocol.Log{Level: slog.LevelError, Text: "script failed: too fast times=2", Script: "Mover", Entity: e.ID()}, got)
}
