package ui

import (
	"image/color"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const (
	colorPickerID elementID = "color-picker"
	colorCodeID             = colorPickerID + "/code"
	colorPadsID             = colorPickerID + "/pads"

	pickerWidth  = 280
	pickerAround = 12 // between its edge and what is in it
	pickerGap    = 8
	padMargin    = 5 // FluidUI leaves this around what is in a pad
	fromEdge     = 8 // how close the picker gets to the edge of the window
)

// The pads are the parts of the picker of FluidUI, by the end of their IDs.
const (
	colorPad    = ":sv"
	huePad      = ":hue"
	opacityPad  = ":alpha"
	padsHexText = ":hex" // which is left out, because our text fields work in another way
)

// colorPads is what a screen reader calls them.
var colorPads = map[string]string{colorPad: "Saturation and brightness", huePad: "Hue strip", opacityPad: "Opacity strip"}

// colorWay is a way to write a color as numbers.
type colorWay string

const (
	rgbaWay colorWay = "rgba"
	hslaWay colorWay = "hsla"
)

var (
	colorWays       = []colorWay{rgbaWay, hslaWay}
	colorWaySetting = settings.New("colors.numbers", rgbaWay, "How a color is written in numbers: rgba or hsla", settings.AnyFile, settings.OneOf(colorWays...))
	colorSettings   = settings.List{colorWaySetting}
)

// colorNumbers are the names of the numbers in each way.
var colorNumbers = map[colorWay][]string{
	rgbaWay: {"Red", "Green", "Blue", "Opacity"},
	hslaWay: {"Hue", "Saturation", "Lightness", "Opacity"},
}

// colorPicker lies over the window, next to the color that it is for, and changes that at once.
// It is no popover of FluidUI, because one closes when a number in it is dragged. It is for the
// UI thread, except for its properties.
type colorPicker struct {
	m    *workbench
	open *fluidui.Property[bool]
	of   colorSpot

	pads    *fluidui.ColorPicker
	code    *field
	numbers map[colorWay][]*field // for each way to write a color

	shade shade
	set   bool       // the value has a color; or else the shade is what most fields show then
	value api.Value  // the newest that it has taken over
	start api.Value  // what counts without one
	held  *heldColor // what there was before the change that goes on
	onPad bool       // that is a drag on a pad
	kept  bool       // which has made its edit
}

// colorSpot is where the color is that the user picks.
type colorSpot struct {
	optional bool      // it can have no value
	focus    elementID // what gets the focus after it
	// bounds says where it is in the window, or false if it is not there anymore.
	bounds func(ui *fluidui.UI) (fluidui.Rect, bool)
	value  func() (value, start api.Value)
	change func(api.Value) error // it shows the error
	// try shows a color that is not the value yet, and tried ends that.
	try   func(api.HexColor)
	tried func()
}

type heldColor struct {
	value api.Value
	shade shade
	set   bool
}

func newColorPicker(m *workbench) *colorPicker {
	p := &colorPicker{m: m, open: fluidui.NewProperty(false), numbers: map[colorWay][]*field{}}
	p.pads = fluidui.NewColorPicker(fluidui.ColorPickerOptions{
		Alpha: true,
		OnChange: func(c color.NRGBA) {
			if p.onPad { // a key makes an edit right after this
				m.tryOut(func() { _ = p.give(p.shade.to(c)) })
			}
		},
		OnCommit: func(c color.NRGBA) {
			p.kept = true
			if p.give(p.shade.to(c)) != nil && p.onPad {
				m.tryOut(p.giveBack)
			}
		},
	})
	p.code = newField(m, colorCodeID, "Color", colorRow, true, func(v api.Value) error {
		if v.Kind == 0 && !p.of.optional {
			v = valueOf("")
		}
		return p.of.change(v)
	})
	for _, way := range colorWays {
		for i, name := range colorNumbers[way] {
			f := newField(m, colorNumberID(way, i), name, intRow, false, nil)
			f.change = func(v api.Value) error { return p.giveNumber(f, way == hslaWay, i, v) }
			p.numbers[way] = append(p.numbers[way], f)
		}
	}
	return p
}

// colorNumberID is for the field of a number that says which color it is.
func colorNumberID(way colorWay, at int) elementID {
	return colorPickerID + "/" + elementID(way) + elementID(strconv.Itoa(at))
}

// askField opens it for a row with a swatch.
func (p *colorPicker) askField(f *field, swatch elementID) {
	in := f.inputs[0]
	p.ask(colorSpot{
		optional: f.optional, focus: swatch, change: f.change,
		bounds: func(ui *fluidui.UI) (fluidui.Rect, bool) {
			if !ui.Visible(string(swatch)) || !ui.Enabled(string(swatch)) {
				return fluidui.Rect{}, false
			}
			return ui.Bounds(string(swatch))
		},
		value: func() (value, start api.Value) {
			f.mu.Lock()
			defer f.mu.Unlock()
			return f.value, f.start
		},
		try: func(c api.HexColor) {
			f.mu.Lock()
			defer f.mu.Unlock()
			in.editing = true
			in.text.Set(string(c))
		},
		tried: func() { f.end(0) },
	})
}

func (p *colorPicker) ask(of colorSpot) {
	p.of, p.held, p.onPad = of, nil, false
	p.shade = shade{} // or a gray would get the hue of the last color
	p.open.Set(true)
	p.m.setCover()
	p.follow()
	p.turnPads()
	ui := p.m.ui.Load()
	ui.Post(func() { ui.FocusWidget(string(colorPadsID) + colorPad) })
}

// close ends it, and what the user does in it.
func (p *colorPicker) close() {
	if !p.open.Get() {
		return
	}
	p.putBack()
	if d := p.m.dragged; d != nil && p.hasField(d.f) {
		p.m.putBackNumber()
	}
	if ui := p.m.ui.Load(); p.has(focusedIn(ui)) {
		ui.Blur()
	}
	p.open.Set(false)
	p.m.setCover()
}

// escape puts back what is dragged, or else closes it. It returns false if there was nothing
// to do.
func (p *colorPicker) escape() bool {
	if !p.open.Get() {
		return false
	}
	if !p.putBack() {
		p.close()
		p.m.ui.Load().FocusWidget(string(p.of.focus))
	}
	return true
}

// has says if an element is a part of it.
func (p *colorPicker) has(id elementID) bool { return id.isIn(colorPickerID) }

// hasField says if a text field is in it.
func (p *colorPicker) hasField(f *field) bool {
	return f == p.code || slices.Contains(p.numbers[rgbaWay], f) || slices.Contains(p.numbers[hslaWay], f)
}

// follow takes over the value as it is now.
func (p *colorPicker) follow() {
	if !p.open.Get() || p.held != nil {
		return
	}
	if _, ok := p.of.bounds(p.m.ui.Load()); !ok {
		p.close()
		return
	}
	value, start := p.of.value()
	c, set := rgbaOf(colorOf(orStart(value, start)))
	if !set {
		c = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	}
	p.set, p.value, p.start = set, value, start
	if c != p.shade.color {
		p.shade = p.shade.to(c)
	}
	p.code.show(value, start, api.NoLimits())
	p.show()
}

// show shows the color that counts now, besides its code.
func (p *colorPicker) show() {
	for way, fields := range p.numbers {
		asHSLA := way == hslaWay
		for i, number := range p.shade.numbers(asHSLA) {
			value := valueOf(number)
			if !p.set {
				value = api.Value{}
			}
			fields[i].show(value, valueOf(number), api.Limits{Most: float64(mostOf(asHSLA)[i]), Whole: true})
		}
	}
	if !p.onPad && p.shade.color != p.pads.Color() {
		p.turnPads()
	}
}

// turnPads shows the shade on the pads. They keep the last hue for a gray.
func (p *colorPicker) turnPads() {
	p.pads.SetColor(colorOfHSL(p.shade.h, 1, 0.5, 0xff))
	p.pads.SetColor(p.shade.color)
}

// give makes a color the value, or tries that.
func (p *colorPicker) give(to shade) error {
	p.hold()
	v := valueOf(string(hexOf(to.color)))
	err := p.of.change(v)
	if err == nil {
		p.shade, p.set = to, true
	} else {
		p.shade, p.set = p.held.shade, p.held.set
	}
	switch {
	case p.m.trying:
		p.of.try(colorOf(v))
		p.code.show(v, p.start, api.NoLimits())
	case !p.onPad:
		p.letGo()
	}
	p.show()
	return err
}

// giveNumber makes a color the value that has another number in one of the ways to write it.
func (p *colorPicker) giveNumber(f *field, asHSLA bool, at int, v api.Value) error {
	p.hold()
	from := p.held.shade
	number := min(max(int(v.Int), 0), mostOf(asHSLA)[at])
	if p.m.trying && (v.Kind == 0 || number == from.numbers(asHSLA)[at]) {
		p.giveBack() // whole numbers do not say all of a color
		return nil
	}
	if int64(number) != v.Int {
		f.retype(0, strconv.Itoa(number))
	}
	if err := p.give(from.with(asHSLA, at, number)); err != nil {
		return err
	}
	p.turnPads()
	return nil
}

// hold notes what there is before a change, if it has not begun yet.
func (p *colorPicker) hold() {
	if p.held == nil {
		value, _ := p.of.value()
		p.held = &heldColor{value, p.shade, p.set}
	}
}

// giveBack tries what there was before the change.
func (p *colorPicker) giveBack() {
	p.shade, p.set = p.held.shade, p.held.set
	_ = p.of.change(p.held.value)
	p.of.try(colorOf(p.held.value))
	p.code.show(p.held.value, p.start, api.NoLimits())
	p.show()
}

// letGo ends what hold began.
func (p *colorPicker) letGo() {
	if p.held != nil {
		p.held = nil
		p.of.tried()
	}
}

// putBack ends a drag on a pad without an edit. It returns false if there is none.
func (p *colorPicker) putBack() bool {
	if !p.onPad {
		return false
	}
	p.m.ui.Load().CancelPointer()
	return true
}

// none takes the color away.
func (p *colorPicker) none() {
	_, start := p.of.value()
	_ = p.of.change(chosenValue(valueOf(""), start)) // it shows the error
}

// pointed makes one edit of a drag on a pad, as every drag does.
func (p *colorPicker) pointed(pad string, inside func(fluidui.PointerEvent) bool, event fluidui.PointerEvent) bool {
	if event.Phase == fluidui.PointerPress {
		p.hold()
		p.onPad, p.kept = true, false
	}
	done := inside(event)
	if !p.onPad {
		return done
	}
	if event.Phase != fluidui.PointerCancel && pad == huePad {
		at := event.Bounds.Inset(padMargin)
		p.turn(360 * (event.X - at.X) / max(1, at.W))
	}
	hue := p.shade.h
	switch {
	case event.Phase == fluidui.PointerCancel:
		p.m.tryOut(p.giveBack)
	case event.Phase != fluidui.PointerRelease:
		return done
	case p.kept:
	case !p.held.set && pad != huePad:
		_ = p.give(p.shade) // the user has chosen what the pads showed already
	default:
		p.m.tryOut(p.giveBack)
		p.turn(hue)
	}
	p.letGo()
	p.m.endTry()
	p.onPad = false
	p.show()
	return done
}

// pressed is for a key on a pad.
func (p *colorPicker) pressed(pad string, inside func(fluidui.Key, fluidui.Modifiers) bool, key fluidui.Key, modifiers fluidui.Modifiers) bool {
	hue := p.shade.h
	if !inside(key, modifiers) {
		return false
	}
	if pad != huePad {
		return true
	}
	step := 3.6 // the pads go by a hundredth
	if modifiers.Shift {
		step *= 10
	}
	switch key {
	case fluidui.KeyLeft, fluidui.KeyDown:
		p.turn(hue - step)
	case fluidui.KeyHome:
		p.turn(0)
	case fluidui.KeyEnd:
		p.turn(360)
	default:
		p.turn(hue + step)
	}
	return true
}

// turn takes over the hue of a pad if the color has none, or too little to tell.
func (p *colorPicker) turn(hue float64) {
	hue = min(max(hue, 0), 360)
	if isNear(colorOfHSL(hue, p.shade.s, p.shade.l, p.shade.color.A), p.shade.color) {
		p.shade.h = hue
		p.show()
	}
}

// focusWent closes it if the user goes on with something else.
func (p *colorPicker) focusWent(to elementID) {
	if !p.has(to) {
		p.close()
	}
}

// outside is for the mouse next to it.
func (p *colorPicker) outside(event fluidui.PointerEvent) bool {
	if event.Phase == fluidui.PointerPress {
		p.close()
	}
	return true
}

// element is the picker, for on top of the window.
func (p *colorPicker) element() fluidui.Element {
	m := p.m
	var ways []fluidui.SelectOption
	for _, way := range colorWays {
		ways = append(ways, fluidui.SelectOption{Value: string(way), Label: strings.ToUpper(string(way))})
	}
	line := func(parts ...fluidui.Element) fluidui.Element {
		return fluidui.FlexRow(parts...).Gap(space).Align(fluidui.AlignCenter).Width(fluidui.Percent(100)).Height(fluidui.Px(rowHeight)).NoShrink()
	}
	pads, padsHeight := p.padsElement()
	parts := []fluidui.Element{pads, line(
		textField(m, row{key: colorCodeID, kind: colorRow, label: "Color"}, p.code, 0),
		fluidui.Button("None").ID(string(colorPickerID+"/none")).Variant(fluidui.Outline).Height(fluidui.Px(rowHeight)).OnClick(p.none),
		fluidui.NewNativeSelect(fluidui.NativeSelectProps{Options: ways, OnChange: func(way string) { m.colorWay.choose(colorWay(way)) }}).ID(string(colorPickerID+"/way")).
			AccessibleName("Numbers").BindValue(m.colorWay.asText()).Width(fluidui.Px(92)).Height(fluidui.Px(rowHeight)),
	)}
	for _, way := range colorWays {
		var numbers []fluidui.Element
		for i, name := range colorNumbers[way] {
			r := row{key: colorNumberID(way, i), kind: intRow, label: name}
			numbers = append(numbers, fluidui.Text(strings.ToUpper(string(way[i:i+1]))).Muted().NoShrink(),
				textField(m, r, p.numbers[way][i], 0).Padding(0, space/2).MinWidth(fluidui.Px(leastNumber)))
		}
		parts = append(parts, line(numbers...).BindVisible(fluidui.Computed(m.colorWay.now, func(now colorWay) bool { return now == way })))
	}
	height, free := padsHeight+2*(pickerGap+rowHeight)+2*pickerAround, fluidui.Length{}
	return fluidui.FlexColumn(parts...).ID(string(colorPickerID)).AccessibleName("Color picker").
		Absolute(fluidui.Px(0), free, free, fluidui.Px(0)).Width(fluidui.Px(pickerWidth)).Height(fluidui.Px(height)).
		Padding(pickerAround).Gap(pickerGap).
		Background(paint(fluidui.ColorPopover)).Border(1, paint(fluidui.ColorBorder)).Radius(6).
		BindVisible(p.open).
		WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
			if !p.open.Get() {
				return
			}
			at, ok := p.of.bounds(ui)
			if value, start := p.of.value(); !ok || p.held == nil && (value.String != p.value.String || value.Kind != p.value.Kind || start.String != p.start.String) {
				ui.Post(p.follow) // which closes it if its place is gone
			}
			if !ok {
				return
			}
			x, y := placeBeside(at, pickerWidth, height, ui.Viewport)
			w.Flex.Left, w.Flex.Top = fluidui.Px(x), fluidui.Px(y)
		})
}

// padsElement returns the pads, and how high they are together.
func (p *colorPicker) padsElement() (fluidui.Element, float64) {
	const id = string(colorPadsID)
	pads := p.pads.Element(id)
	pads.Children = slices.DeleteFunc(pads.Children, func(e fluidui.Element) bool { return e.Widget.ID == id+padsHexText })
	height := pickerGap * float64(len(pads.Children)-1)
	for _, child := range pads.Children {
		w := child.Widget
		pad := strings.TrimPrefix(w.ID, id)
		name, pointer, key := colorPads[pad], w.OnPointer, w.OnKey
		w.Accessibility = &fluidui.AccessibilityOptions{Label: &name, Role: fluidui.AccessibilityImage}
		w.Tooltip = "" // it explains which keys there are
		w.OnPointer = func(event fluidui.PointerEvent) bool { return p.pointed(pad, pointer, event) }
		w.OnKey = func(k fluidui.Key, modifiers fluidui.Modifiers) bool { return p.pressed(pad, key, k, modifiers) }
		height += w.Flex.Height.Value
	}
	return pads.Padding(0).Gap(pickerGap).Width(fluidui.Percent(100)).Height(fluidui.Px(height)).NoShrink(), height
}

// placeBeside returns where something of a size goes that belongs to a box: below it, or above
// if there is no room, and always in view.
func placeBeside(box fluidui.Rect, width, height float64, view fluidui.Rect) (x, y float64) {
	x, y = box.X, box.Y+box.H+space
	if y+height > view.Y+view.H-fromEdge {
		y = box.Y - space - height
	}
	inside := func(at, size, from, room float64) float64 {
		return max(min(at, from+room-fromEdge-size), from+fromEdge)
	}
	return inside(x, width, view.X, view.W), inside(y, height, view.Y, view.H)
}

// addColorWay lets the way to write a color follow the project. The choice itself is in shared,
// because the picker of every window shows it.
func addColorWay(m *model) { m.listen(m.colorWay.projectOpened) }

// chosenColorWay is the way that counts in all windows.
type chosenColorWay struct {
	now      *fluidui.Property[colorWay]
	settings settings.Settings // of the game, where the choice is kept
}

func newChosenColorWay() *chosenColorWay {
	return &chosenColorWay{now: fluidui.NewProperty(colorWaySetting.Start())}
}

// asText is for the menu, whose options FluidUI knows by plain text.
func (c *chosenColorWay) asText() fluidui.Ref[string] {
	return fluidui.Mapped(c.now, func(way colorWay) string { return string(way) }, func(text string) colorWay { return colorWay(text) })
}

// projectOpened takes over what the user has chosen for the game before.
func (c *chosenColorWay) projectOpened(e ProjectOpened) error {
	c.settings = e.Settings
	c.now.Set(colorWaySetting.Get(e.Settings))
	return nil
}

func (c *chosenColorWay) choose(way colorWay) {
	c.now.Set(way)
	c.settings.Keep(colorWaySetting.To(way))
}
