package engine

import (
	"maps"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// typing is what the user does with the keys in one update, those of the mouse too.
type typing struct {
	pressed  []api.Key // went down since the last update
	held     map[api.Key]bool
	scrolled api.Vec2 // how far the wheel was turned; Y grows downwards
}

// typed gives what the user does with the keys to the Menu, or else tells the
// scripts.
func (g *game) typed(now typing) {
	g.keys = now.held
	maps.DeleteFunc(g.focus.taken, func(key api.Key, _ api.EntityID) bool { return !now.held[key] })
	maps.DeleteFunc(g.focus.clicked, func(key api.Key, _ bool) bool { return !now.held[key] })
	button := g.isOnButton()
	window := g.focus.window // also for what is pressed after the key that closes it
	for _, key := range now.pressed {
		if window.IsSet() {
			g.focus.taken[key] = window
		}
		if g.steer(key, now.held[api.KeyShift]) {
			continue
		}
		if button && key.IsMouse() {
			g.focus.clicked[key] = true
			g.tellIn(window, api.KeyPressed{Key: key})
			continue
		}
		g.tellIn(window, g.actions.Press(key))
	}
	if now.scrolled != (api.Vec2{}) {
		g.tellIn(window, api.Scrolled{Move: now.scrolled})
	}
	g.tellSelected()
}

// isOnButton says if the pointer is on a Button.
func (g *game) isOnButton() bool {
	e := g.Entity(g.pointer.over)
	return e != nil && scene.Has[scene.Button](e)
}

// tellIn sends a message to all scripts that handle it, or only to those in a
// Window if there is one. For the systems it is about that Window.
func (g *game) tellIn(window api.EntityID, message any) {
	if !window.IsSet() {
		g.post(window, message)
		return
	}
	g.tellSystems(window, message)
	for _, e := range g.worldOf(window).scene.Entities() {
		if isIn(e, window) && g.scripts.Handles(e.ID(), message) {
			g.scripts.Post(e.ID(), message)
		}
	}
}

// holds says if a key is down as far as an entity can know.
func (g *game) holds(key api.Key, e *scene.Entity) bool {
	taken := g.focus.taken[key]
	return g.keys[key] && g.reaches(e) && (!taken.IsSet() || isIn(e, taken))
}
