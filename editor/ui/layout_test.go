package ui_test

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/editor/editortest"
)

// These tests are about the panels around the scene, and what the log shows in one.

func TestPanelsHideAndKeepTheirSize(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		width := func(title string) (width float64) {
			e.Panel(title, func(panel *editortest.Scope) { width, _ = panel.Size() })
			return width
		}
		left, right := width("Project"), width("Inspector")
		const all = 1180 - 2 // without the lines between them
		assert.InDelta(t, all*0.17, left, 1)
		for range 3 {
			e.Click("Left panel")
			assert.False(t, e.Sees("Search the list"))
			assert.InDelta(t, right, width("Inspector"), 1, "only the middle grows")
			e.Click("Left panel")
		}
		assert.InDelta(t, left, width("Project"), 1)

		e.StretchPanel("Project", -all*0.05)
		e.StretchPanel("Inspector", -all*0.05)
		assert.InDelta(t, all*0.12, width("Project"), 1)
		assert.InDelta(t, right-all*0.05, width("Inspector"), 1)
		assert.Regexp(t, `(?s)\[panels.left\]\nsize = 12\.\d*\n.*\[panels.right\]\nsize = 26\.\d*\n`, e.Read(".gomeng/editor.local.toml"))
	})
}

func TestLogFollowsTheEnd(t *testing.T) {
	editortest.Run(t, yard, func(t *testing.T, e *editortest.Editor) {
		e.Click("Log")
		e.Panel("Log", func(log *editortest.Scope) {
			count := 0
			add := func() {
				var lines []string
				for range 50 {
					count++
					lines = append(lines, line(count))
				}
				e.Game.Log(slog.LevelInfo, lines...)
			}
			seen := func() (first, last int) {
				for n := 1; n <= count; n++ {
					if log.Sees(line(n)) {
						last = n
						if first == 0 {
							first = n
						}
					}
				}
				return first, last
			}
			for range 2 {
				add()
				first, last := seen()
				assert.Equal(t, count, last)
				assert.Greater(t, first, count-20)
			}
			log.Scroll(line(count), -500)
			first, last := seen()
			assert.Less(t, last, count)
			add()
			firstNow, lastNow := seen()
			assert.Equal(t, []int{first, last}, []int{firstNow, lastNow}, "the user is reading")
		})
	})
}

func line(n int) string { return fmt.Sprintf("line %03d", n) }
