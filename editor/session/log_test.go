package session

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

func texts(lines []LogLine) (all []string) {
	for _, l := range lines {
		all = append(all, l.Text)
	}
	return all
}

func (v *viewer) waitForLog(t *testing.T, want ...string) []LogLine {
	t.Helper()
	assert.Eventually(t, func() bool { return assert.ObjectsAreEqual(want, texts(v.log())) }, 2*time.Second, time.Millisecond)
	return v.log()
}

func TestLogKeepsTheLatestLines(t *testing.T) {
	v := &viewer{}
	l := NewLog(v.showLog)
	for i := range logLimit + 5 {
		l.add(LogLine{Text: fmt.Sprint(i)})
	}
	require.Eventually(t, func() bool { return len(v.log()) == logLimit }, time.Second, time.Millisecond)
	assert.Equal(t, "5", v.log()[0].Text)
	assert.Equal(t, 6, v.log()[0].Number)
	l.Clear()
	assert.Empty(t, v.log())
}

func TestPrintedTextBecomesLines(t *testing.T) {
	v := &viewer{}
	w := NewLog(v.showLog).output(slog.LevelWarn, io.Discard)
	for _, part := range []string{"one\ntw", "o\nthr", "ee"} {
		_, err := w.Write([]byte(part))
		require.NoError(t, err)
	}
	lines := v.waitForLog(t, "one", "two")
	assert.Equal(t, slog.LevelWarn, lines[0].Level)
	w.flush()
	v.waitForLog(t, "one", "two", "three")
}

func TestTheGameLogs(t *testing.T) {
	s, p := running(t)
	require.NoError(t, p.conn.Send(protocol.Log{Level: slog.LevelInfo, Text: "hello\nthere", Script: "Mover", Entity: s.id}))
	lines := s.waitForLog(t, "hello", "there")
	assert.Equal(t, api.ScriptName("Mover"), lines[1].Script)
	assert.Equal(t, s.id, lines[1].Entity)

	p.quit <- errors.New("exit status 2")
	s.waitFor(t, "stopped", inPhase(Stopped))
	lines = s.waitForLog(t, "hello", "there", "the game crashed (exit status 2); the log has the details")
	assert.Equal(t, slog.LevelError, lines[2].Level)
	s.Run()
	s.next("", false)
	assert.Len(t, s.viewer.log(), 3, "a new game does not empty it")
}
