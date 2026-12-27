package engine

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/fredrikkvalvik/gomeng/engine/api"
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

// typed tells the scripts what the user does with the keyboard.
func (g *game) typed(now typing) {
	g.keys = now.held
	for _, key := range now.pressed {
		g.scripts.Post("", api.KeyPressed{Key: key})
	}
}

// isKey says if there is a key with that name. Ebitengine reads other names too,
// but a key that is held has only this one.
func isKey(name api.Key) bool {
	var key ebiten.Key
	return key.UnmarshalText([]byte(name)) == nil && key.String() == string(name)
}
