package engine

import (
	"image"
	"log/slog"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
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
func (g *game) readMouse() pointing {
	if g.window == (image.Point{}) {
		return pointing{outside: true}
	}
	shown := g.shownIn(g.window)
	x, y := ebiten.CursorPosition()
	return pointing{
		at: api.Vec2{
			X: float64(x-shown.Min.X) * float64(g.config.Width) / float64(shown.Dx()),
			Y: float64(y-shown.Min.Y) * float64(g.config.Height) / float64(shown.Dy()),
		},
		outside: !image.Pt(x, y).In(shown),
		pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		down:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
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
}

// pointerFor returns what an entity can know about the pointer.
func (g *game) pointerFor(e *scene.Entity) api.Pointer {
	g.arrange()
	inverse, ok := g.siblings(e).Inverse()
	if !ok {
		return api.Pointer{} // the parent is flat, so there is no such position
	}
	p := api.Pointer{Position: inverse.Apply(g.pointer.last), Inside: g.pointer.inside}
	if g.reaches(e) {
		p.Over = g.pointer.over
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
// not count. It returns an empty ID if there is none.
func (g *game) target(at api.Vec2, skip *scene.Entity) string {
	e := g.topmost(at, func(e *scene.Entity) []shape {
		if skip != nil && e.MovesWith(skip) || !g.reaches(e) {
			return nil
		}
		return g.touched(e)
	})
	if e == nil {
		return ""
	}
	return e.ID()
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
			g.tell(p.held, func(local func(api.Vec2) api.Vec2) any { return api.DragEnded{Position: local(p.last)} })
		}
		held = nil
	}
	if held == nil {
		p.held, p.dragging = "", false
	}
	moved := math.Hypot(now.at.X-p.from.X, now.at.Y-p.from.Y) >= dragSlack
	if held != nil && !p.dragging && now.down && moved && g.draggable(p.held) {
		p.dragging, p.last = true, p.from
		g.tell(p.held, func(local func(api.Vec2) api.Vec2) any { return api.DragStarted{Position: local(p.from)} })
	}
	if p.dragging {
		g.drag(held, now)
		return
	}
	target := ""
	if !now.outside {
		target = g.target(now.at, nil)
	}
	if target != p.over {
		g.tell(p.over, func(func(api.Vec2) api.Vec2) any { return api.PointerLeft{} })
		g.tell(target, func(local func(api.Vec2) api.Vec2) any { return api.PointerEntered{Position: local(now.at)} })
		p.over = target
	}
	if now.pressed && target != "" {
		p.held, p.from = target, now.at
	}
	// A pointer that lies still does not take the selection from the keys.
	if e := g.Entity(target); (came || now.pressed) && e != nil && g.inMenu(e) && isEnabled(e) {
		g.focus.selected[g.focus.menu] = target
	}
	if now.down {
		return
	}
	if p.held != "" && target == p.held {
		g.tell(target, func(local func(api.Vec2) api.Vec2) any { return api.Clicked{Position: local(now.at)} })
		g.press(g.Entity(target))
	}
	p.held = ""
}

// press presses an entity, if it is a button.
func (g *game) press(e *scene.Entity) {
	buttons := scene.ComponentsOf[scene.Button](e)
	if len(buttons) == 0 || buttons[0].Disabled {
		return
	}
	if theme := g.theme(e, func(t *scene.Theme) bool { return t.ButtonSound != "" }); theme != nil {
		if _, err := g.sounds.play(api.Sound{File: theme.ButtonSound, Volume: 1}, g.worldOf(e.ID()), e.ID(), g.groupVolume("")); err != nil {
			slog.Error("sound not played", "error", err)
		}
	}
	if !g.tellAbove(e, api.Pressed{Button: e.Name, Entity: e.ID()}) {
		g.warnOnce("a button was pressed, but no script on it or its parents handles Pressed", e)
	}
}

// drag tells the scripts how a drag goes on.
func (g *game) drag(held *scene.Entity, now pointing) {
	p := &g.pointer
	over := ""
	if !now.outside {
		over = g.target(now.at, held)
	}
	if now.at != p.last {
		g.tell(p.held, func(local func(api.Vec2) api.Vec2) any {
			from, to := local(p.last), local(now.at)
			return api.Dragged{Position: to, Move: api.Vec2{X: to.X - from.X, Y: to.Y - from.Y}, Over: over}
		})
	}
	if now.down {
		return
	}
	g.tell(p.held, func(local func(api.Vec2) api.Vec2) any { return api.DragEnded{Position: local(now.at), Over: over} })
	g.tell(over, func(local func(api.Vec2) api.Vec2) any {
		return api.Dropped{Entity: p.held, Position: local(now.at)}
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

// tell sends a message to an entity, if it is there. message gets a function
// that turns places on the game's screen into ones relative to the entity's
// parent.
func (g *game) tell(entity string, message func(local func(api.Vec2) api.Vec2) any) {
	e := g.Entity(entity)
	if entity == "" || e == nil {
		return
	}
	inverse, ok := g.siblings(e).Inverse()
	if !ok {
		return // the parent is flat, so there is nothing to point at
	}
	g.scripts.Post(entity, message(inverse.Apply))
}
