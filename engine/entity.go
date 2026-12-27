package engine

import (
	"image"
	"log/slog"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Entity is a sprite with a script on it. Milestone 2 replaces it with real
// entities and components.
type Entity struct {
	Image    image.Image
	Position api.Vec2 // the centre of the image
	Script   string   // a ScriptName, or empty
}

// entity is a live Entity. It is the Context its script sees.
type entity struct {
	image    *ebiten.Image
	position api.Vec2
	script   string
}

func newEntity(e Entity) *entity {
	return &entity{image: ebiten.NewImageFromImage(e.Image), position: e.Position, script: e.Script}
}

func (e *entity) Position() api.Vec2 { return e.position }

func (e *entity) SetPosition(p api.Vec2) { e.position = p }

func (e *entity) Log(msg string) { slog.Info(msg, "script", e.script) }

func (e *entity) draw(screen *ebiten.Image) {
	size := e.image.Bounds().Size()
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(e.position.X-float64(size.X)/2, e.position.Y-float64(size.Y)/2)
	screen.DrawImage(e.image, &op)
}
