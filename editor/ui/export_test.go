package ui

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExport(t *testing.T) {
	s := newSceneScreen(t)
	shown := ""
	s.m.showFolder = func(folder string) error { shown = folder; return nil }
	empty := newModel()
	empty.export()
	assert.Contains(t, empty.problem.Get(), "open a project first")

	s.unsaved()
	s.m.export()
	s.frame()
	assert.False(t, s.m.exporting.open.Get(), "it asks about the edits first")
	s.r.exportError = errors.New("scenes/main.toml: Hero, Sprite: assets/hero.png is not there")
	s.press("leaving-save")
	s.eventually("the problem", func() bool { return !s.m.exporting.busy.Get() })
	s.frame()
	assert.Contains(t, s.widget("export-text").Text, "assets/hero.png is not there")
	assert.False(t, s.m.exporting.made.Get())
	s.press("export-close")
	assert.False(t, s.m.exporting.open.Get())

	s.r.exportError = nil
	s.m.unsaved.Set(false)
	s.m.export()
	s.eventually("the releases", func() bool { return s.m.exporting.made.Get() })
	s.frame()
	assert.Contains(t, s.widget("export-text").Text, "/game/build")
	s.press("export-show")
	assert.Equal(t, "/game/build", shown)
	assert.Equal(t, []string{"save false", "export", "export"}, s.r.calls)
}
