package engine

import (
	"image"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

// Input takes three steps, so that another device can replace the first:
// readMouse reads the device, target finds who gets what it did, and point tells
// the scripts.

// dragSlack is how far the pointer can move in a click, in pixels on the game's
// screen.
const dragSlack = 4

// pointing is what the user does with a pointer in one update.
type pointing struct {
	at      api.Vec2 // on the game's screen
	outside bool     // it is not on the screen
	pressed bool     // the left button has gone down since the last update
	down    bool     // it is down now
}

// readMouse returns what the mouse does.
func (g *game) readMouse(input window.Input) pointing {
	size := window.Size()
	if size == (image.Point{}) {
		return pointing{outside: true}
	}
	shown := g.shownIn(size)
	at := input.Pointer
	return pointing{
		at: api.Vec2{
			X: float64(at.X-shown.Min.X) * float64(g.settings.Width) / float64(shown.Dx()),
			Y: float64(at.Y-shown.Min.Y) * float64(g.settings.Height) / float64(shown.Dy()),
		},
		outside: !at.In(shown),
		pressed: slices.Contains(input.Pressed, "MouseLeft"),
		down:    input.Held["MouseLeft"],
	}
}

// pointer is what is remembered from one update to the next. Entities are IDs,
// and empty if there is none.
type pointer struct {
	over     string   // the entity under the pointer
	held     string   // the one the button was pressed on, until it is released
	from     api.Vec2 // where that was, on the game's screen
	last     api.Vec2 // where the pointer was
	dragging bool
	known    bool // there is a last place
	inside   bool // that was on the screen

	grab  hit      // what held was when the button was pressed
	looks api.Vec3 // where the plane looks on which something in the 3D world is dragged
	spot  spot     // of the drag, the last time that there was one
}

// spot is a point on the game's screen, as one entity has it.
type spot struct {
	position api.Vec2
	place    api.Vec3 // in the 3D world
}

// pointerFor returns what an entity can know about the pointer.
func (g *game) pointerFor(e *scene.Entity) api.Pointer {
	g.arrange()
	p := api.Pointer{Inside: g.pointer.inside}
	var through *sight
	if s, ok := g.sightAt(g.pointer.last); ok {
		through, p.Ray = &s, s.ray(g.pointer.last)
	}
	position, ok := g.fromScreen(e, g.pointer.last, through)
	if !ok && e.Space() == nil {
		return api.Pointer{} // the parent is flat, so there is no such position
	}
	p.Position = position
	if g.reaches(e) {
		p.Over = entityRef(g.pointer.over)
	}
	return p
}

// leave forgets the entities of a scene that ends.
func (p *pointer) leave(w *world) {
	if w.scene.Entity(p.over) != nil {
		p.over = ""
	}
	if w.scene.Entity(p.held) != nil {
		p.held, p.dragging = "", false
	}
}

// target returns the entity that takes what happens at a point on the game's
// screen: the topmost one with an Area there. The ones that move with skip do
// not count.
func (g *game) target(at api.Vec2, skip *scene.Entity) hit {
	return g.topmost(g.lens(), at, func(e *scene.Entity) []shape {
		if skip != nil && e.MovesWith(skip) || !g.reaches(e) {
			return nil
		}
		return g.touched(e)
	})
}

// id returns the ID of the entity, or nothing.
func (h hit) id() string {
	if h.entity == nil {
		return ""
	}
	return h.entity.ID()
}

// point tells the scripts what the user does with the pointer. They hear about
// it in the next step.
func (g *game) point(now pointing) {
	p := &g.pointer
	came := p.known && now.at != p.last
	defer func() { p.last, p.known, p.inside = now.at, true, !now.outside }()
	held := g.Entity(p.held)
	if held != nil && !g.reaches(held) { // a Window has opened
		if p.dragging {
			at := g.dragSpot(held, p.last)
			g.scripts.Post(p.held, api.DragEnded{Position: at.position, Place: at.place})
		}
		held = nil
	}
	if held == nil {
		p.held, p.dragging = "", false
	}
	moved := math.Hypot(now.at.X-p.from.X, now.at.Y-p.from.Y) >= dragSlack
	if held != nil && !p.dragging && now.down && moved && g.draggable(p.held) {
		p.dragging, p.last = true, p.from
		g.beginDrag(held)
	}
	if p.dragging {
		g.drag(held, now)
		return
	}
	var target hit
	if !now.outside {
		target = g.target(now.at, nil)
	}
	id := target.id()
	if id != p.over {
		if g.Entity(p.over) != nil {
			g.scripts.Post(p.over, api.PointerLeft{})
		}
		g.tell(target, now.at, func(at spot) any { return api.PointerEntered{Position: at.position, Place: at.place} })
		p.over = id
	}
	if now.pressed && id != "" {
		p.held, p.from, p.grab = id, now.at, target
	}
	// A pointer that lies still does not take the selection from the keys.
	if e := target.entity; (came || now.pressed) && e != nil && g.inMenu(e) && isEnabled(e) {
		g.focus.selected[g.focus.menu] = id
	}
	if now.down {
		return
	}
	if p.held != "" && id == p.held {
		g.tell(target, now.at, func(at spot) any { return api.Clicked{Position: at.position, Place: at.place} })
		g.press(target.entity)
	}
	p.held = ""
}

// press presses an entity, if it is a button.
func (g *game) press(e *scene.Entity) {
	buttons := scene.ComponentsOf[scene.Button](e)
	if len(buttons) == 0 || buttons[0].Disabled {
		return
	}
	if theme := g.theme(e, func(t *scene.Theme) bool { return t.ButtonSound.IsSet() }); theme != nil {
		if _, err := g.sounds.play(api.Sound{File: theme.ButtonSound, Volume: 1}, g.worldOf(e.ID()), e.ID(), g.groupVolume("")); err != nil {
			g.logger().Error("sound not played", "error", err)
		}
	}
	if !g.tellAbove(e, api.Pressed{Entity: entityRef(e.ID())}) {
		g.warnOnce("a button was pressed, but no script on it or its parents handles Pressed", e)
	}
}

// beginDrag tells the scripts that a drag of the held entity starts.
func (g *game) beginDrag(held *scene.Entity) {
	p := &g.pointer
	p.spot, p.looks = spot{place: p.grab.place}, api.Vec3{Y: 1}
	if s := p.grab.sight; s != nil {
		// Close to level with the ground, a small move of the pointer would go very far.
		const steep = 0.1
		if way := s.ray(p.from).Way; math.Abs(way.Y) < steep {
			p.looks = s.camera.Way()
		}
	}
	at := g.dragSpot(held, p.from)
	g.scripts.Post(p.held, api.DragStarted{Position: at.position, Place: at.place})
}

// dragSpot returns where a drag is when the pointer is at a point on the game's screen.
// Where there is no such place, it is still the last one.
func (g *game) dragSpot(held *scene.Entity, at api.Vec2) spot {
	p := &g.pointer
	var through *sight
	if p.grab.sight != nil {
		through = g.now(p.grab.sight)
		ray := through.ray(at)
		if place, ok := ray.Meets(p.grab.place, p.looks); ok && place.Sub(ray.From).Length() <= 2*through.camera.Far {
			p.spot.place = place
		}
	}
	if position, ok := g.fromScreen(held, at, through); ok {
		p.spot.position = position
	}
	return p.spot
}

// drag tells the scripts how a drag goes on.
func (g *game) drag(held *scene.Entity, now pointing) {
	p := &g.pointer
	var over hit
	if !now.outside {
		over = g.target(now.at, held)
	}
	if now.at != p.last {
		from, to := g.dragSpot(held, p.last), g.dragSpot(held, now.at)
		move := api.Vec2{X: to.position.X - from.position.X, Y: to.position.Y - from.position.Y}
		g.scripts.Post(p.held, api.Dragged{Position: to.position, Place: to.place, Move: move, Over: entityRef(over.id())})
	}
	if now.down {
		return
	}
	at := g.dragSpot(held, now.at)
	g.scripts.Post(p.held, api.DragEnded{Position: at.position, Place: at.place, Over: entityRef(over.id())})
	g.tell(over, now.at, func(at spot) any {
		return api.Dropped{Entity: entityRef(p.held), Position: at.position, Place: at.place}
	})
	p.held, p.dragging = "", false
}

// draggable says if a script on an entity wants to know about drags. For others,
// a shaky click is a click.
func (g *game) draggable(entity string) bool {
	for _, message := range []any{api.DragStarted{}, api.Dragged{}, api.DragEnded{}} {
		if g.scripts.Handles(entity, message) {
			return true
		}
	}
	return false
}

// tell sends a message to the entity that was hit at a point on the game's screen, if there
// is one.
func (g *game) tell(to hit, p api.Vec2, message func(spot) any) {
	if to.entity == nil {
		return
	}
	position, ok := g.fromScreen(to.entity, p, to.sight)
	if !ok && to.sight == nil {
		return // the parent is flat, so there is nothing to point at
	}
	g.scripts.Post(to.id(), message(spot{position, to.place}))
}
