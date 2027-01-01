package ui_test

import (
	"fmt"
	"log/slog"
	"path/filepath"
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

// The pictures below the pointer take a drag, but not that of an edge.
func TestDragTheEdgesOfPanels(t *testing.T) {
	for name, open := range map[string]func(e *editortest.Editor, test func()){
		"scene": func(_ *editortest.Editor, test func()) { test() },
		"sheet": func(e *editortest.Editor, test func()) { e.Sheet("hero", func(*editortest.Sheet) { test() }) },
	} {
		t.Run(name, func(t *testing.T) {
			editortest.Run(t, animated, func(t *testing.T, e *editortest.Editor) {
				size := func(title string) (size float64) {
					e.Panel(title, func(panel *editortest.Scope) {
						w, h := panel.Size()
						if size = w; title == "Files" {
							size = h
						}
					})
					return size
				}
				open(e, func() {
					for _, title := range []string{"Project", "Inspector", "Files"} {
						for _, by := range []float64{80, 40, -120} {
							want := size(title) + by
							e.StretchPanel(title, by)
							assert.InDelta(t, want, size(title), 1, title)
							e.PointAt("Play")
							assert.InDelta(t, want, size(title), 1, "%s stays after the release", title)
						}
					}
				})
			})
		})
	}
}

func TestDragAnEdgeOverThePreview(t *testing.T) {
	inPreview(t, yard, "archer", func(t *testing.T, e *editortest.Editor, _ *editortest.Field) {
		dragInspector(t, e, "Preview picture", 0)
	})
}

func TestDragAnEdgeOverACurve(t *testing.T) {
	inCurve(t, "shot", func(t *testing.T, e *editortest.Editor, _ *editortest.Curve) { dragInspector(t, e, "Curve of Grow", 8) })
}

// dragInspector drags the edge of the inspector, which is this far left of a picture in it.
func dragInspector(t *testing.T, e *editortest.Editor, picture string, left float64) {
	t.Helper()
	width := func() (width float64) {
		e.Panel("Inspector", func(panel *editortest.Scope) { width, _ = panel.Size() })
		return width
	}
	for _, by := range []float64{-40, -30, 70} {
		want := width() + by
		edge := editortest.Beside(editortest.Point(picture, 1, 60), -1.5-left, 0)
		e.Drag(edge, editortest.Beside(edge, -by, 0))
		assert.InDelta(t, want, width(), 1)
		e.PointAt("Play")
		assert.InDelta(t, want, width(), 1)
	}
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

func TestTheLogNamesWrongSettings(t *testing.T) {
	project := yard.With(".gomeng/editor.toml", "code-command = \"sh\"\n[panels.left]\nsize = \"wide\"\n")
	editortest.Run(t, project, func(t *testing.T, e *editortest.Editor) {
		e.Click("Log")
		e.Panel("Log", func(log *editortest.Scope) {
			file := filepath.Join(".gomeng", "editor.toml")
			assert.True(t, log.Sees(file+": code_command may only be in your own config.toml"))
			assert.True(t, log.Sees(file+": panels.left.size must be a number"))
		})
	})
}
