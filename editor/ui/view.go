package ui

import (
	"fmt"
	"image"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/flow"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

const (
	// zoomStep is how much of what is seen goes away with a key or a button.
	zoomStep = 0.2
	// least and most are how many pixels of the display there can be for each pixel of
	// the game's screen, or of an image.
	least, most = 0.05, 64
)

// viewed is a surface that shows a part of something, and lets the user look at others. A
// place on the surface is in points, from its corner.
type viewed interface {
	zoomBy(times float64, at api.Vec2) // what is at a place stays there, if that can be
	moveBy(by api.Vec2)                // moves what is shown, in points
	middle() api.Vec2                  // of the surface
	showSelected()
	showAll()
	goBack() // to how it was at first
	repaint()
}

// viewControls has the gestures, keys and buttons that are the same for everything that is
// viewed. It is for the UI thread only.
type viewControls struct {
	m        *workbench
	id       elementID // of the surface
	of       viewed
	gestures *fluidui.PanZoom
	surface  *fluidui.Widget
	glass    *fluidui.Widget           // lies over that, see glass
	percent  *fluidui.Property[string] // how large things are; empty where that means nothing
	held     bool                      // Space is
	hand     *fluidui.Property[bool]   // the same for as long as the user wants, with a button
	dragged  *api.Vec2                 // where the pointer is while it drags the view, or nil
}

func newViewControls(m *workbench, id elementID, of viewed) *viewControls {
	return &viewControls{m: m, id: id, of: of, percent: fluidui.NewProperty(""), hand: fluidui.NewProperty(false)}
}

// around puts the controls on a surface. pointer gets what the pointer does on it and if Shift was
// down at a press, or is nil if the surface sees to that itself. in3D says if it shows a 3D world,
// and shown if there is anything to look at.
func (v *viewControls) around(surface fluidui.Element, pointer func(event surfaceEvent, shift bool), in3D, shown fluidui.Ref[bool]) fluidui.Element {
	v.surface = surface.Widget
	all, edge, free := fluidui.Px(0), fluidui.Px(space), fluidui.Length{}
	flat := fluidui.Computed(in3D, func(in3D bool) bool { return !in3D })
	hand := func(id elementID, variant fluidui.Variant, when bool) fluidui.Element {
		return iconButton(id, lucide.Hand, "Drag to move the view (or hold Space)", func() { v.hand.Set(!when); v.showHand() }).
			Variant(variant).BindVisible(fluidui.Computed(v.hand, func(on bool) bool { return on == when }))
	}
	buttons := v.onPicture(v.id+"/view",
		hand(v.id+"/hand", fluidui.Ghost, false), hand(v.id+"/hand/on", fluidui.Secondary, true),
		iconButton(v.id+"/out", lucide.Minus, "Zoom out (pinch, wheel or −)", func() { v.step(1 - zoomStep) }),
		fluidui.Button("").ID(string(v.id+"/percent")).BindText(v.percent).Variant(fluidui.Ghost).Size(64, rowHeight).
			AccessibleName("Fit in the window").WithTooltip("Fit in the window ("+v.m.nameOf(fitKeys)+")").WithTooltipOptions(tips).OnClick(v.back).BindVisible(flat),
		iconButton(v.id+"/home", lucide.House, "Go back to the start ("+v.m.nameOf(fitKeys)+")", v.back).BindVisible(in3D),
		iconButton(v.id+"/in", lucide.Plus, "Zoom in (pinch, wheel or +)", func() { v.step(1 / (1 - zoomStep)) }),
		iconButton(v.id+"/all", lucide.Maximize, "Show everything (Shift+F). F shows what is selected", v.of.showAll),
	).Align(fluidui.AlignCenter).Absolute(free, edge, edge, free).BindVisible(shown)
	parts := []fluidui.Element{v.newGestures(), surface.Absolute(all, all, all, all)}
	if pointer != nil {
		g := &glass{of: v, pointer: pointer}
		over := fluidui.FlexColumn().ID(string(v.glassID()))
		over.Widget.OnPointer = g.held
		over = inFrames(over, g.rests, nil)
		v.glass = over.Widget
		parts = append(parts, over.Absolute(all, all, all, all))
	}
	return fluidui.FlexColumn(append(parts, buttons)...).Grow(1).Width(fluidui.Percent(100))
}

// openView returns the preview if the user is in it, and else the view in the middle, which
// can be nil.
func (m *workbench) openView() *viewControls {
	if ui, preview := m.ui.Load(), m.shownEntry.controls; ui != nil && focusedIn(ui) == preview.id {
		return preview
	}
	return m.surface.view()
}

// inView makes a command for the view that is on screen.
func (m *workbench) inView(do func(*viewControls)) func() {
	return func() {
		if v := m.openView(); v != nil {
			do(v)
			v.of.repaint()
		}
	}
}

// viewAt returns the view that Space is for: the one that has the focus, or the one under
// the pointer while the focus is in the list of the surface. It can be nil.
func (m *workbench) viewAt(ui *fluidui.UI) *viewControls {
	at := focusedIn(ui)
	for _, v := range []*viewControls{m.surface.view(), m.shownEntry.controls} {
		if v != nil && (at == v.id || v.isUnder(ui) && (!at.IsSet() || at == m.surface.list)) {
			return v
		}
	}
	return nil
}

// holdView lets a drag move a view because Space is held, or none with nil.
func (m *workbench) holdView(v *viewControls) {
	if m.holding != nil {
		m.holding.hold(false)
	}
	if m.holding = v; v != nil {
		v.hold(true)
	}
}

func (v *viewControls) glassID() elementID { return v.id + "/glass" }

// isUnder says if the pointer is over the surface.
func (v *viewControls) isUnder(ui *fluidui.UI) bool {
	at := elementID(ui.Hovered())
	return at == v.id || at == v.glassID()
}

// surfacePhase says what the pointer does in a surfaceEvent.
type surfacePhase string

// The phases, as FluidUI names them.
const (
	pointerDown   surfacePhase = "down"
	pointerMove   surfacePhase = "move" // with or without the button
	pointerUp     surfacePhase = "up"
	pointerLeave  surfacePhase = "leave"  // without a place
	pointerCancel surfacePhase = "cancel" // something else has taken the pointer
)

// surfaceEvent is what the pointer does on a surface, and where.
type surfaceEvent struct {
	phase surfacePhase
	api.Vec2
}

// onSurface gives a surface what FluidUI tells it about the pointer.
func onSurface(pointer func(event surfaceEvent)) func(fluidui.SurfacePointer) {
	return func(e fluidui.SurfacePointer) { pointer(surfaceEvent{surfacePhase(e.Phase), api.Vec2{X: e.X, Y: e.Y}}) }
}

// glass lies over a surface and gets what the pointer does there, because FluidUI does not tell
// a surface which keys are down at a press. Nobody sees it, and the keys are still for the
// surface. A press and the drag after it come to held. Where the pointer rests is looked up in
// every frame: FluidUI paints the whole window again and again while a pointer rests on a custom
// element that takes what it does.
type glass struct {
	of      *viewControls
	pointer func(event surfaceEvent, shift bool)
	down    bool
	over    bool     // the pointer is on it, with no button down
	at      api.Vec2 // where it was then
}

// held is for a press, and for what the pointer does until the button is up.
func (g *glass) held(event fluidui.PointerEvent) bool {
	at := surfaceEvent{X: event.X, Y: event.Y}
	switch event.Phase {
	case fluidui.PointerPress:
		at.phase, g.down = pointerDown, true
		if ui := g.of.m.ui.Load(); ui != nil {
			ui.RestoreFocus(string(g.of.id))
		}
	case fluidui.PointerMove:
		at.phase = pointerMove
	case fluidui.PointerRelease:
		at.phase, g.down = pointerUp, false
	case fluidui.PointerCancel:
		at.phase, g.down = pointerCancel, false
	}
	g.pointer(at, event.Modifiers.Shift)
	return true
}

// rests tells the surface where the pointer is with no button down, if that is another place
// than in the last frame. It returns true if the surface may look different for it.
func (g *glass) rests(ui *fluidui.UI) bool {
	id := string(g.of.glassID())
	bounds, ok := ui.PartBounds(id, fluidui.Rect{})
	switch {
	case g.down:
		return false
	case !ok || ui.Hovered() != id:
		if !g.over {
			return false
		}
		g.over = false
		g.pointer(surfaceEvent{phase: pointerLeave}, false)
		return true
	}
	x, y := ui.PointerPosition()
	at := api.Vec2{X: x - bounds.X, Y: y - bounds.Y}
	if g.over && at == g.at {
		return false
	}
	g.over, g.at = true, at
	g.pointer(surfaceEvent{pointerMove, at}, false)
	return true
}

// onPicture is a row that can be read on top of any picture.
func (v *viewControls) onPicture(id elementID, inside ...fluidui.Element) fluidui.Element {
	return fluidui.FlexRow(inside...).ID(string(id)).Background(paint(fluidui.ColorBackground)).Border(1, paint(fluidui.ColorBorder)).Radius(6)
}

func (v *viewControls) back() { v.of.goBack(); v.of.repaint() }

// step zooms with a key or a button.
func (v *viewControls) step(times float64) { v.zoom(times, v.of.middle()) }

func (v *viewControls) zoom(times float64, at api.Vec2) {
	v.of.zoomBy(times, at)
	v.of.repaint()
}

func (v *viewControls) move(by api.Vec2) {
	v.of.moveBy(by)
	v.of.repaint()
}

// newGestures returns what the gestures go to: a pinch or a wheel zooms. Two fingers on a
// touchpad move on a Mac, and zoom with Command; elsewhere they are a wheel. It lies behind the
// picture, because only a PanZoom is told about a pinch.
func (v *viewControls) newGestures() fluidui.Element {
	still := flow.Viewport{Zoom: 1}
	return fluidui.NewPanZoom(fluidui.PanZoomOptions{
		MinZoom: 1e-3, MaxZoom: 1e3, Background: fluidui.FlowBackgroundNone,
		OnViewportChange: func(now flow.Viewport) {
			switch {
			case now == still:
				return // it is the answer to the line below
			case now.Zoom != 1:
				v.zoom(now.Zoom, api.Vec2{X: now.X / (1 - now.Zoom), Y: now.Y / (1 - now.Zoom)})
			default:
				v.move(api.Vec2{X: now.X, Y: now.Y})
			}
			v.gestures.SetViewport(still) // so that the next one starts afresh
		},
	}).Into(&v.gestures).Grow(1).Width(fluidui.Percent(100))
}

// hold says if Space is held, so that a drag moves the view whatever is under it.
func (v *viewControls) hold(on bool) {
	v.held = on
	v.showHand()
}

// showHand lets the pointer say if a drag moves the view.
func (v *viewControls) showHand() {
	var cursor *fluidui.Cursor
	if grab := fluidui.CursorGrab; v.held || v.hand.Get() {
		cursor = &grab
	}
	v.surface.CursorOverride = cursor
	if v.glass != nil {
		v.glass.CursorOverride = cursor
	}
}

// take lets the pointer drag the view from a place, until the button is up.
func (v *viewControls) take(at api.Vec2) { v.dragged = &at }

// drag moves the view if the pointer does that now. It returns false if the event is for
// the surface.
func (v *viewControls) drag(event surfaceEvent) bool {
	at := event.Vec2
	switch {
	case event.phase == pointerDown && (v.held || v.hand.Get()):
		v.dragged = &at
	case v.dragged == nil:
		return false
	case event.phase == pointerMove || event.phase == pointerUp:
		v.move(api.Vec2{X: at.X - v.dragged.X, Y: at.Y - v.dragged.Y})
		v.dragged = &at
	}
	if event.phase == pointerUp || event.phase == pointerCancel {
		v.dragged = nil
	}
	return true
}

// text zooms with + and -. Where those are depends on the keyboard, and a Key does not
// know that.
func (v *viewControls) text(text string, _ fluidui.Modifiers) {
	switch text {
	case "+", "=": // on many keyboards, = is + without Shift
		v.step(1 / (1 - zoomStep))
	case "-", "_":
		v.step(1 - zoomStep)
	}
}

// key does what a key means for every view. It returns false for other keys.
func (v *viewControls) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if key != fluidui.KeyF || modifiers.Meta || modifiers.Control || modifiers.Alt {
		return false
	}
	if modifiers.Shift {
		v.of.showAll()
	} else {
		v.of.showSelected()
	}
	v.of.repaint()
	return true
}

// flatView is the part of something flat that a surface shows: of the game's screen, or of
// an image.
type flatView struct {
	look    *scene.Look // nil until the user looks somewhere
	first   *scene.Look // what it shows until then, or nil for the whole
	whole   scene.Look  // shows all of it, as large as fits
	space   image.Point // of the surface, in pixels of the display
	density float64     // how many of those there are for each point
}

func (f *flatView) now() scene.Look {
	if f.look != nil {
		return *f.look
	}
	return f.begin()
}

// begin returns the look before the user looks somewhere.
func (f *flatView) begin() scene.Look {
	if f.first != nil {
		return *f.first
	}
	return f.whole
}

func (f *flatView) percent() string { return fmt.Sprintf("%.0f%%", 100*f.now().Scale) }

func (f *flatView) middle() api.Vec2 {
	return api.Vec2{X: float64(f.space.X) / 2 / f.density, Y: float64(f.space.Y) / 2 / f.density}
}

// limited returns a scale that a view can have.
func (f *flatView) limited(scale float64) float64 {
	return min(max(scale, min(least, f.whole.Scale)), max(most, f.whole.Scale))
}

// from returns how far a place on the surface is from its middle, in what is shown.
func (f *flatView) from(at api.Vec2, look scene.Look) api.Vec2 {
	middle, times := f.middle(), f.density/look.Scale
	return api.Vec2{X: (at.X - middle.X) * times, Y: (at.Y - middle.Y) * times}
}

func (f *flatView) zoomBy(times float64, at api.Vec2) {
	if f.whole.Scale == 0 {
		return // nobody has seen it yet
	}
	was := f.now()
	now := scene.Look{Scale: f.limited(was.Scale * times)}
	before, after := f.from(at, was), f.from(at, now)
	now.Middle = api.Vec2{X: was.Middle.X + before.X - after.X, Y: was.Middle.Y + before.Y - after.Y}
	f.look = &now
}

func (f *flatView) moveBy(by api.Vec2) {
	if f.whole.Scale == 0 {
		return
	}
	now := f.now()
	times := f.density / now.Scale
	now.Middle = api.Vec2{X: now.Middle.X - by.X*times, Y: now.Middle.Y - by.Y*times}
	f.look = &now
}

// show looks at an area, or only goes to a place if that is all it is.
func (f *flatView) show(area scene.Rect) {
	if f.whole.Scale == 0 {
		return
	}
	now := scene.LookAt(area, f.space)
	now.Scale = f.limited(now.Scale)
	if area.Min == area.Max {
		now.Scale = f.now().Scale
	}
	f.look = &now
}

// placed returns where a look puts things on the surface.
func (f *flatView) placed(look scene.Look) placedPicture {
	if look.Scale == 0 {
		return placedPicture{}
	}
	return placedPicture{
		bounds: fluidui.Rect{W: float64(f.space.X) / f.density, H: float64(f.space.Y) / f.density},
		scale:  look.Scale / f.density,
		pan:    look.Corner(f.space),
	}
}

// boundsOf returns the smallest area around some places. There must be one.
func boundsOf(places []api.Vec2) scene.Rect {
	all := scene.Rect{Min: places[0], Max: places[0]}
	for _, p := range places {
		all.Min = api.Vec2{X: math.Min(all.Min.X, p.X), Y: math.Min(all.Min.Y, p.Y)}
		all.Max = api.Vec2{X: math.Max(all.Max.X, p.X), Y: math.Max(all.Max.Y, p.Y)}
	}
	return all
}
