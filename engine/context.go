package engine

import (
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scriptEntity is an entity as scripts see it.
type scriptEntity struct {
	entity *scene.Entity
	game   *game
}

func (e scriptEntity) Ref() api.EntityRef { return entityRef(e.entity.ID()) }

// entityRef is for scripts. The engine itself uses IDs.
func entityRef(id string) api.EntityRef { return api.RefTo[api.EntityRef](id) }

func (e scriptEntity) Position() api.Vec2 { return e.entity.Transform.Position }

func (e scriptEntity) SetPosition(p api.Vec2) {
	e.game.changes()
	if by := e.entity.PlacedBy(); by != "" {
		e.game.warnOnce("a script moves an entity, but "+by+" places it", e.entity)
		return
	}
	e.entity.Transform.Position = p
}

func (e scriptEntity) Rotation() float64 { return e.entity.Transform.Rotation }

func (e scriptEntity) SetRotation(degrees float64) {
	e.game.changes()
	if e.in3D() {
		return
	}
	e.entity.Transform.Rotation = degrees
	e.game.arranged = false
}

// in3D warns a script that wants to change a 3D entity in 2D.
func (e scriptEntity) in3D() bool {
	if !e.entity.Is3D() {
		return false
	}
	e.game.warnOnce("a script turns or scales an entity in 2D, but its Transform3D places it", e.entity)
	return true
}

func (e scriptEntity) Scale() api.Vec2 { return e.entity.Transform.Scale }

func (e scriptEntity) SetScale(s api.Vec2) {
	e.game.changes()
	if e.in3D() {
		return
	}
	e.entity.Transform.Scale = s
	e.game.arranged = false
}

func (e scriptEntity) Layer() int { return e.entity.Transform.Layer }

func (e scriptEntity) SetLayer(layer int) {
	e.game.changes()
	e.entity.Transform.Layer = layer
}

func (e scriptEntity) Text() string {
	if texts := scene.ComponentsOf[scene.Text](e.entity); len(texts) > 0 {
		return texts[0].Text
	}
	return ""
}

func (e scriptEntity) SetText(text string) {
	e.game.changes()
	texts := scene.ComponentsOf[scene.Text](e.entity)
	if len(texts) == 0 {
		e.game.warnOnce("a script sets the text of an entity that has no Text component", e.entity)
		return
	}
	if texts[0].Text != text {
		texts[0].Text = text
		e.game.arranged = false
	}
}

// component returns the entity's component whose struct has the same type as like,
// or nil.
func (e scriptEntity) component(like any) *scene.Component {
	for _, c := range e.entity.Components {
		if c.Data != nil && reflect.TypeOf(c.Data).Elem() == reflect.TypeOf(like) {
			return c
		}
	}
	return nil
}

func (e scriptEntity) Component(like any) (any, bool) {
	c := e.component(like)
	if c == nil {
		return nil, false
	}
	return reflect.ValueOf(c.Data).Elem().Interface(), true
}

func (e scriptEntity) SetComponent(to any) {
	e.game.changes()
	c := e.component(to)
	if c == nil {
		e.game.warnOnce(fmt.Sprintf("a script changes the %T of an entity that has none", to), e.entity)
		return
	}
	now := reflect.ValueOf(c.Data).Elem()
	if now.Interface() == to {
		return
	}
	wanted := reflect.New(now.Type())
	wanted.Elem().Set(reflect.ValueOf(to))
	next := &scene.Component{Type: c.Type, Data: wanted.Interface()}
	err := e.game.check(next)
	if lack := e.game.fetch(next); isNew(e.game.fetch(c), lack) {
		err = errors.Join(err, lack)
	}
	if err != nil {
		e.game.warnOnce(strings.ToLower(c.Type)+" not changed: "+err.Error(), e.entity)
		return
	}
	now.Set(wanted.Elem())
	e.game.arranged = false
}

func (e scriptEntity) Map() (api.Map, bool) {
	maps := scene.ComponentsOf[scene.Tilemap](e.entity)
	if len(maps) == 0 {
		return nil, false
	}
	return scriptMap{maps[0], e}, true
}

func (e scriptEntity) Tint() api.Color { return e.entity.Transform.Tint.Color() }

func (e scriptEntity) SetTint(c api.Color) {
	e.game.changes()
	e.entity.Transform.Tint = c.Hex()
	if c == (api.Color{R: 1, G: 1, B: 1, A: 1}) {
		e.entity.Transform.Tint = "" // white changes nothing, so it needs no place in the file
	}
}

func (e scriptEntity) Hidden() bool { return e.entity.Transform.Hidden }

func (e scriptEntity) SetHidden(hidden bool) {
	e.game.changes()
	e.entity.Transform.Hidden = hidden
	e.game.arranged = false
}

func (e scriptEntity) Disabled() bool {
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	return len(buttons) > 0 && buttons[0].Disabled
}

func (e scriptEntity) SetDisabled(disabled bool) {
	e.game.changes()
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	if len(buttons) == 0 {
		e.game.warnOnce("a script disables or enables an entity that has no Button component", e.entity)
		return
	}
	buttons[0].Disabled = disabled
}

func (e scriptEntity) SelectButton() {
	e.game.changes()
	if err := e.game.selectButton(e.entity); err != nil {
		e.game.warnOnce("nothing selected: "+err.Error(), e.entity)
	}
}

// warnOnce warns about something that would otherwise be said on every update.
func (g *game) warnOnce(problem string, e *scene.Entity) {
	if key := e.ID() + problem; !g.warned[key] {
		g.warned[key] = true
		g.logger().Warn(problem, "entity", e)
	}
}

// failOnce logs an error that would otherwise be said on every update.
func (g *game) failOnce(message string, err error) {
	if key := message + err.Error(); !g.warned[key] {
		g.warned[key] = true
		g.logger().Error(message, "error", err)
	}
}

func (e scriptEntity) Parent() (api.Entity, bool) { return e.game.forScripts(e.entity.Parent()) }

func (e scriptEntity) Children() []api.Entity {
	return e.game.all(func(other *scene.Entity) bool { return other.Parent() == e.entity })
}

func (e scriptEntity) Covers() (first, last api.Vec2) {
	area := e.game.coversBeside(e.entity)
	return area.Min, area.Max
}

func (e scriptEntity) Covers3D() (first, last api.Vec3) {
	places := scene.ComponentsOf[scene.Transform3D](e.entity)
	if len(places) == 0 {
		return first, last
	}
	first = places[0].Position
	box, some := scene.Box{Min: first, Max: first}, false
	if b, ok := e.game.bodyOf(e.entity); ok {
		for _, t := range b.things {
			around := e.entity.Beside3D().Mul(t.Solid.Place).Around(t.Around)
			if !some {
				box, some = around, true
			}
			box = box.With(around)
		}
	}
	return box.Min, box.Max
}

// forScripts returns an entity as scripts see it, and false if it is nil.
func (g *game) forScripts(e *scene.Entity) (api.Entity, bool) { return scriptEntity{e, g}, e != nil }

// scriptContext is the Context of one script on an entity.
type scriptContext struct {
	scriptEntity
	script string
}

func (c scriptContext) Log(msg string) { c.game.logger().Info(msg, "script", c.script, "entity", c) }

func (c scriptContext) Entity(ref api.EntityRef) (api.Entity, bool) {
	return c.game.forScripts(c.game.Entity(ref.String()))
}

func (c scriptContext) Spawn(template api.TemplateRef, position api.Vec2) api.EntityRef {
	return c.SpawnUnder(api.EntityRef{}, template, position)
}

func (c scriptContext) SpawnUnder(parent api.EntityRef, template api.TemplateRef, position api.Vec2) api.EntityRef {
	c.game.changes()
	return c.spawned(c.game.spawn(parent.String(), template, position))
}

func (c scriptContext) Spawn3D(template api.TemplateRef, place api.Vec3) api.EntityRef {
	return c.SpawnUnder3D(api.EntityRef{}, template, place)
}

func (c scriptContext) SpawnUnder3D(parent api.EntityRef, template api.TemplateRef, place api.Vec3) api.EntityRef {
	c.game.changes()
	return c.spawned(c.game.spawn3D(parent.String(), template, place))
}

func (c scriptContext) spawned(id string, err error) api.EntityRef {
	if err != nil {
		c.game.logger().Error("entity not made", "script", c.script, "entity", c, "error", err)
	}
	return entityRef(id)
}

func (c scriptContext) Destroy(entity api.EntityRef) {
	c.game.changes()
	c.game.wishes.destroy = append(c.game.wishes.destroy, entity.String())
}

func (c scriptContext) SwitchScene(name api.SceneRef) {
	c.game.changes()
	c.game.wishes.scene = name
}

func (c scriptContext) Quit() {
	c.game.changes()
	c.game.wishes.quit = true
}

func (c scriptContext) Speed() float64 { return c.game.speed }

func (c scriptContext) SetSpeed(speed float64) {
	c.game.changes()
	c.game.speed = min(max(speed, 0), mostSpeed)
}

// LogValue lets a script be logged by the entity it is on.
func (c scriptContext) LogValue() slog.Value { return slog.AnyValue(c.entity) }
