package engine

import (
	"errors"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
)

var errNoStart = errors.New("the game has no start scene: choose one in its settings, in the editor")

// useSettings takes the settings from the game's data, if they are there. The editor has
// them from the beginning, and starts the game over when they change.
func (g *game) useSettings(tables []api.DataTable) {
	fresh, ok := data.SettingsIn(tables)
	if !ok {
		return
	}
	if g.adjust != nil {
		g.adjust(&fresh)
	}
	if fresh == g.settings {
		return
	}
	old := g.settings
	g.settings = fresh
	if fresh.PlayerFolder != old.PlayerFolder && !g.disk.forget {
		disk, err := newDisk(fresh.PlayerFolder)
		if err != nil {
			g.logger().Error("the game cannot save", "error", err)
			disk = noDisk()
		}
		g.disk = disk
	}
	if g.canvas != nil && (fresh.Width != old.Width || fresh.Height != old.Height) {
		g.canvas.Free()
		g.canvas = nil
	}
	if fresh.SmallScreen != old.SmallScreen {
		loaded := g.fonts.loaded
		g.fonts = newFonts(g.source, fresh.SmallScreen)
		for font := range loaded {
			if err := g.fonts.load(font); err != nil {
				g.logger().Error("font not loaded", "error", err)
			}
		}
	}
}
