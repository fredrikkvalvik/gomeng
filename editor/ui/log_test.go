package ui

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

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
