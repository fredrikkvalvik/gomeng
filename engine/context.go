package engine

import (
	"fmt"
	"log/slog"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// scriptEntity is an entity as scripts see it.
type scriptEntity struct {
	entity *scene.Entity
	game   *game
}

func (e scriptEntity) ID() string { return e.entity.ID() }

func (e scriptEntity) Name() string { return e.entity.Name }

func (e scriptEntity) Position() api.Vec2 { return e.entity.Transform.Position }

func (e scriptEntity) SetPosition(p api.Vec2) {
	if by := e.entity.PlacedBy(); by != "" {
		e.game.warnOnce("a script moves an entity, but "+by+" places it", e.entity)
		return
	}
	e.entity.Transform.Position = p
}

func (e scriptEntity) Rotation() float64 { return e.entity.Transform.Rotation }

func (e scriptEntity) SetRotation(degrees float64) {
	e.entity.Transform.Rotation = degrees
	e.game.arranged = false
}

func (e scriptEntity) Scale() api.Vec2 { return e.entity.Transform.Scale }

func (e scriptEntity) SetScale(s api.Vec2) {
	e.entity.Transform.Scale = s
	e.game.arranged = false
}

func (e scriptEntity) Layer() int { return e.entity.Transform.Layer }

func (e scriptEntity) SetLayer(layer int) { e.entity.Transform.Layer = layer }

func (e scriptEntity) Text() string {
	if texts := scene.ComponentsOf[scene.Text](e.entity); len(texts) > 0 {
		return texts[0].Text
	}
	return ""
}

func (e scriptEntity) SetText(text string) {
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

func (e scriptEntity) Sprite() api.Sprite {
	if sprites := scene.ComponentsOf[scene.Sprite](e.entity); len(sprites) > 0 {
		return *sprites[0]
	}
	return api.Sprite{}
}

func (e scriptEntity) SetSprite(s api.Sprite) {
	sprites := scene.ComponentsOf[scene.Sprite](e.entity)
	if len(sprites) == 0 {
		e.game.warnOnce("a script changes the sprite of an entity that has no Sprite component", e.entity)
		return
	}
	if err := e.game.checkSprite(&s); err != nil {
		e.game.warnOnce("sprite not changed: "+err.Error(), e.entity)
		return
	}
	*sprites[0] = s
	e.game.arranged = false
}

func (e scriptEntity) Panel() api.Panel {
	if panels := scene.ComponentsOf[scene.Panel](e.entity); len(panels) > 0 {
		return *panels[0]
	}
	return api.Panel{}
}

func (e scriptEntity) SetPanel(p api.Panel) {
	panels := scene.ComponentsOf[scene.Panel](e.entity)
	if len(panels) == 0 {
		e.game.warnOnce("a script changes the panel of an entity that has no Panel component", e.entity)
		return
	}
	if *panels[0] == p {
		return
	}
	if err := e.game.checkPanel(&p); err != nil {
		e.game.warnOnce("panel not changed: "+err.Error(), e.entity)
		return
	}
	*panels[0] = p
	e.game.arranged = false
}

func (e scriptEntity) Music() api.Music {
	if music := scene.ComponentsOf[scene.Music](e.entity); len(music) > 0 {
		return *music[0]
	}
	return api.Music{}
}

func (e scriptEntity) SetMusic(m api.Music) {
	music := scene.ComponentsOf[scene.Music](e.entity)
	if len(music) == 0 {
		e.game.warnOnce("a script changes the music of an entity that has no Music component", e.entity)
		return
	}
	if err := e.game.checkMusic(&m); err != nil {
		e.game.warnOnce("music not changed: "+err.Error(), e.entity)
		return
	}
	*music[0] = m
	e.game.arranged = false
}

func (e scriptEntity) Map() (api.Map, bool) {
	maps := scene.ComponentsOf[scene.Tilemap](e.entity)
	if len(maps) == 0 {
		return nil, false
	}
	return scriptMap{maps[0], e}, true
}

func (e scriptEntity) Tint() api.Color { return colorOf(e.entity.Transform.Tint) }

func (e scriptEntity) SetTint(c api.Color) { e.entity.Transform.Tint = textOf(c) }

func (e scriptEntity) Hidden() bool { return e.entity.Transform.Hidden }

func (e scriptEntity) SetHidden(hidden bool) {
	e.entity.Transform.Hidden = hidden
	e.game.arranged = false
}

func (e scriptEntity) Disabled() bool {
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	return len(buttons) > 0 && buttons[0].Disabled
}

func (e scriptEntity) SetDisabled(disabled bool) {
	buttons := scene.ComponentsOf[scene.Button](e.entity)
	if len(buttons) == 0 {
		e.game.warnOnce("a script disables or enables an entity that has no Button component", e.entity)
		return
	}
	buttons[0].Disabled = disabled
}

func (e scriptEntity) InGroup(group string) bool { return e.entity.Transform.InGroup(group) }

func (e scriptEntity) JoinGroup(group string) {
	if t := &e.entity.Transform; !t.InGroup(group) {
		t.Groups = append(slices.Clone(t.Groups), group)
	}
}

func (e scriptEntity) LeaveGroup(group string) {
	if t := &e.entity.Transform; t.InGroup(group) {
		t.Groups = slices.DeleteFunc(slices.Clone(t.Groups), func(other string) bool { return other == group })
	}
}

// warnOnce warns about something that would otherwise be said on every update.
func (g *game) warnOnce(problem string, e *scene.Entity) {
	if key := e.ID() + problem; !g.warned[key] {
		g.warned[key] = true
		slog.Warn(problem, "entity", e)
	}
}

func (e scriptEntity) Child(name string) (api.Entity, bool) {
	child := e.game.find(func(other *scene.Entity) bool {
		return other.Name == name && other != e.entity && other.MovesWith(e.entity)
	})
	return e.game.forScripts(child)
}

// forScripts returns an entity as scripts see it, and false if it is nil.
func (g *game) forScripts(e *scene.Entity) (api.Entity, bool) { return scriptEntity{e, g}, e != nil }

// scriptContext is the Context of one script on an entity.
type scriptContext struct {
	scriptEntity
	script string
}

func (c scriptContext) Log(msg string) { slog.Info(msg, "script", c.script, "entity", c) }

func (c scriptContext) Entity(id string) (api.Entity, bool) {
	return c.game.forScripts(c.game.Entity(id))
}

func (c scriptContext) Find(name string) (api.Entity, bool) {
	var found *scene.Entity
	for _, w := range c.game.searched() {
		for _, e := range w.scene.Entities() {
			if e.Name != name {
				continue
			}
			if found != nil {
				c.game.warnOnce(fmt.Sprintf("a script looks for the one %q, but there are several", name), c.entity)
				return c.game.forScripts(found)
			}
			found = e
		}
		if found != nil {
			break // one in the current scene stands in for one in the global scene
		}
	}
	return c.game.forScripts(found)
}

func (c scriptContext) Group(group string) []api.Entity {
	return c.game.all(func(e *scene.Entity) bool { return e.Transform.InGroup(group) })
}

func (c scriptContext) KeyHeld(key api.Key) bool {
	if !isKey(key) {
		c.game.warnOnce(fmt.Sprintf("there is no key %q", key), c.entity)
	}
	return c.game.holds(key, c.entity)
}

func (c scriptContext) View() api.View { return c.game.view() }

func (c scriptContext) Convert(position api.Vec2, from, to string) (api.Vec2, bool) {
	return c.game.convert(position, c.game.Entity(from), c.game.Entity(to))
}

func (c scriptContext) Select(button string) {
	if err := c.game.selectButton(button); err != nil {
		c.game.warnOnce("nothing selected: "+err.Error(), c.entity)
	}
}

func (c scriptContext) Spawn(template string, position api.Vec2) string {
	return c.SpawnUnder("", template, position)
}

func (c scriptContext) SpawnUnder(parent, template string, position api.Vec2) string {
	id, err := c.game.spawn(parent, template, position)
	if err != nil {
		slog.Error("entity not made", "script", c.script, "entity", c, "error", err)
	}
	return id
}

func (c scriptContext) Destroy(id string) { c.game.wishes.destroy = append(c.game.wishes.destroy, id) }

func (c scriptContext) SwitchScene(name string) { c.game.wishes.scene = name }

func (c scriptContext) SaveGame(name string) { c.game.wishes.save = name }

func (c scriptContext) LoadGame(name string) { c.game.wishes.load = name }

func (c scriptContext) HasGame(name string) bool { return c.game.saves.has(name) }

func (c scriptContext) DeleteGame(name string) {
	if err := c.game.saves.delete(name); err != nil {
		slog.Error("saved game not deleted", "script", c.script, "entity", c, "error", err)
	}
}

func (c scriptContext) StoreValue(name string, v api.Value) {
	if err := c.game.saves.store(name, v); err != nil {
		c.game.warnOnce("value "+name+" not stored: "+err.Error(), c.entity)
	}
}

func (c scriptContext) StoredValue(name string) (api.Value, bool) {
	v, ok, err := c.game.saves.recall(name)
	if err != nil {
		c.game.warnOnce("value "+name+" not read: "+err.Error(), c.entity)
	}
	return v, ok
}

func (c scriptContext) Speed() float64 { return c.game.speed }

func (c scriptContext) SetSpeed(speed float64) { c.game.speed = min(max(speed, 0), mostSpeed) }

func (c scriptContext) Play(path string) {
	if err := c.game.sounds.play(path); err != nil {
		c.game.warnOnce("sound not played: "+err.Error(), c.entity)
	}
}

func (c scriptContext) Volume() (sounds, music float64) {
	return c.game.sounds.soundVolume, c.game.sounds.musicVolume
}

func (c scriptContext) SetVolume(sounds, music float64) { c.game.sounds.setVolume(sounds, music) }

// LogValue lets a script be logged by the entity it is on.
func (c scriptContext) LogValue() slog.Value { return slog.AnyValue(c.entity) }
