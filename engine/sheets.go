package engine

import (
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// sheets holds the sprite sheets of a game by key, as its data has them now.
type sheets map[api.SheetRef]*api.Sheet

// useSheets takes the sheets from the game's data, whenever that has changed.
func (g *game) useSheets(tables []api.DataTable) {
	g.sheets = sheets{}
	at := slices.IndexFunc(tables, func(t api.DataTable) bool { return t.Name == api.SheetTable })
	if at >= 0 {
		for _, e := range tables[at].Entries {
			sheet := &api.Sheet{}
			if err := value.Fill(sheet, e.Fields); err != nil {
				g.logger().Error("sheet not used", "sheet", e.Key, "error", err)
				continue
			}
			g.sheets[api.RefTo[api.SheetRef](e.Key)] = sheet
		}
	}
	g.lookAgain()
}

// imageOf returns what a sprite shows now, or nil if that is nothing.
func (g *game) imageOf(s *scene.Sprite) *graphics.Image {
	if !s.Sheet.IsSet() {
		return g.images[s.Image]
	}
	sheet := g.sheets[s.Sheet]
	if sheet == nil || g.images[sheet.Image] == nil {
		return nil
	}
	img := g.images[sheet.Image]
	part, ok := sheet.Shown(s, img.Bounds().Size())
	if !ok {
		return nil
	}
	return img.Part(part)
}

// sheetOf returns the sheet of a sprite, or an empty one.
func (g *game) sheetOf(s *scene.Sprite) api.Sheet {
	if sheet := g.sheets[s.Sheet]; sheet != nil {
		return *sheet
	}
	return api.Sheet{}
}

// fetchSprite loads the image of a sprite, and says what is not there of what it
// names.
func (g *game) fetchSprite(s *scene.Sprite) error {
	if !s.Sheet.IsSet() {
		if s.Animation != "" {
			return fmt.Errorf("there is no animation %q without a sheet", s.Animation)
		}
		return g.images.loadAll(g.source, s.Image)
	}
	sheet := g.sheets[s.Sheet]
	if sheet == nil {
		return fmt.Errorf("there is no sheet %q", s.Sheet)
	}
	if _, ok := sheet.Animation(s.Animation); s.Animation != "" && !ok {
		return fmt.Errorf("there is no animation %q in the sheet %q", s.Animation, s.Sheet)
	}
	if !sheet.Image.IsSet() {
		return nil // it has not been chosen yet
	}
	if err := g.images.loadAll(g.source, sheet.Image); err != nil {
		return err
	}
	return sheet.Check(s, g.images[sheet.Image].Bounds().Size())
}

// animate lets sprites, models and tiles that are animated go on. The two times are as in step.
func (g *game) animate(gameTime, realTime float64) {
	g.clock += gameTime
	g.realClock += realTime
	clear(g.poses) // they would keep models that are gone
	for _, w := range g.worlds() {
		for _, e := range w.scene.Entities() {
			for _, m := range scene.ComponentsOf[scene.Model](e) {
				if from := g.models[m.File]; from != nil && m.Animation != "" {
					a, _ := from.Animation(m.Animation)
					if e.IsRealtime() {
						m.Advance(a.Length, realTime)
					} else {
						m.Advance(a.Length, gameTime)
					}
				}
			}
			for _, s := range scene.ComponentsOf[scene.Sprite](e) {
				sheet := g.sheets[s.Sheet]
				if sheet == nil || s.Animation == "" {
					continue
				}
				a, _ := sheet.Animation(s.Animation)
				if e.IsRealtime() {
					s.Advance(a, realTime)
				} else {
					s.Advance(a, gameTime)
				}
			}
		}
	}
}
