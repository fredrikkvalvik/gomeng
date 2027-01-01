package ui

import (
	"errors"
	"fmt"
	"image"
	"reflect"
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

const (
	animationsID elementID = "animations"
	sheetID      elementID = "sheet"

	sheetMargin = 12  // around the picture
	playingSide = 120 // of the square where the animation plays
)

// The fields of a sheet and of its animations that are shown in their own way.
const (
	groupsField     api.FieldName = "Groups"
	animationsField api.FieldName = "Animations"
	firstField      api.FieldName = "First"
	framesField     api.FieldName = "Frames"
)

var (
	animationShapes   = value.NewShapes().FieldsOf(reflect.TypeFor[api.Animation]())
	freshAnimation, _ = value.Fields(&api.Animation{}) // an Animation always converts
)

// openSheet is the selected entry of the table of sheets.
type openSheet struct {
	key        api.EntryKey // empty if there is none
	sheet      api.Sheet
	animations session.Table // those of the sheet, with their place, from 1, as the key
}

// sheetIn returns the entry of a table, if that is the one of the sheets.
func sheetIn(t session.Table, key api.EntryKey) openSheet {
	at := data.EntryIndex(t.Entries, key)
	if t.Name != api.SheetTable || at < 0 {
		return openSheet{}
	}
	open := openSheet{key: key, animations: session.Table{Name: api.NewTableName(string(animationsID)), Fields: animationShapes, Fresh: freshAnimation, ReadOnly: whyReadOnly(t, key)}}
	fields := t.Entries[at].Fields
	_ = value.Fill(&open.sheet, fields) // what does not fit is marked in the table
	open.sheet.Animations = nil
	for i, item := range data.ValueIn(fields, animationsField).List {
		var a api.Animation
		_ = value.Fill(&a, item.Fields)
		open.sheet.Animations = append(open.sheet.Animations, a)
		open.animations.Entries = append(open.animations.Entries, api.DataEntry{Key: placeKey(i), Fields: item.Fields})
	}
	for _, p := range t.Problems {
		if p.Key == key {
			open.animations.Problems = append(open.animations.Problems, problemInItem(p, api.PathTo(animationsField))...)
		}
	}
	return open
}

// sheetAt returns the sheet that a reference points to, or an empty one.
func (m *workbench) sheetAt(ref api.SheetRef) api.Sheet {
	to := data.TargetOf(ref)
	id := to.Kind.Entry(to.Name)
	return sheetIn(m.tableNamed(id.Table), id.Key).sheet
}

func placeKey(i int) api.EntryKey { return api.NewEntryKey(strconv.Itoa(i + 1)) }

// problemInItem returns a problem of an entry as that of a table that shows a list in it. There is
// none if the problem is not in an item of that.
func problemInItem(p data.Problem, list api.FieldPath) []data.Problem {
	inside, ok := p.Path.Inside(list)
	if !ok || len(inside) == 0 {
		return nil
	}
	return []data.Problem{{Key: placeKey(inside[0].Item - 1), Path: inside[1:], Text: p.Text}}
}

// sheetEditor is below the table of sheets. It has a grid with the animations of the
// selected sheet, and its picture, where the user can drag over the frames of one.
type sheetEditor struct {
	*entryGrid
	sheetPicture
	m    *model
	open fluidui.Ref[openSheet] // the selected one, or nothing

	stale  bool
	time   float64 // of the last update, in seconds
	lookAt float64 // when to see if the file has changed

	// The animation that plays next to the picture.
	playing api.Sprite
	rested  float64 // for how long one that plays once has been at its end

	drag *frameDrag // nil unless the user drags over frames

	controls *viewControls
	views    map[api.EntryKey]*flatView // what the user looks at, by the key of the sheet
}

// frameDrag is from where to where the user drags, both frames of the sheet.
type frameDrag struct{ from, to int }

func newSheetEditor(m *model) *sheetEditor {
	s := &sheetEditor{m: m, open: fluidui.Computed2(m.data.opened, m.data.entry, sheetIn), entryGrid: &entryGrid{
		m: m.workbench, id: animationsID, entry: fluidui.NewProperty(placeKey(0)), keyTitle: "#", keyWidth: 40,
		widths: map[api.TableName][]fluidui.DataGridColumnLayout{},
	}}
	s.change = func(key api.EntryKey, field api.FieldName, v api.Value) error {
		return s.set(key, api.Field{Name: field, Value: v})
	}
	s.about = s.row
	s.views, s.controls = map[api.EntryKey]*flatView{}, newViewControls(m.workbench, sheetID, s)
	m.dir.Watch(func(paths.OnDisk) { s.views = map[api.EntryKey]*flatView{} })
	m.data.entry.Watch(func(api.EntryKey) { s.entry.Set(placeKey(0)) })
	return s
}

func (s *sheetEditor) element() fluidui.Element {
	m := s.m
	head := fluidui.FlexRow(
		fluidui.Text("Animations").Weight(600).NoShrink(),
		gridButtons(s.entryGrid, animationsID, s.open),
	).Gap(space).Padding(space, 2*space).Align(fluidui.AlignCenter).NoShrink()
	animations := fluidui.FlexColumn(line(), head, line()).ID("animations-pane").AccessibleName("Animations").Grow(2).Basis(fluidui.Px(0)).Width(fluidui.Percent(100))
	animations = s.in(animations, fluidui.Computed(s.open, func(open openSheet) session.Table { return open.animations }))

	picture := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{Paint: s.paint, Pointer: onSurface(s.pointer), Key: s.key, Text: s.controls.text}).
		ID(string(sheetID)).AccessibleName("Sheet")
	// An open sheet plays its animation, and looks from time to time if its image has changed.
	picture = inFrames(picture, func(ui *fluidui.UI) bool { return s.update(ui.AnimationTime) }, func() bool { return s.open.Get().key.IsSet() })
	picture = bind(picture, s.open, fluidui.Target[openSheet]{
		Name: "sheet", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, openSheet) error { s.stale = true; return nil },
	})
	picture = bind(picture, s.entry, fluidui.Target[api.EntryKey]{
		Name: "animation", OneWay: true,
		Apply: func(*fluidui.UI, *fluidui.Widget, api.EntryKey) error { s.restart(); return nil },
	})
	looks := s.controls.around(picture, nil, fluidui.NewProperty(false), fluidui.Computed(s.open, func(open openSheet) bool { return open.sheet.Image.IsSet() })).
		Grow(3).Basis(fluidui.Px(0))
	return fluidui.FlexColumn(animations, line(), looks).ID("sheet-pane").Grow(3).Basis(fluidui.Px(0)).Width(fluidui.Percent(100)).
		BindVisible(fluidui.Computed(m.data.opened, func(t session.Table) bool { return t.Name == api.SheetTable }))
}

// here returns the view of the open sheet.
func (s *sheetEditor) here() *flatView {
	key := s.open.Get().key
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
	open := s.open.Get()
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
	at := data.EntryIndex(open.animations.Entries, s.entry.Get())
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
	open := s.open.Get()
	if !open.key.IsSet() {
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
	open := s.open.Get()
	if !open.key.IsSet() {
		return nil
	}
	if err := s.loadImage(s.m.workbench, open.sheet.Image); err != nil {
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
	open := s.open.Get()
	if !open.key.IsSet() {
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
	sprite.Animation = api.AnimationOf(api.SheetRef{}, a.Name)
	if part, ok := sheet.Shown(&sprite, s.size); ok {
		s.drawPart(r, box, part)
	}
}

// pointer lets the user drag over the frames of the selected animation. It becomes
// one edit when the button is let go.
func (s *sheetEditor) pointer(event surfaceEvent) {
	if s.controls.drag(event) {
		return
	}
	open := s.open.Get()
	frame, ok := s.frameAt(&open.sheet, event.X, event.Y)
	switch {
	case event.phase == pointerDown && ok:
		if open.animations.ReadOnly != "" {
			return
		}
		if data.EntryIndex(open.animations.Entries, s.entry.Get()) < 0 {
			s.m.report(errors.New("add an animation first, or select one"))
			return
		}
		s.drag = &frameDrag{frame, frame}
		s.restart()
	case s.drag == nil:
	case event.phase == pointerCancel:
		s.stopDrag()
	case event.phase == pointerMove && ok && frame != s.drag.to:
		s.drag.to = frame
		s.restart()
	case event.phase == pointerUp:
		if ok {
			s.drag.to = frame
		}
		first, count := s.drag.frames()
		s.drag = nil
		s.restart()
		_ = s.set(s.entry.Get(), whole(firstField, first), whole(framesField, count)) // it shows the error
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

func whole(name api.FieldName, n int) api.Field {
	return api.Field{Name: name, Value: api.Value{Kind: api.KindInt, Int: int64(n)}}
}

// edit replaces the list of animations of the selected sheet. It gets a copy.
func (s *sheetEditor) edit(change func([]api.Value) []api.Value) error {
	t, key := s.m.data.opened.Get(), s.m.data.entry.Get()
	at := data.EntryIndex(t.Entries, key)
	if at < 0 {
		return nil
	}
	list := change(slices.Clone(data.ValueIn(t.Entries[at].Fields, animationsField).List))
	var v api.Value // without any, the file does not say so
	if len(list) > 0 {
		v = api.Value{Kind: api.KindList, List: list}
	}
	return s.m.editData(data.SetField{Table: t.Name, Key: key, Field: animationsField, Value: v})
}

// set changes fields of an animation. One without a value goes back to what it
// starts with.
func (s *sheetEditor) set(key api.EntryKey, sets ...api.Field) error {
	at := data.EntryIndex(s.open.Get().animations.Entries, key)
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

// row returns the thing for an animation of the selected sheet.
func (s *sheetEditor) row(key api.EntryKey) thing {
	of := thing{kind: aRow, list: s}
	if data.EntryIndex(s.open.Get().animations.Entries, key) >= 0 {
		of.row = key
	}
	return of
}

func (s *sheetEditor) whyReadOnly() string {
	open := s.open.Get()
	if !open.key.IsSet() {
		return "no sheet is selected"
	}
	return open.animations.ReadOnly
}

func (s *sheetEditor) add() {
	name := api.Field{Name: api.NameField, Value: api.Value{Kind: api.KindString, String: "new"}}
	s.insert(len(s.open.Get().animations.Entries), api.Value{Kind: api.KindStruct, Fields: []api.Field{name, whole(framesField, 1)}})
}

func (s *sheetEditor) duplicate(key api.EntryKey) {
	open := s.open.Get().animations
	if at := data.EntryIndex(open.Entries, key); at >= 0 {
		s.insert(at+1, api.Value{Kind: api.KindStruct, Fields: open.Entries[at].Fields})
	}
}

func (s *sheetEditor) insert(at int, animation api.Value) {
	if s.edit(func(all []api.Value) []api.Value { return slices.Insert(all, at, animation) }) == nil {
		s.entry.Set(placeKey(at))
	}
}

func (s *sheetEditor) remove(key api.EntryKey) {
	open := s.open.Get().animations
	at := data.EntryIndex(open.Entries, key)
	if at < 0 {
		return
	}
	if s.edit(func(all []api.Value) []api.Value { return slices.Delete(all, at, at+1) }) == nil {
		s.entry.Set(placeKey(max(min(at, len(open.Entries)-2), 0)))
	}
}

func (s *sheetEditor) move(key api.EntryKey, by int) {
	open := s.open.Get().animations
	at := data.EntryIndex(open.Entries, key)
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
