package ui

import (
	"errors"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

const (
	animationsID = "animations"
	sheetID      = "sheet"

	sheetMargin = 12  // around the picture
	playingSide = 120 // of the square where the animation plays
)

var (
	animationShapes   = value.NewShapes(nil).FieldsOf(reflect.TypeFor[api.Animation]())
	freshAnimation, _ = value.Fields(&api.Animation{}) // an Animation always converts
)

// openSheet is the selected entry of the table of sheets.
type openSheet struct {
	key        string // empty if there is none
	sheet      api.Sheet
	animations session.Table // those of the sheet, with their place, from 1, as the key
}

// sheetIn returns the entry of a table, if that is the one of the sheets.
func sheetIn(t session.Table, key string) openSheet {
	at := entryIndex(t, key)
	if t.Name != api.SheetTable || at < 0 {
		return openSheet{}
	}
	open := openSheet{key: key, animations: session.Table{Name: animationsID, Fields: animationShapes, Fresh: freshAnimation, ReadOnly: t.ReadOnly}}
	fields := t.Entries[at].Fields
	_ = value.Fill(&open.sheet, fields) // what does not fit is marked in the table
	open.sheet.Animations = nil
	for i, item := range valueIn(fields, "Animations").List {
		var a api.Animation
		_ = value.Fill(&a, item.Fields)
		open.sheet.Animations = append(open.sheet.Animations, a)
		open.animations.Entries = append(open.animations.Entries, api.DataEntry{Key: placeKey(i), Fields: item.Fields})
	}
	for _, p := range t.Problems {
		if p.Key == key && len(p.Path) > 1 && p.Path[0] == "Animations" {
			place := strings.TrimPrefix(p.Path[1], "item ")
			open.animations.Problems = append(open.animations.Problems, data.Problem{Key: place, Path: p.Path[2:], Text: p.Text})
		}
	}
	return open
}

func placeKey(i int) string { return strconv.Itoa(i + 1) }

// sheetEditor is below the table of sheets. It has a grid with the animations of the
// selected sheet, and its picture, where the user can drag over the frames of one.
type sheetEditor struct {
	*entryGrid
	sheetPicture

	stale  bool
	time   float64 // of the last update, in seconds
	lookAt float64 // when to see if the file has changed

	// The animation that plays next to the picture.
	playing api.Sprite
	rested  float64 // for how long one that plays once has been at its end

	drag *frameDrag // nil unless the user drags over frames

	controls *viewControls
	views    map[string]*flatView // what the user looks at, by the key of the sheet
}

// frameDrag is from where to where the user drags, both frames of the sheet.
type frameDrag struct{ from, to int }

func newSheetEditor(m *model) *sheetEditor {
	s := &sheetEditor{entryGrid: &entryGrid{
		m: m, id: animationsID, entry: fluidui.NewProperty(placeKey(0)), keyTitle: "#", keyWidth: 40,
		widths: map[string][]fluidui.DataGridColumnLayout{},
	}}
	s.change = func(key, field string, v api.Value) error { return s.set(key, api.Field{Name: field, Value: v}) }
	s.menu, s.act = s.animationMenu, s.do
	s.views, s.controls = map[string]*flatView{}, newViewControls(m, sheetID, s)
	m.dir.Watch(func(string) { s.views = map[string]*flatView{} })
	m.data.entry.Watch(func(string) { s.entry.Set(placeKey(0)) })
	return s
}

func (s *sheetEditor) element() fluidui.Element {
	m := s.m
	canAdd := fluidui.Computed(m.sheet, func(open openSheet) bool { return open.key != "" && open.animations.ReadOnly == "" })
	hasOne := fluidui.Computed2(m.sheet, s.entry, func(open openSheet, key string) bool {
		return open.animations.ReadOnly == "" && entryIndex(open.animations, key) >= 0
	})
	head := fluidui.FlexRow(
		fluidui.Text("Animations").Weight(600).NoShrink(),
		gridButtons(animationsID, canAdd, hasOne, s.add, s.duplicate, s.remove, s.move),
		fluidui.Text("Drag over frames to choose them").Muted().Truncate().Grow(1),
	).Gap(space).Padding(space, 2*space).Align(fluidui.AlignCenter).NoShrink()
	animations := fluidui.FlexColumn(line(), head, line()).ID("animations-pane").AccessibleName("Animations").Grow(2).Basis(fluidui.Px(0)).Width(fluidui.Percent(100))
	animations = s.in(animations, fluidui.Computed(m.sheet, func(open openSheet) session.Table { return open.animations }))

	picture := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{UpdateAt: s.update, Paint: s.paint, Pointer: s.pointer, Key: s.key, Text: s.controls.text}).
		ID(sheetID).AccessibleName("Sheet")
	picture = bind(picture, m.sheet, fluidui.Target[openSheet]{
		Name: "sheet", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, openSheet) error { s.stale = true; return nil },
	})
	picture = bind(picture, s.entry, fluidui.Target[string]{
		Name: "animation", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { s.restart(); return nil },
	})
	looks := s.controls.around(picture, fluidui.NewProperty(false), fluidui.Computed(m.sheet, func(open openSheet) bool { return open.sheet.Image != "" })).
		Grow(3).Basis(fluidui.Px(0))
	return fluidui.FlexColumn(animations, line(), looks).ID("sheet-pane").Grow(3).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)).
		BindVisible(fluidui.Computed(m.data.opened, func(t session.Table) bool { return t.Name == api.SheetTable }))
}

// here returns the view of the open sheet.
func (s *sheetEditor) here() *flatView {
	key := s.m.sheet.Get().key
	if s.views[key] == nil {
		s.views[key] = &flatView{density: 1}
	}
	return s.views[key]
}

func (s *sheetEditor) middle() api.Vec2                  { return s.here().middle() }
func (s *sheetEditor) repaint()                          { s.stale = true }
func (s *sheetEditor) zoomBy(times float64, at api.Vec2) { s.here().zoomBy(times, at) }
func (s *sheetEditor) moveBy(by api.Vec2)                { s.here().moveBy(by) }
func (s *sheetEditor) goBack()                           { s.here().look = nil }
func (s *sheetEditor) showAll()                          { s.goBack(); s.repaint() }

// showSelected looks at the frames of the selected animation.
func (s *sheetEditor) showSelected() {
	open := s.m.sheet.Get()
	a, ok := s.chosen(open)
	columns, _ := open.sheet.Grid(s.size)
	var corners []api.Vec2
	for direction := range max(a.Directions, 1) {
		for i := range max(a.Frames, 1) {
			if part, some := open.sheet.Cut(a.First+direction*columns+i, s.size); ok && some {
				corners = append(corners, api.Vec2{X: float64(part.Min.X), Y: float64(part.Min.Y)}, api.Vec2{X: float64(part.Max.X), Y: float64(part.Max.Y)})
			}
		}
	}
	if len(corners) == 0 {
		s.showAll()
		return
	}
	s.here().show(boundsOf(corners))
}

// fit finds out how all of an image is shown on a surface: with a margin around it, and
// space on the right for something else.
func (f *flatView) fit(size image.Point, surface fluidui.Rect, density, margin, right float64) {
	f.space, f.density = spaceFor(surface, density), density
	left := image.Pt(max(int((surface.W-right-3*margin)*density), 1), max(int((surface.H-2*margin)*density), 1))
	f.whole = scene.WholeScreen(size, left, true)
	f.whole.Middle.X += (right + margin) / 2 * density / f.whole.Scale
}

// chosen returns the selected animation, as it is while the user drags.
func (s *sheetEditor) chosen(open openSheet) (a api.Animation, ok bool) {
	at := entryIndex(open.animations, s.entry.Get())
	if at < 0 {
		return a, false
	}
	a = open.sheet.Animations[at]
	if s.drag != nil {
		a.First, a.Frames = s.drag.frames()
	}
	return a, true
}

func (d frameDrag) frames() (first, count int) {
	first = min(d.from, d.to)
	return first, max(d.from, d.to) - first + 1
}

// restart plays the animation from its beginning.
func (s *sheetEditor) restart() { s.playing, s.rested, s.stale = api.Sprite{}, 0, true }

// update plays the animation, and says if there is something new to paint.
func (s *sheetEditor) update(seconds float64) bool {
	const longest, look = 0.5, 0.5
	if size, ok := s.m.sizeOnScreen(sheetID); ok {
		_ = s.arrange(size) // paint shows the error
	}
	if here := s.here(); here.whole.Scale > 0 {
		s.controls.percent.Set(here.percent())
	}
	passed := seconds - s.time
	s.time = seconds
	open := s.m.sheet.Get()
	if open.key == "" {
		return false
	}
	if a, ok := s.chosen(open); ok && passed < longest { // more if nobody has seen it
		before := s.playing.Frame
		s.play(a, passed)
		s.stale = s.stale || s.playing.Frame != before
	}
	if seconds >= s.lookAt {
		s.lookAt, s.stale = seconds+look, true
	}
	return s.stale
}

// play lets time pass. An animation that plays once begins again after a while.
func (s *sheetEditor) play(a api.Animation, passed float64) {
	const rest = 1
	if !a.Once || s.playing.Frame < a.Frames-1 {
		s.playing.Advance(a, passed)
		return
	}
	if s.rested += passed; s.rested > rest {
		s.restart()
	}
}

// arrange works out where the picture is on the surface, if there is one.
func (s *sheetEditor) arrange(size fluidui.Rect) error {
	s.scale = 0
	open := s.m.sheet.Get()
	if open.key == "" {
		return nil
	}
	if err := s.loadImage(s.m, open.sheet.Image); err != nil {
		return err
	}
	here := s.here()
	here.fit(s.size, size, s.m.density, sheetMargin, playingSide)
	shown := here.placed(here.now())
	s.scale = shown.scale
	x, y := shown.fromScreen(api.Vec2{})
	s.where = fluidui.Rect{X: x, Y: y, W: float64(s.size.X) * s.scale, H: float64(s.size.Y) * s.scale}
	return nil
}

func (s *sheetEditor) paint(r *fluidui.Renderer, bounds fluidui.Rect) {
	s.stale, s.m.density = false, r.Scale()
	err := s.arrange(bounds)
	r.Fill(bounds, 0, r.Theme.Muted)
	open := s.m.sheet.Get()
	if open.key == "" {
		return
	}
	if err != nil {
		r.Text(fluidui.Rect{X: bounds.X + sheetMargin, Y: bounds.Y, W: bounds.W - 2*sheetMargin, H: 2 * rowHeight}, err.Error(), 12, 400, r.Theme.MutedForeground, false)
		return
	}
	at := s.where
	at.X, at.Y = bounds.X+at.X, bounds.Y+at.Y
	r.Clip(bounds, 0, func() { r.Fill(at, 0, r.Theme.Background) })
	if !s.drawIn(r, bounds, at) {
		return
	}
	r.Clip(bounds, 0, func() { s.paintFrames(r, bounds, at, open) })
}

// paintFrames draws what the editor knows about a sheet on its picture, which is at a place
// in the window.
func (s *sheetEditor) paintFrames(r *fluidui.Renderer, bounds, at fluidui.Rect, open openSheet) {
	if columns, _ := open.sheet.Grid(s.size); columns == 0 {
		text := fmt.Sprintf("No frame fits in this image, which is %d by %d pixels", s.size.X, s.size.Y)
		r.Text(fluidui.Rect{X: at.X, Y: at.Y + at.H, W: bounds.W - 2*sheetMargin, H: 2 * rowHeight}, text, 12, 400, r.Theme.MutedForeground, false)
		return
	}
	s.paintGrid(r, bounds, at, &open.sheet)
	if a, ok := s.chosen(open); ok {
		s.paintChosen(r, at, &open.sheet, a)
		s.paintPlaying(r, fluidui.Rect{X: onPixel(bounds.X+bounds.W-playingSide-sheetMargin, r.Scale()), Y: onPixel(bounds.Y+sheetMargin, r.Scale()), W: playingSide, H: playingSide}, open.sheet, a)
	}
}

// canSeeFrames says if frames are large enough on the screen to draw around them. A
// sheet with very small ones can have millions.
func (s *sheetEditor) canSeeFrames(at fluidui.Rect, sheet *api.Sheet) bool {
	const smallest = 4
	first, ok := s.frameIn(at, sheet, 0)
	return ok && min(first.W, first.H) >= smallest
}

// paintGrid draws around all frames and numbers them, as far as they are large
// enough to see that.
func (s *sheetEditor) paintGrid(r *fluidui.Renderer, bounds, at fluidui.Rect, sheet *api.Sheet) {
	const forNumber = 18
	if !s.canSeeFrames(at, sheet) {
		return
	}
	columns, rows := sheet.Grid(s.size)
	for frame := range columns * rows {
		box, _ := s.frameIn(at, sheet, frame)
		if box.X > bounds.X+bounds.W || box.Y > bounds.Y+bounds.H || box.X+box.W < bounds.X || box.Y+box.H < bounds.Y {
			continue
		}
		r.Border(box, 0, 1, r.Theme.Border)
		if min(box.W, box.H) >= forNumber {
			r.Text(fluidui.Rect{X: box.X + 3, Y: box.Y + 1, W: box.W, H: 12}, strconv.Itoa(frame), 9, 400, r.Theme.MutedForeground, false)
		}
	}
}

// paintChosen marks the frames of an animation, those of its first direction the
// most.
func (s *sheetEditor) paintChosen(r *fluidui.Renderer, at fluidui.Rect, sheet *api.Sheet, a api.Animation) {
	if !s.canSeeFrames(at, sheet) {
		return
	}
	columns, rows := sheet.Grid(s.size)
	for direction := range min(max(a.Directions, 1), rows) {
		opacity := 1.0
		if direction > 0 {
			opacity = 0.45
		}
		r.WithOpacity(opacity, func() {
			for i := range min(max(a.Frames, 1), columns*rows) {
				if box, ok := s.frameIn(at, sheet, a.First+direction*columns+i); ok {
					r.Border(box, 0, 2, r.Theme.Ring)
				}
			}
		})
	}
}

// paintPlaying draws the frame that the animation has got to.
func (s *sheetEditor) paintPlaying(r *fluidui.Renderer, box fluidui.Rect, sheet api.Sheet, a api.Animation) {
	r.Fill(box, 0, r.Theme.Background)
	defer r.Border(box, 0, 1, r.Theme.Border)
	a.Name = "playing" // two can have the same name
	sheet.Animations = []api.Animation{a}
	sprite := s.playing
	sprite.Animation = a.Name
	part, ok := sheet.Shown(&sprite, s.size)
	if !ok {
		return
	}
	w, h := float64(part.Dx()), float64(part.Dy())
	scale := scaleFor(w, h, box.W, box.H, r.Scale())
	frame := fluidui.Rect{X: onPixel(box.X+(box.W-w*scale)/2, r.Scale()), Y: onPixel(box.Y+(box.H-h*scale)/2, r.Scale()), W: w * scale, H: h * scale}
	all := fluidui.Rect{
		X: frame.X - float64(part.Min.X)*scale, Y: frame.Y - float64(part.Min.Y)*scale,
		W: float64(s.size.X) * scale, H: float64(s.size.Y) * scale,
	}
	_ = r.DrawBitmapClipped(all, frame, s.bitmap, fluidui.ImageFill, 0) // DrawBitmap has just said if it works
}

// pointer lets the user drag over the frames of the selected animation. It becomes
// one edit when the button is let go.
func (s *sheetEditor) pointer(event fluidui.SurfacePointer) {
	if s.controls.drag(event) {
		return
	}
	open := s.m.sheet.Get()
	frame, ok := s.frameAt(&open.sheet, event.X, event.Y)
	switch {
	case event.Phase == "down" && ok:
		if open.animations.ReadOnly != "" {
			return
		}
		if entryIndex(open.animations, s.entry.Get()) < 0 {
			s.m.report(errors.New("add an animation first, or select one"))
			return
		}
		s.drag = &frameDrag{frame, frame}
		s.restart()
	case s.drag == nil:
	case event.Phase == "cancel":
		s.stopDrag()
	case event.Phase == "move" && ok && frame != s.drag.to:
		s.drag.to = frame
		s.restart()
	case event.Phase == "up":
		if ok {
			s.drag.to = frame
		}
		first, count := s.drag.frames()
		s.drag = nil
		s.restart()
		_ = s.set(s.entry.Get(), whole("First", first), whole("Frames", count)) // it shows the error
	}
}

// key lets Escape end a drag without an edit.
func (s *sheetEditor) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	return key == fluidui.KeyEscape && s.stopDrag() || s.controls.key(key, modifiers)
}

// stopDrag forgets what the user drags over, and says if there was something.
func (s *sheetEditor) stopDrag() bool {
	if s.drag == nil {
		return false
	}
	s.drag = nil
	s.restart()
	return true
}

func whole(name string, n int) api.Field {
	return api.Field{Name: name, Value: api.Value{Kind: api.KindInt, Int: int64(n)}}
}

// edit replaces the list of animations of the selected sheet. It gets a copy.
func (s *sheetEditor) edit(change func([]api.Value) []api.Value) error {
	t, key := s.m.data.opened.Get(), s.m.data.entry.Get()
	at := entryIndex(t, key)
	if at < 0 {
		return nil
	}
	list := change(slices.Clone(valueIn(t.Entries[at].Fields, "Animations").List))
	var v api.Value // without any, the file does not say so
	if len(list) > 0 {
		v = api.Value{Kind: api.KindList, List: list}
	}
	return s.m.editData(data.SetField{Table: t.Name, Key: key, Field: "Animations", Value: v})
}

// set changes fields of an animation. One without a value goes back to what it
// starts with.
func (s *sheetEditor) set(key string, sets ...api.Field) error {
	at := entryIndex(s.m.sheet.Get().animations, key)
	if at < 0 {
		return nil
	}
	return s.edit(func(all []api.Value) []api.Value {
		fields := slices.Clone(all[at].Fields)
		for _, set := range sets {
			fields = slices.DeleteFunc(fields, func(f api.Field) bool { return f.Name == set.Name })
			if set.Value.Kind != 0 {
				fields = append(fields, set)
			}
		}
		all[at] = api.Value{Kind: api.KindStruct, Fields: fields}
		return all
	})
}

func (s *sheetEditor) add() {
	name := api.Field{Name: "Name", Value: api.Value{Kind: api.KindString, String: "new"}}
	s.insert(len(s.m.sheet.Get().animations.Entries), api.Value{Kind: api.KindStruct, Fields: []api.Field{name, whole("Frames", 1)}})
}

func (s *sheetEditor) duplicate() {
	open := s.m.sheet.Get().animations
	if at := entryIndex(open, s.entry.Get()); at >= 0 {
		s.insert(at+1, api.Value{Kind: api.KindStruct, Fields: open.Entries[at].Fields})
	}
}

func (s *sheetEditor) insert(at int, animation api.Value) {
	if s.edit(func(all []api.Value) []api.Value { return slices.Insert(all, at, animation) }) == nil {
		s.entry.Set(placeKey(at))
	}
}

func (s *sheetEditor) remove() {
	open := s.m.sheet.Get().animations
	at := entryIndex(open, s.entry.Get())
	if at < 0 || open.ReadOnly != "" {
		return
	}
	if s.edit(func(all []api.Value) []api.Value { return slices.Delete(all, at, at+1) }) == nil {
		s.entry.Set(placeKey(max(min(at, len(open.Entries)-2), 0)))
	}
}

func (s *sheetEditor) move(by int) {
	open := s.m.sheet.Get().animations
	at := entryIndex(open, s.entry.Get())
	to := at + by
	if at < 0 || to < 0 || to >= len(open.Entries) || !s.mayMove() {
		return
	}
	err := s.edit(func(all []api.Value) []api.Value {
		all[at], all[to] = all[to], all[at]
		return all
	})
	if err == nil {
		s.entry.Set(placeKey(to))
	}
}

func (s *sheetEditor) animationMenu() []fluidui.SelectOption {
	open := s.m.sheet.Get().animations
	none := open.ReadOnly != "" || entryIndex(open, s.entry.Get()) < 0
	return []fluidui.SelectOption{
		{Value: "add", Label: "Add", Disabled: open.ReadOnly != ""},
		{Value: "duplicate", Label: "Duplicate", Disabled: none},
		{Value: "delete", Label: "Delete", Disabled: none},
		{Value: "move-up", Label: "Move Up", Disabled: none},
		{Value: "move-down", Label: "Move Down", Disabled: none},
	}
}

func (s *sheetEditor) do(choice string) {
	switch choice {
	case "add":
		s.add()
	case "duplicate":
		s.duplicate()
	case "delete":
		s.remove()
	case "move-up":
		s.move(-1)
	case "move-down":
		s.move(1)
	}
}

// animationsOf returns the names of the animations of a sheet.
func (m *model) animationsOf(sheet string) (names []string) {
	for _, a := range sheetIn(m.tableNamed(api.SheetTable), sheet).sheet.Animations {
		names = append(names, a.Name)
	}
	return names
}

// spriteShapes describes the fields of a Sprite, whose animations depend on its
// sheet.
func (m *model) spriteShapes(fields []api.Field) []api.FieldShape {
	shapes := scene.ComponentShapes("Sprite")
	at := slices.IndexFunc(shapes, func(f api.FieldShape) bool { return f.Name == "Animation" })
	shapes[at].Shape.Choices = append([]string{""}, m.animationsOf(valueIn(fields, "Sheet").String)...)
	return shapes
}

// spriteEdit is the edit for a field of a Sprite. Another sheet ends an animation
// that it does not have, because the game refuses one without the other.
func (m *model) spriteEdit(fields []api.Field, set scene.SetField) scene.Edit {
	animation := valueIn(fields, "Animation").String
	if set.Field != "Sheet" || animation == "" || slices.Contains(m.animationsOf(set.Value.String), animation) {
		return set
	}
	none := set
	none.Field, none.Value = "Animation", api.Value{Kind: api.KindString}
	return scene.SetFields{Fields: []scene.SetField{set, none}}
}
