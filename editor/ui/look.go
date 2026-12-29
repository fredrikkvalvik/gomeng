package ui

import (
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// turnSpeed is how many degrees the eye turns for each point that the pointer moves.
	turnSpeed = 0.4
	// eyeStep is how much of the distance a key moves the eye.
	eyeStep = 0.05
	// closest and farthest are how far from the middle the eye can be, in metres.
	closest, farthest = 1, 1000
	// highest is how steep the eye can look down, and up from below. At 90 degrees, there
	// would be no ahead.
	highest = 89
)

// home is where the eye begins.
var home = scene.Eye{Middle: api.Vec3{Y: 1}, Turn: 30, Tilt: 25, Distance: 14}

// sceneView is what the user looks at in a scene. It never changes the scene, and the editor
// remembers it until it closes.
type sceneView struct {
	flatView           // of the game's screen
	eye      scene.Eye // the user's own, in the 3D world
}

// turning is what the user does with the button down, while it can be a drag that turns the
// eye or a click.
type turning struct {
	from  api.Vec2
	moved bool // it is a drag
}

// here returns the view of the open scene.
func (p *scenePanel) here() *sceneView {
	file := p.m.sceneFile.Get()
	if p.views[file] == nil {
		p.views[file] = &sceneView{eye: home}
	}
	return p.views[file]
}

func in3D(entities []session.Entity) bool {
	for _, e := range entities {
		if e.Is3D {
			return true
		}
	}
	return false
}

// viewSwitch is for scenes that have both a 3D world and what is on the game's screen.
func viewSwitch(m *model) []fluidui.Element {
	side := func(id, text, tooltip string, own bool) []fluidui.Element {
		button := func(id string, variant fluidui.Variant) fluidui.Element {
			return fluidui.Button(text).ID(id).Variant(variant).Size(34, rowHeight).AccessibleName(tooltip).WithTooltip(tooltip).
				OnClick(func() { m.ownEye.Set(own) })
		}
		is := func(now bool) fluidui.Ref[bool] {
			return fluidui.Computed2(m.has3D, m.ownEye, func(some, eye bool) bool { return some && (eye == own) == now })
		}
		return []fluidui.Element{button(id, fluidui.Ghost).BindVisible(is(false)), button(id+"/now", fluidui.Secondary).BindVisible(is(true))}
	}
	return append(side("view-2d", "2D", "The game's screen, as the player sees it", false), side("view-3d", "3D", "Look around in the 3D world", true)...)
}

// eyeNow returns the user's own eye, or nil while the game's camera shows the scene. That
// is always so while the game plays.
func (p *scenePanel) eyeNow() *scene.Eye {
	if !p.m.ownView3D.Get() {
		return nil
	}
	eye := p.here().eye
	return &eye
}

// lookWith handles the mouse for the eye: a drag turns it, and a click selects. On a grip,
// a drag is for that.
func (p *scenePanel) lookWith(phase string, in, at api.Vec2) {
	t := p.turning
	switch {
	case phase == "down" && p.grab(in, at):
	case phase == "move" && t == nil:
		p.hover(in)
	case phase == "down":
		p.turning = &turning{from: in}
	case t == nil:
	case phase == "move":
		by := api.Vec2{X: in.X - t.from.X, Y: in.Y - t.from.Y}
		if !t.moved && math.Hypot(by.X, by.Y) < clickSlack {
			return
		}
		t.moved, t.from = true, in
		p.turnEye(-by.X*turnSpeed, by.Y*turnSpeed)
	case phase == "up":
		p.turning = nil
		if !t.moved {
			p.begin(at)
			p.press.released = true
			p.finish()
		}
	}
}

func (p *scenePanel) turnEye(turn, tilt float64) {
	eye := &p.here().eye
	eye.Turn = math.Remainder(eye.Turn+turn, 360)
	eye.Tilt = min(max(eye.Tilt+tilt, -highest), highest)
	p.stale = true
}

// zoomEye goes towards the middle of the view. Close to it, the middle moves ahead too, so
// that there is always a way on.
func (p *scenePanel) zoomEye(times float64) {
	if p.held != nil {
		return // or what the user drags would jump
	}
	eye := &p.here().eye
	distance := eye.Distance / times
	if distance < closest {
		way := eye.Place().Axis(2).Unit().Mul(-1)
		eye.Middle = eye.Middle.Add(way.Mul(closest - distance))
	}
	eye.Distance = min(max(distance, closest), farthest)
	p.stale = true
}

// moveEye moves the eye and what it looks at, by parts of the distance: to the right as the
// user sees it, up, and ahead on the ground.
func (p *scenePanel) moveEye(right, up, ahead float64) {
	if p.held != nil {
		return
	}
	eye := &p.here().eye
	sin, cos := math.Sincos(eye.Turn * math.Pi / 180)
	right, up, ahead = right*eye.Distance, up*eye.Distance, ahead*eye.Distance
	eye.Middle = eye.Middle.Add(api.Vec3{X: right*cos - ahead*sin, Y: up, Z: -right*sin - ahead*cos})
	p.stale = true
}

func (p *scenePanel) repaint()         { p.stale = true }
func (p *scenePanel) middle() api.Vec2 { return p.here().middle() }

func (p *scenePanel) zoomBy(times float64, at api.Vec2) {
	if p.eyeNow() != nil {
		p.zoomEye(times)
		return
	}
	p.here().zoomBy(times, at)
}

func (p *scenePanel) moveBy(by api.Vec2) {
	height := p.shown.bounds.H
	if p.eyeNow() == nil {
		p.here().moveBy(by)
	} else if height > 0 {
		p.moveEye(-by.X/height, 0, by.Y/height)
	}
}

func (p *scenePanel) goBack() {
	here := p.here()
	if p.eyeNow() != nil {
		here.eye = home
	} else {
		here.look = nil
	}
}

// showAll looks at everything in the scene that is not hidden, when the game has said
// where that is.
func (p *scenePanel) showAll() {
	here, ui := p.here(), p.m.ui.Load()
	if !p.m.running.Get() || ui == nil {
		return
	}
	p.m.session().Measure(func(extent scene.Extent) {
		ui.Post(func() {
			switch {
			case p.eyeNow() == nil:
				here.show(extent.Screen)
			case extent.World != nil:
				see(&here.eye, extent.World.Min.Add(extent.World.Max).Mul(0.5), extent.World.Max.Sub(extent.World.Min).Length()/2)
			}
			p.stale = true
		})
	})
}

// showSelected looks at the selected entity, or at everything if there is none.
func (p *scenePanel) showSelected() {
	p.mu.Lock()
	var at *protocol.Placement
	if p.newest != nil {
		at = p.newest.Selected
	}
	p.mu.Unlock()
	switch {
	case at == nil || at.Entity != p.m.selected.Get():
		p.showAll()
	case p.eyeNow() == nil:
		if places := seenOf(at); len(places) > 0 {
			p.here().show(boundsOf(places))
		}
	case at.Outline != nil:
		see(&p.here().eye, at.Outline.Middle, at.Outline.Size)
	}
}

// seenOf returns the corners of what an entity shows on the game's screen, or where it is
// if it shows nothing. It is empty for what is behind the camera.
func seenOf(at *protocol.Placement) (places []api.Vec2) {
	if o := at.Outline; o != nil {
		for _, l := range o.Lines {
			places = append(places, l...)
		}
		if len(places) == 0 && o.Seen {
			places = []api.Vec2{o.At}
		}
		return places
	}
	for _, a := range at.Areas {
		for _, corner := range []api.Vec2{a.Min, {X: a.Max.X, Y: a.Min.Y}, a.Max, {X: a.Min.X, Y: a.Max.Y}} {
			places = append(places, at.Seen(corner))
		}
	}
	if len(places) == 0 {
		places = []api.Vec2{at.Seen(api.Vec2{})}
	}
	return places
}

// keyForEye does what a key means for the eye. It returns false for other keys.
func (p *scenePanel) keyForEye(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if modifiers.Meta || modifiers.Control || modifiers.Alt {
		return false
	}
	step := eyeStep
	if modifiers.Shift {
		step *= 4
	}
	switch key {
	case fluidui.KeyLeft:
		p.moveEye(-step, 0, 0)
	case fluidui.KeyRight:
		p.moveEye(step, 0, 0)
	case fluidui.KeyUp:
		p.moveEye(0, 0, step)
	case fluidui.KeyDown:
		p.moveEye(0, 0, -step)
	case fluidui.KeyE:
		p.moveEye(0, step, 0)
	case fluidui.KeyQ:
		p.moveEye(0, -step, 0)
	default:
		return false
	}
	return true
}

// see moves an eye so far away that it sees something of a size, from its middle to its
// farthest point.
func see(eye *scene.Eye, middle api.Vec3, size float64) {
	const away = 2.8 // just more than what shows all of a ball
	eye.Middle, eye.Distance = middle, min(max(away*size, 2), farthest)
}
