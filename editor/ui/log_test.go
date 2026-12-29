package ui

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

func TestLogPanel(t *testing.T) {
	s := newSceneScreen(t)
	lines := []session.LogLine{
		{Number: 1, Text: "hello", Entity: "b"},
		{Number: 2, Text: "careful", Level: slog.LevelWarn},
		{Number: 3, Text: "broken", Level: slog.LevelError},
	}
	s.m.showLog(lines)
	s.frame()
	assert.Equal(t, "Log: 1 error", s.widget("log-button").Text)
	s.press("log-button")
	assert.True(t, s.m.panels.shows(logView))
	assert.Equal(t, lines, s.m.shownLog.Get())
	s.press("log-problems")
	assert.Equal(t, lines[1:], s.m.shownLog.Get())

	cleared := false
	s.m.emptyLog = func() { cleared = true; s.m.showLog(nil) }
	s.press("log-clear")
	assert.True(t, cleared)
	assert.Equal(t, "Log", s.widget("log-button").Text)
	s.press("log-button")
	assert.False(t, s.m.panels.shows(logView))
}

func TestLogFollowsTheEnd(t *testing.T) {
	s := newSceneScreen(t)
	s.m.panels.reveal(logView)
	var lines []session.LogLine
	add := func() {
		for range 50 {
			lines = append(lines, session.LogLine{Number: len(lines) + 1, Text: fmt.Sprint(len(lines))})
		}
		s.m.showLog(append([]session.LogLine(nil), lines...))
		s.frame()
	}
	add()
	list := s.widget(logID)
	atEnd := func() bool { return list.ScrollY > 0 && list.ScrollY+list.Bounds.H >= list.ContentHeight-1 }
	assert.True(t, atEnd())
	add()
	assert.True(t, atEnd())
	assert.NoError(t, s.ui.ScrollTo(logID, 0, 100))
	s.frame()
	add()
	assert.InDelta(t, 100, list.ScrollY, 1, "the user is reading")
}
