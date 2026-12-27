package engine

import (
	"maps"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// typing is what the user does with the keyboard in one update.
type typing struct {
	pressed []api.Key // went down since the last update
	held    map[api.Key]bool
}

// readKeyboard returns what the keyboard does.
func readKeyboard() typing {
	now := typing{held: map[api.Key]bool{}}
	for key := range ebiten.KeyMax + 1 {
		if !ebiten.IsKeyPressed(key) {
			continue
		}
		name := api.Key(key.String())
		now.held[name] = true
		if inpututil.IsKeyJustPressed(key) {
			now.pressed = append(now.pressed, name)
		}
	}
	return now
}

// typed gives what the user does with the keyboard to the Menu, or else tells the
// scripts.
func (g *game) typed(now typing) {
	g.keys = now.held
	maps.DeleteFunc(g.focus.taken, func(key api.Key, _ string) bool { return !now.held[key] })
	window := g.focus.window // also for what is pressed after the key that closes it
	for _, key := range now.pressed {
		if window != "" {
			g.focus.taken[key] = window
		}
		if g.steer(key, now.held["Shift"]) {
			continue
		}
		pressed := api.KeyPressed{Key: key}
		if window == "" {
			g.scripts.Post("", pressed)
			continue
		}
		for _, e := range g.worldOf(window).scene.Entities() {
			if isIn(e, window) && g.scripts.Handles(e.ID(), pressed) {
				g.scripts.Post(e.ID(), pressed)
			}
		}
	}
	g.tellSelected()
}

// holds says if a key is down as far as an entity can know.
func (g *game) holds(key api.Key, e *scene.Entity) bool {
	taken := g.focus.taken[key]
	return g.keys[key] && g.reaches(e) && (taken == "" || isIn(e, taken))
}

// isKey says if there is a key with that name. Ebitengine reads other names too,
// but a key that is held has only this one.
func isKey(name api.Key) bool {
	var key ebiten.Key
	return key.UnmarshalText([]byte(name)) == nil && key.String() == string(name)
}
