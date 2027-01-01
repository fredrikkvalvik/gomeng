package ui

import (
	"math"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const (
	curveHeight = 170 // of the large picture
	curveMargin = 16  // between that and the points
	curveSmall  = 3   // the same for the small one
	curvePoint  = 4   // half the size of a point
	curveReach  = 10  // how far from a point a click still means it
	curveEnds   = 0.02
	leastPoints = 1
	curveStep   = 4 // how far apart the places are that the line goes through
)

// curveElement is a curve as a small picture, and as a large one while it is open.
func curveElement(r row, f *field) fluidui.Element {
	var more []fluidui.Element
	if r.template.IsSet() {
		more = append(more, followButton(r, f))
	}
	line := faded(f.curve.row(r, more...), f.missing)
	if !r.open {
		return line
	}
	return fluidui.FlexColumn(line, f.curve.element()).Width(fluidui.Percent(100)).NoShrink()
}

// curveEditor shows a curve, and lets the user change it. It does not know what the curve
// is for: change takes a new one. It is for the UI thread, except for show.
type curveEditor struct {
	m        *workbench
	id       elementID
	name     string
	change   func(api.Curve) error // it shows what is wrong
	readOnly bool

	open  bool // the large picture is there; guarded by the model's mu
	curve *fluidui.Property[api.Curve]
	at    *fluidui.Property[int] // the selected point, or -1

	stale bool
	size  fluidui.Rect
	view  curveView
	drag  *curveDrag
}

// curveDrag is a point that the user drags.
type curveDrag struct {
	curve api.Curve // as it would be now
	view  curveView // when the drag began, so that a point does not run from the pointer
	from  api.Vec2
	moved bool
}

func newCurveEditor(m *workbench, id elementID, name string, change func(api.Curve) error) *curveEditor {
	return &curveEditor{m: m, id: id, name: name, change: change, curve: fluidui.NewProperty(api.Curve(nil)), at: fluidui.NewProperty(-1)}
}

// show takes over a curve, on any goroutine.
func (c *curveEditor) show(curve api.Curve) { c.curve.Set(curve) }

// now returns the points to show, also for an empty curve, which goes from 0 to 1.
func (c *curveEditor) now() api.Curve {
	if c.drag != nil {
		return c.drag.curve
	}
	return orStraight(c.curve.Get())
}

func orStraight(curve api.Curve) api.Curve {
	if len(curve) == 0 {
		return api.Curve{{}, {At: 1, Value: 1}}
	}
	return curve
}

// curveView is which values fit in a picture: all those of a curve.
type curveView struct {
	low, high float64
	bounds    fluidui.Rect // where low and high, and the times 0 and 1, are
}

func viewOfCurve(curve api.Curve, size fluidui.Rect, margin float64) curveView {
	v := curveView{low: math.Inf(1), high: math.Inf(-1)}
	for _, p := range curve {
		v.low, v.high = min(v.low, p.Value), max(v.high, p.Value)
	}
	if v.low == v.high {
		v.low, v.high = v.low-1, v.high+1
	}
	v.bounds = fluidui.Rect{X: size.X + margin, Y: size.Y + margin, W: max(size.W-2*margin, 1), H: max(size.H-2*margin, 1)}
	return v
}

func (v curveView) place(at, value float64) [2]float64 {
	return [2]float64{v.bounds.X + at*v.bounds.W, v.bounds.Y + (v.high-value)/(v.high-v.low)*v.bounds.H}
}

// point returns the time and the value at a place, both rounded so far that nobody sees it.
func (v curveView) point(x, y float64) api.CurvePoint {
	at := min(max((x-v.bounds.X)/v.bounds.W, 0), 1)
	if at < curveEnds {
		at = 0
	} else if at > 1-curveEnds {
		at = 1
	}
	step := math.Pow(10, math.Floor(math.Log10(v.high-v.low))-2)
	value := v.high - (y-v.bounds.Y)/v.bounds.H*(v.high-v.low)
	return api.CurvePoint{At: rounded(at, 0.01), Value: rounded(value, step)}
}

// rounded returns the closest number of steps, as the shortest number that means it.
func rounded(v, step float64) float64 {
	short, err := strconv.ParseFloat(strconv.FormatFloat(math.Round(v/step)*step, 'g', 10, 64), 64)
	if err != nil {
		return v
	}
	return short
}

// line returns the places that the curve goes through.
func (v curveView) line(curve api.Curve) (line [][2]float64) {
	steps := int(v.bounds.W/curveStep) + 1
	var times []float64
	for i := range steps + 1 {
		times = append(times, float64(i)/float64(steps))
	}
	for _, p := range curve {
		times = append(times, p.At, math.Nextafter(p.At, 0)) // where it can jump
	}
	slices.Sort(times)
	for _, t := range times {
		at := v.place(t, curve.At(t))
		if last := len(line) - 1; last > 0 && isStraight(line[last-1], line[last], at) {
			line = line[:last] // many short parts would show where they meet
		}
		line = append(line, at)
	}
	return line
}

// isStraight says if a line over b goes from a to c without a bend that one can see.
func isStraight(a, b, c [2]float64) bool {
	const seen = 0.01
	return math.Abs((b[0]-a[0])*(c[1]-a[1])-(b[1]-a[1])*(c[0]-a[0])) < seen
}

// row is the small picture, which opens and closes the large one below it.
func (c *curveEditor) row(r row, more ...fluidui.Element) fluidui.Element {
	small := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		curve := orStraight(c.curve.Get())
		r.Stroke(viewOfCurve(curve, bounds, curveSmall).line(curve), 1.5, r.Theme.Chart[1])
	}).Height(fluidui.Px(rowHeight)).Grow(1)
	small = bind(small, c.curve, fluidui.Target[api.Curve]{
		Name: "curve", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, api.Curve) error { return nil }, // it only has to be painted again
	})
	picture := fluidui.FlexRow(describedAs(wideButton(c.id+"/open", c.name, c.toggle), r.comment), small).Grow(1).Basis(fluidui.Px(0)).Height(fluidui.Px(rowHeight))
	return lineOf(r, append([]fluidui.Element{rowLabel(c.m, r), picture}, more...)...)
}

func (c *curveEditor) toggle() {
	c.m.mu.Lock()
	c.open = !c.open
	c.m.mu.Unlock()
	c.m.refresh()
}

func (c *curveEditor) pictureID() elementID { return c.id + "/curve" }

// element is the large picture, with what can be done to it.
func (c *curveEditor) element() fluidui.Element {
	surface := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Paint: c.paint, Pointer: onSurface(c.pointer), Key: c.key,
	}).ID(string(c.pictureID())).AccessibleName("Curve of " + c.name).Height(fluidui.Px(curveHeight)).Width(fluidui.Percent(100))
	surface = inFrames(surface, func(*fluidui.UI) bool { return c.stale }, nil)
	surface = bind(surface, c.curve, fluidui.Target[api.Curve]{
		Name: "curve", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, api.Curve) error { c.stale = true; return nil },
	})
	parts := []fluidui.Element{surface}
	if !c.readOnly {
		hasOne := fluidui.Computed2(c.curve, c.at, func(curve api.Curve, at int) bool { return at >= 0 && at < len(orStraight(curve)) })
		mayGo := fluidui.Computed2(c.curve, c.at, func(curve api.Curve, at int) bool {
			return at >= 0 && at < len(orStraight(curve)) && len(orStraight(curve)) > leastPoints
		})
		shapes := fluidui.NewDropdownMenu("", fluidui.DropdownMenuProps{Variant: fluidui.Ghost, Options: curveShapeOptions(), OnAction: c.reshape}).
			ID(string(c.id+"/shapes")).Icon("shapes").AccessibleName("Shapes for "+c.name).WithTooltip("Ready-made shapes").WithTooltipOptions(tips).Size(40, rowHeight)
		parts = append(parts, fluidui.FlexRow(
			shapes,
			fluidui.FlexRow().Grow(1),
			iconButton(c.id+"/corner", lucide.Spline, "Smooth or corner", c.switchCorner).AccessibleName("Smooth or corner in "+c.name).BindEnabled(hasOne),
			iconButton(c.id+"/delete", lucide.Trash, "Delete the point", c.deletePoint).AccessibleName("Delete the point of "+c.name).BindEnabled(mayGo),
		).Gap(space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink())
	}
	return fluidui.FlexColumn(parts...).Gap(space).Padding(space, 2*space).Width(fluidui.Percent(100)).NoShrink()
}

func (c *curveEditor) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	curve := c.now()
	c.stale, c.size = false, fluidui.Rect{W: bounds.W, H: bounds.H}
	c.view = viewOfCurve(curve, c.size, curveMargin)
	if c.drag != nil { // it gets larger to keep the point in sight, but never smaller
		c.view.low, c.view.high = min(c.view.low, c.drag.view.low), max(c.view.high, c.drag.view.high)
	}
	r.Fill(bounds, 4, r.Theme.Muted)
	view := c.view
	view.bounds.X, view.bounds.Y = view.bounds.X+bounds.X, view.bounds.Y+bounds.Y
	level := func(value, side float64) {
		left, right := view.place(0, value), view.place(1, value)
		r.Stroke([][2]float64{left, right}, 1, r.Theme.Border)
		r.Text(fluidui.Rect{X: left[0], Y: left[1] + side*curveMargin/2 - curveMargin/2 + 2, W: view.bounds.W, H: curveMargin - 4}, formatFloat(value), 10, 400, r.Theme.MutedForeground, false)
	}
	level(view.high, -1)
	level(view.low, 1)
	if view.low < 0 && view.high > 0 {
		level(0, -1)
	}
	r.Stroke(view.line(curve), 2, r.Theme.Chart[1])
	for i, p := range curve {
		at, size, ink := view.place(p.At, p.Value), float64(curvePoint), r.Theme.Background
		if i == c.at.Get() {
			ink, size = r.Theme.Chart[1], size+1
		}
		round := size
		if p.Corner {
			round = 0
		}
		box := fluidui.Rect{X: at[0] - size, Y: at[1] - size, W: 2 * size, H: 2 * size}
		r.Fill(box, round, ink)
		r.Border(box, round, 1.5, r.Theme.Chart[1])
	}
	if at := c.at.Get(); c.drag != nil && at < len(curve) {
		where := view.place(curve[at].At, curve[at].Value)
		paintLabel(r, bounds, api.Vec2{X: where[0] - bounds.X, Y: where[1] - bounds.Y}, formatFloat(curve[at].At)+", "+formatFloat(curve[at].Value))
	}
}

// pointAt returns the point that is closest to a place, or -1 if none is close.
func (c *curveEditor) pointAt(x, y float64) int {
	found, best := -1, float64(curveReach)
	for i, p := range c.now() {
		at := c.view.place(p.At, p.Value)
		if away := math.Hypot(at[0]-x, at[1]-y); away < best {
			found, best = i, away
		}
	}
	return found
}

// arrange works out where the curve is, because the pointer can come before the first paint.
func (c *curveEditor) arrange() {
	if size, ok := c.m.sizeOnScreen(c.pictureID()); ok && size != c.size {
		c.size, c.stale = size, true
		c.view = viewOfCurve(c.now(), size, curveMargin)
	}
}

func (c *curveEditor) pointer(event surfaceEvent) {
	if c.readOnly {
		return
	}
	c.arrange()
	switch {
	case event.phase == pointerDown:
		at := c.pointAt(event.X, event.Y)
		if c.m.clicks.isDouble(string(c.id)) && at < 0 {
			c.add(c.view.point(event.X, event.Y))
			return
		}
		c.choose(at)
		if at >= 0 {
			c.drag = &curveDrag{curve: slices.Clone(c.now()), view: c.view, from: event.Vec2}
		}
	case c.drag == nil:
	case event.phase == pointerCancel:
		c.putBack()
	default:
		c.pull(event.X, event.Y)
		if event.phase == pointerUp {
			c.letGo()
		}
	}
}

func (c *curveEditor) choose(at int) {
	c.at.Set(at)
	c.stale = true
}

// pull moves the point that is held. It stays between those next to it.
func (c *curveEditor) pull(x, y float64) {
	d, i := c.drag, c.at.Get()
	if !d.moved && math.Hypot(x-d.from.X, y-d.from.Y) < clickSlack {
		return
	}
	d.moved, c.stale = true, true
	p := d.view.point(x, y)
	if i > 0 {
		p.At = max(p.At, d.curve[i-1].At)
	}
	if i+1 < len(d.curve) {
		p.At = min(p.At, d.curve[i+1].At)
	}
	d.curve[i].At, d.curve[i].Value = p.At, p.Value
	c.m.tryOut(func() { _ = c.change(slices.Clone(d.curve)) })
}

// letGo makes one edit of a drag.
func (c *curveEditor) letGo() {
	d := c.drag
	c.drag, c.stale = nil, true
	if d.moved {
		c.set(d.curve)
	}
	c.m.endTry()
}

func (c *curveEditor) putBack() bool {
	d := c.drag
	c.drag, c.stale = nil, true
	if d != nil && d.moved {
		c.m.tryOut(func() { _ = c.change(c.curve.Get()) })
	}
	c.m.endTry()
	return d != nil
}

func (c *curveEditor) set(curve api.Curve) {
	if !slices.Equal(curve, c.now()) {
		_ = c.change(curve) // it shows the error
	}
}

// add puts a point in, and selects it.
func (c *curveEditor) add(p api.CurvePoint) {
	curve := slices.Clone(c.now())
	at := 0
	for at < len(curve) && curve[at].At <= p.At {
		at++
	}
	c.set(slices.Insert(curve, at, p))
	c.choose(at)
}

func (c *curveEditor) deletePoint() {
	curve, at := slices.Clone(c.now()), c.at.Get()
	if at < 0 || at >= len(curve) || len(curve) <= leastPoints {
		return
	}
	c.set(slices.Delete(curve, at, at+1))
	c.choose(-1)
}

func (c *curveEditor) switchCorner() {
	if curve, at := slices.Clone(c.now()), c.at.Get(); at >= 0 && at < len(curve) {
		curve[at].Corner = !curve[at].Corner
		c.set(curve)
		_ = c.m.ui.Load().Focus(string(c.pictureID())) // so that the keys go on being for the point
	}
}

func (c *curveEditor) key(key fluidui.Key, _ fluidui.Modifiers) bool {
	switch key {
	case fluidui.KeyEscape:
		return c.putBack()
	case fluidui.KeyBackspace, fluidui.KeyDelete:
		if !c.readOnly && c.drag == nil {
			c.deletePoint()
		}
		return true
	}
	return false
}

// curveShapes are the ready-made curves, by the names that the functions of package script
// have. They go from 0 to 1.
var curveShapes = []struct {
	name  string
	curve api.Curve
}{
	{"Linear", api.Curve{{}, {At: 1, Value: 1}}},
	{"EaseIn", api.Curve{{}, {At: 0.5, Value: 0.125}, {At: 1, Value: 1}}},
	{"EaseOut", api.Curve{{}, {At: 0.5, Value: 0.875}, {At: 1, Value: 1}}},
	{"EaseInOut", api.Curve{{}, {At: 0.25, Value: 0.0625}, {At: 0.75, Value: 0.9375}, {At: 1, Value: 1}}},
	{"Overshoot", api.Curve{{}, {At: 0.6, Value: 1.1}, {At: 1, Value: 1}}},
	{"There and back", api.Curve{{}, {At: 0.5, Value: 1}, {At: 1}}},
}

func curveShapeOptions() (options []fluidui.SelectOption) {
	for _, s := range curveShapes {
		options = append(options, fluidui.SelectOption{Value: s.name, Label: s.name})
	}
	return options
}

// reshape takes a ready-made curve, from the first value of this one to its last. If those
// are the same, it goes to the value that is furthest away.
func (c *curveEditor) reshape(name string) {
	curve := c.now()
	from, to := curve[0].Value, curve[len(curve)-1].Value
	for _, p := range curve {
		if from == curve[len(curve)-1].Value && math.Abs(p.Value-from) > math.Abs(to-from) {
			to = p.Value
		}
	}
	if from == to {
		to = from + 1
	}
	for _, s := range curveShapes {
		if s.name == name {
			made := slices.Clone(s.curve)
			for i := range made {
				made[i].Value = rounded(from+made[i].Value*(to-from), math.Pow(10, math.Floor(math.Log10(math.Abs(to-from)))-4))
			}
			c.set(made)
			c.choose(-1)
		}
	}
}
