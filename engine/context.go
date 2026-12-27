package engine

import (
	"log/slog"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scriptContext is the Context of one script on an entity.
type scriptContext struct {
	entity *scene.Entity
	script string
}

func (c scriptContext) Position() api.Vec2 { return c.entity.Transform.Position }

func (c scriptContext) SetPosition(p api.Vec2) { c.entity.Transform.Position = p }

func (c scriptContext) Log(msg string) {
	slog.Info(msg, "script", c.script, "entity", c.entity.String())
}
