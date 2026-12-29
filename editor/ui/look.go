package ui

import (
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	// turnSpeed is how many degrees the eye turns for each point that the pointer moves.
	turnSpeed = 0.4
	// zoomStep is how much of the distance goes away with a key.
	zoomStep = 0.2
	// eyeStep is how much of the distance a key moves the eye.
	eyeStep = 0.05
	// closest and farthest are how far from the middle the eye can be, in metres.
	closest, farthest = 0.2, 1000
	// highest is how steep the eye can look down, and up from below. At 90 degrees, there
	// would be no ahead.
	highest = 89
)

// home is where the eye begins.
var home = scene.Eye{Middle: api.Vec3{Y: 1}, Turn: 30, Tilt: 25, Distance: 14}

// looking is the user's own eye in the 3D world of a scene. It never changes the scene.
type looking struct {
	eye   scene.Eye
	scene string // that it looks at
	from  api.Vec2
	moved bool // it is a drag, not a click
	down  bool
}

func in3D(entities []session.Entity) bool {
	for _, e := range entities {
		if e.Is3D {
			return true
		}
	}
	return false
}

// eyeButtons switch between the user's own eye and the game's camera.
func eyeButtons(m *model) []fluidui.Element {
	return []fluidui.Element{
		iconButton("look-around", "box", "Look around in 3D", func() { m.ownEye.Set(true) }).
			BindVisible(fluidui.Computed2(m.has3D, m.ownEye, func(some, own bool) bool { return some && !own })),
		iconButton("look-as-player", "camera", "See what the player sees", func() { m.ownEye.Set(false) }).
			BindVisible(fluidui.Computed2(m.has3D, m.ownEye, func(some, own bool) bool { return some && own })),
	}
}

// eyeNow returns the user's own eye, or nil while the game's camera shows the scene. That
// is always so while the game plays.
func (p *scenePanel) eyeNow() *scene.Eye {
	if !p.m.has3D.Get() || !p.m.ownEye.Get() || p.m.playing.Get() {
		return nil
	}
	if file := p.m.sceneFile.Get(); p.look.scene != file {
		p.look = looking{eye: home, scene: file}
	}
	eye := p.look.eye
	return &eye
}

// lookWith handles the mouse for the eye: a drag turns it, and a click selects. On a grip,
// a drag is for that.
func (p *scenePanel) lookWith(phase string, in, at api.Vec2) {
	l := &p.look
	switch {
	case phase == "down" && p.grab(in, at):
	case phase == "move" && !l.down:
		p.hover(in)
	case phase == "down":
		l.from, l.moved, l.down = in, false, true
	case !l.down:
	case phase == "move":
		by := api.Vec2{X: in.X - l.from.X, Y: in.Y - l.from.Y}
		if !l.moved && math.Hypot(by.X, by.Y) < clickSlack {
			return
		}
		l.moved, l.from = true, in
		p.turnEye(-by.X*turnSpeed, by.Y*turnSpeed)
	case phase == "up":
		l.down = false
		if !l.moved {
			p.begin(at)
			p.press.released = true
			p.finish()
		}
	}
}

func (p *scenePanel) turnEye(turn, tilt float64) {
	eye := &p.look.eye
	eye.Turn = math.Remainder(eye.Turn+turn, 360)
	eye.Tilt = min(max(eye.Tilt+tilt, -highest), highest)
	p.stale = true
}

func (p *scenePanel) zoomEye(times float64) {
	if p.held != nil {
		return // or what the user drags would jump
	}
	eye := &p.look.eye
	eye.Distance = min(max(eye.Distance*times, closest), farthest)
	p.stale = true
}

// moveEye moves the eye and what it looks at, by parts of the distance: to the right as the
// user sees it, up, and ahead on the ground.
func (p *scenePanel) moveEye(right, up, ahead float64) {
	if p.held != nil {
		return
	}
	eye := &p.look.eye
	sin, cos := math.Sincos(eye.Turn * math.Pi / 180)
	right, up, ahead = right*eye.Distance, up*eye.Distance, ahead*eye.Distance
	eye.Middle = eye.Middle.Add(api.Vec3{X: right*cos - ahead*sin, Y: up, Z: -right*sin - ahead*cos})
	p.stale = true
}

// newEyeGestures returns what the gestures for the eye go to: two fingers on a touchpad
// move it, and a pinch, a wheel, or two fingers with Command or Control zoom. It lies
// behind the picture, because only a PanZoom is told about a pinch.
func (p *scenePanel) newEyeGestures() fluidui.Element {
	return fluidui.NewPanZoom(fluidui.PanZoomOptions{
		MinZoom: closest / farthest, MaxZoom: farthest / closest, Background: fluidui.FlowBackgroundNone,
		OnViewportChange: func(v flow.Viewport) {
			switch height := p.shown.bounds.H; {
			case v == flow.Viewport{Zoom: 1}:
				return // it is the answer to the lines below
			case p.eyeNow() == nil:
			case v.Zoom != 1:
				p.zoomEye(1 / v.Zoom)
			case height > 0:
				p.moveEye(-v.X/height, 0, v.Y/height)
			}
			p.gestures.SetViewport(flow.Viewport{Zoom: 1}) // so that the next one starts afresh
		},
	}).Into(&p.gestures).Grow(1).Width(fluidui.Percent(100))
}

// text zooms with + and -. Where those are depends on the keyboard, and a Key does not
// know that.
func (p *scenePanel) text(text string, _ fluidui.Modifiers) {
	if p.eyeNow() == nil {
		return
	}
	switch text {
	case "+", "=": // on many keyboards, = is + without Shift
		p.zoomEye(1 - zoomStep)
	case "-", "_":
		p.zoomEye(1 / (1 - zoomStep))
	}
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
	case fluidui.KeyF:
		p.lookAtSelected()
	default:
		return false
	}
	return true
}

// lookAtSelected moves the eye to the selected entity, as far away as shows all of it.
// Without one, it goes back to where it began.
func (p *scenePanel) lookAtSelected() {
	if p.eyeNow() == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	eye := &p.look.eye
	p.stale = true
	if p.newest == nil || p.newest.Selected == nil || p.newest.Selected.Outline == nil {
		*eye = home
		return
	}
	at := p.newest.Selected.Outline
	eye.Middle, eye.Distance = at.Middle, min(max(3.5*at.Size, 2), farthest)
}
