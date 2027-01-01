package ui

import (
	"cmp"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// numberDrag is a press on a number in the inspector. It is a click until the pointer has
// moved sideways.
type numberDrag struct {
	f         *field
	i         int // the input
	x, y      float64
	modifiers fluidui.Modifiers
	moved     bool
	limits    api.Limits
	whole     bool
	speed     float64   // how much a point on the screen is
	step      float64   // how far apart the numbers are where it can stop; beginDrag takes the speed without one
	was       api.Value // the field's own value when it began, without a kind if it had none
	from, now float64
	tiles     *scene.Tilemap // what resize began with, if it is the size of a map
	slider    *sliderTrack   // what is dragged, if it is not the number itself
}

// sliderTrack is where a slider is in the window, and the numbers at its ends.
type sliderTrack struct {
	left, width float64
	low, high   float64
}

const (
	// speedOfZero is the speed for a number that is 0 and says nothing about its size.
	speedOfZero = 0.1
	// slowestWhole keeps small whole numbers from running away: 10 points for each.
	slowestWhole = 0.1
	// mostWhole is the largest whole number that a float64 holds exactly.
	mostWhole = 1 << 53
)

var sideways = fluidui.CursorEWResize

// speedFor returns how much a number changes for each point that the pointer moves: about a
// hundredth of it, as 1, 2 or 5 with zeros.
func speedFor(size float64) float64 {
	if size == 0 {
		return speedOfZero
	}
	step := stepFor(size / 100)
	for _, times := range []float64{5, 2} {
		if step*times <= size/100*(1+1e-9) {
			return step * times
		}
	}
	return step
}

// limitsOf returns the limits of a field.
func limitsOf(known api.FieldShape) api.Limits {
	limits := api.NoLimits()
	if known.Limits != nil {
		limits = *known.Limits
	}
	if known.Shape.Kind == api.KindInt {
		least, most := data.WholeLimits(known.Shape)
		limits.Least, limits.Most = max(limits.Least, float64(least)), min(limits.Most, float64(most))
	}
	return limits
}

// nextNumber returns the number some steps from another, for the arrow keys. A step is 1, or about
// a tenth of what lies between the limits if that is less. It stops at the limits, and one that is
// outside of them can only come back.
func nextNumber(from, steps float64, limits api.Limits) float64 {
	step, least := 1.0, limits.Least
	if between := limits.Most - least; between > 0 && between < 10 && !limits.Whole {
		step = math.Pow(10, math.Floor(math.Log10(between))-1)
	}
	to := from + steps*step
	switch {
	case limits.Whole:
		to = math.Round(to)
	case step < 1:
		to = rounded(to, step/1e6) // or 0.1 gets many digits
	}
	if limits.Above {
		least += step
	}
	if steps > 0 {
		return max(min(to, max(limits.Most, from)), least)
	}
	return min(max(to, min(least, from)), limits.Most)
}

// letDrag lets the user drag input i, which w shows. While it has the focus, the mouse is for
// its text.
func (f *field) letDrag(w *fluidui.Widget, i int) {
	w.CursorOverride = &sideways
	w.OnPointer = func(event fluidui.PointerEvent) bool {
		m, in := f.model, f.inputs[i]
		x, y := m.ui.Load().PointerPosition()
		switch event.Phase {
		case fluidui.PointerPress:
			if !in.entered {
				return false
			}
			in.entered = false
			m.holdNumber(&numberDrag{f: f, i: i, x: x, y: y, modifiers: event.Modifiers})
		case fluidui.PointerMove:
			m.dragNumber(x)
		case fluidui.PointerRelease:
			m.dragNumber(x)
			m.letGoOfNumber()
		case fluidui.PointerCancel:
			m.putBackNumber()
		}
		return true
	}
}

// sliderOf returns where the slider of a field begins and ends. Only a number with both a lowest
// and a highest value has one.
func sliderOf(known api.FieldShape) (low, high float64) {
	limits, number := known.Limits, known.Shape.Kind == api.KindInt || known.Shape.Kind == api.KindFloat
	if !number || limits == nil || math.IsInf(limits.Least, 0) || math.IsInf(limits.Most, 0) {
		return 0, 0
	}
	return limits.Least, limits.Most
}

// stepOf returns how far apart the numbers of a slider are: it has some hundreds of them.
func stepOf(r row) float64 {
	step := math.Pow(10, math.Floor(math.Log10(r.high-r.low))-2)
	if r.kind == intRow {
		step = max(step, 1)
	}
	return step
}

// sliderElement is a knob for a number, between its lowest and its highest value. A drag of it is
// a numberDrag, and a key makes an edit at once.
func sliderElement(r row, f *field) fluidui.Element {
	in, step := f.inputs[0], stepOf(r)
	slider := fluidui.NewSlider(fluidui.SliderProps{
		Min: r.low, Max: r.high, Step: step,
		OnCommit: func(to float64) { f.commitSlider(to, step) },
	}).ID(string(r.key + "/slider")).AccessibleName("Knob of " + r.label).Grow(1).Basis(fluidui.Px(0)).MinWidth(fluidui.Px(leastNumber))
	slider.Widget.OnPointer = func(event fluidui.PointerEvent) bool {
		m := f.model
		x, y := m.ui.Load().PointerPosition()
		switch event.Phase {
		case fluidui.PointerPress:
			d := &numberDrag{f: f, x: x, y: y, step: step, slider: &sliderTrack{x - event.X, event.Bounds.W, r.low, r.high}}
			m.holdNumber(d)
			f.beginDrag(d)
			m.dragNumber(x)
		case fluidui.PointerMove:
			m.dragNumber(x)
		case fluidui.PointerRelease:
			m.dragNumber(x)
			m.letGoOfNumber()
		case fluidui.PointerCancel:
			m.putBackNumber()
		}
		return true
	}
	shown := fluidui.Computed2(in.text, in.hint, func(text, hint string) string { return cmp.Or(text, hint) })
	return faded(looks(slider, shown, fluidui.Target[string]{
		Name: "number", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, text string) error {
			if v, err := parse(f.name, floatRow, text); err == nil { // or else the user is typing
				w.Value = min(max(v.Float, r.low), r.high)
			}
			return nil
		},
	}), f.missing)
}

// commitSlider gives a field the number that the user has moved its slider to with a key.
func (f *field) commitSlider(to, step float64) {
	d := &numberDrag{f: f, step: step}
	f.beginDrag(d)
	if d.now = d.stop(to); d.now != d.from {
		_ = f.put(f.dragTo(d), d.i) // it shows the error
	}
	f.end(d.i)
}

// numberAt returns the number for a place in the window.
func (s *sliderTrack) numberAt(x float64) float64 {
	const edge = 8 // half of the knob, as FluidUI draws it
	part := min(max((x-s.left-edge)/max(s.width-2*edge, 1), 0), 1)
	return s.low + part*(s.high-s.low)
}

// cover lies over everything while a number is held, or while the picker for a color is open on
// top of it. Otherwise a surface below the pointer, such as the scene, would take the drag and
// its release, and the cursor would change on the way.
func (m *workbench) cover() fluidui.Element {
	edge := fluidui.Px(0)
	all := fluidui.FlexRow().ID("cover").Absolute(edge, edge, edge, edge)
	m.covering = all.Widget
	return all
}

// holdNumber begins a drag, or ends it with nil.
func (m *workbench) holdNumber(d *numberDrag) {
	m.dragged = d
	m.setCover()
	if d == nil {
		m.colors.letGo() // if it was one of its numbers
	}
}

// setCover says what the cover does with the mouse now.
func (m *workbench) setCover() {
	m.covering.OnPointer, m.covering.CursorOverride = nil, nil // then it is not there for the mouse
	switch {
	case m.dragged != nil:
		m.covering.OnPointer = func(fluidui.PointerEvent) bool { return true }
		m.covering.CursorOverride = &sideways
	case m.colors.open.Get():
		m.covering.OnPointer = m.colors.outside
	}
}

// pointed notes that input i got the focus. FluidUI gives it that right before the press.
func (f *field) pointed(ui *fluidui.UI, w *fluidui.Widget, i int) {
	w.CursorOverride = nil
	f.inputs[i].entered = true
	ui.Post(func() { f.inputs[i].entered = false })
}

// dragNumber shows the number for where the pointer is now.
func (m *workbench) dragNumber(x float64) {
	d := m.dragged
	if d == nil {
		return
	}
	if !d.moved {
		if math.Abs(x-d.x) < clickSlack {
			return
		}
		d.x += math.Copysign(clickSlack, x-d.x) // so that it does not begin with a jump
		m.ui.Load().Blur()
		d.f.beginDrag(d)
	}
	if d.f.outdated(d) {
		m.putBackNumber()
		return
	}
	to := d.from + (x-d.x)*d.speed
	if d.slider != nil {
		to = d.slider.numberAt(x)
	}
	if to = d.stop(to); to != d.now {
		d.now = to
		v := d.f.dragTo(d)
		m.tryOut(func() { _ = d.f.put(v, d.i) })
	}
}

// letGoOfNumber makes one edit of a drag. A press without one is a click in the text.
func (m *workbench) letGoOfNumber() {
	d := m.dragged
	if d == nil {
		return
	}
	if !d.moved {
		m.holdNumber(nil)
		ui := m.ui.Load()
		ui.PointerDownWithModifiers(d.x, d.y, d.modifiers)
		ui.PointerUp(d.x, d.y)
		return
	}
	if d.now == d.from || d.f.outdated(d) || d.f.put(d.f.dragTo(d), d.i) != nil { // it shows the error
		m.putBackNumber()
		return
	}
	m.holdNumber(nil)
	m.endTry()
	d.f.end(d.i)
}

// putBackNumber ends a drag without an edit. It returns false if there is none.
func (m *workbench) putBackNumber() bool {
	d := m.dragged
	if d == nil {
		return false
	}
	if d.moved {
		if d.now != d.from {
			m.tryOut(func() { _ = d.f.put(d.was, d.i) })
		}
		m.endTry()
		d.f.end(d.i)
	}
	m.holdNumber(nil)
	return d.moved
}

// beginDrag works out from what and how fast the number goes.
func (f *field) beginDrag(d *numberDrag) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inputs[d.i].editing = true
	d.moved, d.was, d.limits = true, f.value, f.limits
	d.whole = f.kind == intRow || f.limits.Whole
	now, start := f.numbersIn(f.current()), f.numbersIn(f.start)
	d.from = now[d.i]
	d.now = d.from
	size := math.Abs(d.from)
	for _, other := range append(now, start...) { // a 0 is probably about as large as what is next to it
		if d.from == 0 {
			size = max(size, math.Abs(other))
		}
	}
	d.speed = speedFor(size)
	if d.whole {
		d.speed = max(d.speed, slowestWhole)
	}
	d.step = cmp.Or(d.step, d.speed)
}

// numbersIn returns the number for each input. What a value does not have is 0.
func (f *field) numbersIn(v api.Value) []float64 {
	numbers := make([]float64, len(f.inputs))
	v = inFloats(v)
	if f.kind.numbers() == 0 {
		numbers[0] = v.Float
		return numbers
	}
	for i := range min(len(numbers), len(v.List)) {
		numbers[i] = v.List[i].Float
	}
	return numbers
}

// stop returns the closest number that the field can have and that is short to read.
func (d *numberDrag) stop(to float64) float64 {
	step, least, most := d.step, d.limits.Least, d.limits.Most
	if d.whole {
		step, least, most = max(step, 1), max(least, -mostWhole), min(most, mostWhole)
	}
	if math.Abs(to-d.from) < step/2 {
		return d.from // which can lie between two steps
	}
	if d.limits.Above {
		least += step
	}
	// A number that is outside already can stay there.
	return min(max(rounded(to, step), min(least, d.from)), max(most, d.from))
}

// outdated says if the value has changed in another way since the drag began. That of an
// entity changes with the drag, so there it is always false.
func (f *field) outdated(d *numberDrag) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.optional && format(f.value) != format(d.was)
}

// dragTo shows the number as text, and returns the field's value with it.
func (f *field) dragTo(d *numberDrag) api.Value {
	f.mu.Lock()
	defer f.mu.Unlock()
	number := valueOf(d.now)
	if f.kind == intRow {
		number = valueOf(int(d.now))
	}
	f.inputs[d.i].text.Set(format(number))
	return f.withNumber(d.i, number)
}
