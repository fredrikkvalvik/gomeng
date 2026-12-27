package engine

import (
	"log/slog"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scriptEntity is an entity as scripts see it.
type scriptEntity struct{ entity *scene.Entity }

func (e scriptEntity) ID() string { return e.entity.ID() }

func (e scriptEntity) Name() string { return e.entity.Name }

func (e scriptEntity) Position() api.Vec2 { return e.entity.Transform.Position }

func (e scriptEntity) SetPosition(p api.Vec2) { e.entity.Transform.Position = p }

// scriptContext is the Context of one script on an entity.
type scriptContext struct {
	scriptEntity
	game   *game
	script string
}

func (c scriptContext) Log(msg string) { slog.Info(msg, "script", c.script, "entity", c) }

func (c scriptContext) Entity(id string) (api.Entity, bool) {
	e := c.game.Entity(id)
	return scriptEntity{e}, e != nil
}

func (c scriptContext) Find(name string) (api.Entity, bool) {
	e := c.game.find(func(e *scene.Entity) bool { return e.Name == name })
	return scriptEntity{e}, e != nil
}

func (c scriptContext) Spawn(template string, position api.Vec2) string {
	id, err := c.game.spawn(template, position)
	if err != nil {
		slog.Error("entity not made", "script", c.script, "entity", c, "error", err)
	}
	return id
}

func (c scriptContext) Destroy(id string) { c.game.wishes.destroy = append(c.game.wishes.destroy, id) }

func (c scriptContext) SwitchScene(name string) { c.game.wishes.scene = name }

// LogValue lets a script be logged by the entity it is on.
func (c scriptContext) LogValue() slog.Value { return slog.AnyValue(c.entity) }
