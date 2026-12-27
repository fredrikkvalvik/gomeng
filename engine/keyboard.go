package engine

import (
	"maps"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// typing is what the user does with the keys in one update, those of the mouse too.
type typing struct {
	pressed  []api.Key // went down since the last update
	held     map[api.Key]bool
	scrolled api.Vec2 // how far the wheel was turned; Y grows downwards
}

// mouseButtons are the buttons that count as keys.
var mouseButtons = map[api.Key]ebiten.MouseButton{
	"MouseLeft": ebiten.MouseButtonLeft, "MouseRight": ebiten.MouseButtonRight, "MouseMiddle": ebiten.MouseButtonMiddle,
}

// readKeys returns what the keyboard, and the buttons and the wheel of the mouse
// do.
func readKeys() typing {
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
	for name, button := range mouseButtons {
		if !ebiten.IsMouseButtonPressed(button) {
			continue
		}
		now.held[name] = true
		if inpututil.IsMouseButtonJustPressed(button) {
			now.pressed = append(now.pressed, name)
		}
	}
	x, y := ebiten.Wheel()
	now.scrolled = api.Vec2{X: -x, Y: -y}
	return now
}

// typed gives what the user does with the keys to the Menu, or else tells the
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
		g.tellIn(window, api.KeyPressed{Key: key})
	}
	if now.scrolled != (api.Vec2{}) {
		g.tellIn(window, api.Scrolled{Move: now.scrolled})
	}
	g.tellSelected()
}

// tellIn sends a message to all scripts that handle it, or only to those in a
// Window if there is one.
func (g *game) tellIn(window string, message any) {
	if window == "" {
		g.scripts.Post("", message)
		return
	}
	for _, e := range g.worldOf(window).scene.Entities() {
		if isIn(e, window) && g.scripts.Handles(e.ID(), message) {
			g.scripts.Post(e.ID(), message)
		}
	}
}

// holds says if a key is down as far as an entity can know.
func (g *game) holds(key api.Key, e *scene.Entity) bool {
	taken := g.focus.taken[key]
	return g.keys[key] && g.reaches(e) && (taken == "" || isIn(e, taken))
}

// isKey says if there is a key with that name. Ebitengine reads other names too,
// but a key that is held has only this one.
func isKey(name api.Key) bool {
	if _, ok := mouseButtons[name]; ok {
		return true
	}
	var key ebiten.Key
	return key.UnmarshalText([]byte(name)) == nil && key.String() == string(name)
}
