package engine

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"reflect"
	"slices"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

const (
	// previewShare is the part of the screen's height that a preview shows at least, so
	// that small things look smaller than large ones.
	previewShare = 1. / 6
	// previewRest is how many updates a preview goes on when there is nothing left to
	// see, before it starts over.
	previewRest = 60
	// moment is as good as no time, in seconds. In none at all, scripts would not update.
	moment = 1e-9
	// previewLimit is how long a preview can take for one update. The real game waits for it.
	previewLimit = 2 * time.Second
)

// previews has a previewer for each preview that the editor wants. Use it in the loop.
type previews struct {
	open  []*previewer
	spare *previewer // the last one that was not wanted any more, because a copy of the scripts takes long; can be nil
}

// update lets the previews go on by one update.
func (all *previews) update(real *game) {
	wanted := real.editor.WantsPreviews()
	all.open = slices.DeleteFunc(all.open, func(p *previewer) bool {
		if slices.ContainsFunc(wanted, func(w editorlink.Preview) bool { return w.ID == p.id }) {
			return false
		}
		if all.spare == nil {
			all.spare = p
		} else {
			p.close()
		}
		return true
	})
	for _, w := range wanted {
		all.of(w.ID).update(real, w)
	}
}

// of returns the previewer of a preview, which starts from its beginning if it is a new one.
func (all *previews) of(id int) *previewer {
	if at := slices.IndexFunc(all.open, func(p *previewer) bool { return p.id == id }); at >= 0 {
		return all.open[at]
	}
	p := all.spare
	if p == nil {
		p = &previewer{}
	}
	all.spare, p.id, p.wanted = nil, id, editorlink.Preview{}
	all.open = append(all.open, p)
	return p
}

// draw sends the pictures of the previews that look different from their last ones.
func (all *previews) draw(real *game) {
	for _, p := range all.open {
		p.draw(real)
	}
}

// The fields of api.PreviewScript that say what the editor asks for.
const (
	tableField      api.FieldName = "Table"
	keyField        api.FieldName = "Key"
	movedField      api.FieldName = "Moved"
	rememberedField api.FieldName = "Remembered"
	selectionField  api.FieldName = "Selection"
	changedField    api.FieldName = "Changed"
)

// previewer shows an entry of data by itself, for the editor. It runs a second, small
// game with its own copy of the scripts, so nothing that happens there gets to the real
// game.
type previewer struct {
	id      int // of the preview, see protocol.ShowPreview
	scripts *scripting.Manager
	types   *api.Types         // those of the real game when it was time to copy the scripts
	copying chan copyResult    // nil unless scripts are being copied
	log     *problemLog        // of scripts and game
	game    *game              // nil until there is something to show
	wanted  editorlink.Preview // what it shows

	problem string        // why there is no picture
	told    bool          // the editor knows the problem
	stopped bool          // it took too long, so it waits for other data or scripts
	middle  api.EntityID  // the entity that the script of the preview is on
	script  previewScript // what that says now
	first   scene.Extent  // everything there was to see at first; it stays until the preview starts over
	now     scene.Extent  // the same now
	framed  bool          // first is known
	bare    bool          // first is the game's screen, because there was nothing to see
	empty   int           // for how many updates there was nothing to see
	moved   bool          // it may look different from the last picture, and the user waits for it
	passed  int           // how many steps the last picture does not show

	picture picture
	pixels  []byte                    // of the picture
	sent    []byte                    // the pixels of the last picture; empty if the editor has none of this one
	sentFor editorlink.PreviewPicture // the rest of it
}

// previewScript is what the engine reads from the fields of api.PreviewScript.
type previewScript struct {
	Handles                                        []api.PreviewHandle
	Follows, Repeats, Spawned, Selects, Over, Dark bool
	Around                                         api.Vec3
	Held                                           []api.EntityRef
}

type copyResult struct {
	scripts *scripting.Manager
	log     *problemLog
	err     error
}

// close ends a previewer that is not used again.
func (p *previewer) close() {
	if p.scripts != nil {
		p.scripts.Close()
	}
	if p.copying != nil {
		go func() {
			if r := <-p.copying; r.scripts != nil {
				r.scripts.Close()
			}
		}()
	}
}

// update lets the preview go on by one update.
func (p *previewer) update(real *game, wanted editorlink.Preview) {
	copied := p.copyScripts(real)
	if p.scripts == nil {
		return
	}
	was := p.wanted
	p.wanted = wanted
	other := copied || p.game == nil || was.Of != wanted.Of || was.Version != wanted.Version
	stored := was.Data != wanted.Data
	if other || stored || !p.stopped {
		p.stopped = !p.scripts.Within(previewLimit, func() { p.goOn(real, was, other, stored) })
		if p.stopped {
			p.problem, p.told = fmt.Sprintf("the preview was stopped, because it was not done after %v", previewLimit), false
		}
	}
	if p.problem != "" && !p.told {
		p.told = real.editor.SendPreview(editorlink.PreviewPicture{ID: p.id, Of: p.wanted.Of, Problem: p.problem})
	}
}

// goOn does what the scripts have a part in. other says that the preview is of something
// else than before, and stored that the data is not the same.
func (p *previewer) goOn(real *game, was editorlink.Preview, other, stored bool) {
	switch repeats := p.script.Repeats; {
	case other || stored && !repeats:
		p.start(real)
	case stored && (p.stopped || p.problem != ""):
		p.startAgain(real)
	case p.changed(real, was, stored):
		p.step(real, moment) // also in a pause, the user sees what a drag does
		p.moved = true
		return
	}
	if p.wanted.Speed > 0 || !p.framed {
		p.step(real, p.wanted.Speed/window.UpdatesPerSecond)
	}
}

// startAgain is start for the same thing, so the view stays, also during a drag.
func (p *previewer) startAgain(real *game) {
	first, framed := p.first, p.framed
	p.start(real)
	p.first, p.framed = first, framed
}

// changed takes over what the user does while the preview goes on. It returns true if the
// scripts have to see it.
func (p *previewer) changed(real *game, was editorlink.Preview, stored bool) bool {
	if !reflect.DeepEqual(was.Wanted, p.wanted.Wanted) {
		p.moved = true
	}
	tries := !reflect.DeepEqual(was.Try, p.wanted.Try)
	remembers := !reflect.DeepEqual(was.Remembered, p.wanted.Remembered)
	reselected := !slices.Equal(was.Selected, p.wanted.Selected)
	selects := p.script.Selects && reselected
	if (tries || remembers || selects) && (!p.script.Follows && !p.script.Repeats || p.problem != "") {
		p.startAgain(real)
		return true
	}
	if tries || stored {
		if err := p.giveData(real); err != nil {
			p.problem = err.Error()
		}
	}
	drags := !slices.Equal(was.Handles, p.wanted.Handles)
	if drags {
		p.tell(movedField, p.wanted.Handles)
	}
	if remembers {
		p.tell(rememberedField, p.wanted.Remembered)
	}
	if reselected {
		p.tell(selectionField, p.wanted.Selected) // a later step can ask for it
	}
	some := tries || stored || drags || remembers || selects
	if some && p.script.Repeats {
		p.tell(changedField, true)
	}
	return some || reselected && p.script.Repeats // so that it says what is Held
}

// tell sets a field of the script of the preview.
func (p *previewer) tell(field api.FieldName, to any) {
	e := p.entity()
	if e == nil {
		return
	}
	v, err := value.Of(to)
	if err == nil {
		err = p.scripts.SetField(p.game.current.scripts[e.Components[0]], field, v)
	}
	if err != nil {
		p.problem = err.Error()
	}
}

// giveData gives the scripts the data of the real game, with what the user tries.
func (p *previewer) giveData(real *game) (err error) {
	tables := real.scripts.Data()
	if p.wanted.Try != nil {
		if tables, _, err = data.Apply(tables, p.wanted.Try); err != nil {
			return err
		}
	}
	return p.scripts.SetData(tables)
}

// copyScripts gets a new copy whenever the real game has new scripts. It returns true
// when one has come.
func (p *previewer) copyScripts(real *game) bool {
	if types := real.scripts.Types(); types != p.types && p.copying == nil {
		p.types = types
		done := make(chan copyResult, 1)
		p.copying = done
		go func() {
			log := &problemLog{}
			scripts, err := real.scripts.Copy(slog.New(log))
			done <- copyResult{scripts, log, err}
		}()
	}
	select {
	case r := <-p.copying:
		p.copying = nil
		if r.err != nil {
			if p.scripts == nil {
				real.logger().Error("previews do not work", "error", r.err)
			}
			return false // the real game says what is wrong with new scripts
		}
		if p.scripts != nil {
			p.scripts.Close()
		}
		p.scripts, p.log = r.scripts, r.log
		if p.game != nil {
			p.game.global, p.game.current = nil, nil // their scripts are gone
		}
		return true
	default:
		return false
	}
}

// start makes the entry from its beginning, in a new game that keeps only what takes
// long to load.
func (p *previewer) start(real *game) {
	old := p.game
	g := newGameWith(real.settings, p.scripts, noDisk())
	g.editor, g.log, g.alone, g.daylight, g.adjust = editorlink.None, slog.New(p.log), true, true, real.adjust
	if old != nil {
		old.end(old.global)
		old.end(old.current)
		g.images, g.models, g.files, g.fonts, g.plain = old.images, old.models, old.files, old.fonts, old.plain
	}
	p.game, p.log.first = g, ""
	p.problem, p.told, p.framed, p.bare, p.empty, p.script, p.sent = "", false, false, false, 0, previewScript{}, p.sent[:0]
	err := p.giveData(real)
	if err == nil {
		g.systems, err = newSystems(p.scripts.Systems())
	}
	if err == nil {
		g.global, err = g.newWorld(scene.State{Document: lookOf(real.global)})
	}
	var doc scene.Document
	if err == nil {
		doc, err = p.document()
	}
	if err == nil {
		g.current, err = g.newWorld(scene.State{Document: doc})
	}
	if err != nil {
		p.problem = err.Error()
	}
}

// lookOf returns a scene that has only what the Themes of a world say.
func lookOf(w *world) scene.Document {
	doc := scene.Document{Format: scene.Format}
	if w == nil {
		return doc
	}
	for _, e := range w.scene.Entities() {
		for _, c := range e.Components {
			if _, ok := c.Data.(*scene.Theme); !ok {
				continue
			}
			if fields, err := c.Fields(); err == nil { // a Theme always converts
				doc.Entities = append(doc.Entities, scene.EntityData{
					ID: scene.NewID(), Name: e.Name, Transform: scene.NewTransform(),
					Components: []scene.ComponentData{{Type: c.Type, Fields: fields}},
				})
			}
		}
	}
	return doc
}

// document returns the scene that shows the entry.
func (p *previewer) document() (scene.Document, error) {
	text := func(name api.FieldName, s string) api.Field {
		return api.Field{Name: name, Value: api.Value{Kind: api.KindString, String: s}}
	}
	p.middle = scene.NewID()
	moved, err := value.Of(p.wanted.Handles)
	if err != nil {
		return scene.Document{}, err
	}
	remembered, err := value.Of(p.wanted.Remembered)
	if err != nil {
		return scene.Document{}, err
	}
	selection, err := value.Of(p.wanted.Selected)
	return scene.Document{Format: scene.Format, Entities: []scene.EntityData{{
		ID: p.middle, Name: "Preview", Transform: scene.NewTransform(),
		Components: []scene.ComponentData{{Type: api.ScriptComponent, Fields: []api.Field{
			text(api.NameField, string(api.PreviewScript)),
			{Name: api.FieldsField, Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{
				text(tableField, string(p.wanted.Of.Table)), text(keyField, string(p.wanted.Of.Key)),
				{Name: movedField, Value: moved}, {Name: rememberedField, Value: remembered}, {Name: selectionField, Value: selection},
			}}},
		}}},
	}}}, err
}

// step lets some seconds pass. A preview with a problem stands still.
func (p *previewer) step(real *game, seconds float64) {
	if !p.framed {
		seconds = 1 / window.UpdatesPerSecond // also in a pause, there has to be something to see
	}
	if p.problem == "" {
		p.game.reloadImages()
		p.game.begin()
		p.game.step(seconds)
		p.passed++
		p.look(real)
	}
}

// look finds out what there is to see, and if something is wrong.
func (p *previewer) look(real *game) {
	around := p.script.Around
	if p.problem = p.game.ScriptProblem(); p.problem == "" {
		p.problem = p.log.first
	}
	if p.problem == "" {
		p.read()
	}
	if p.problem != "" {
		return
	}
	flat, solid := p.game.visible(), p.game.solid()
	hasAround := p.script.Around != api.Vec3{} && !p.script.Spawned
	if hasAround && p.script.Around != around { // also before there is anything to see
		p.now = p.extent(flat, solid)
		p.first, p.framed, p.bare = p.now, true, false
	}
	left := slices.ContainsFunc(flat, func(area scene.Rect) bool { return !p.framed || overlap(area, p.first.Screen) }) ||
		slices.ContainsFunc(solid, func(box scene.Box) bool { return !p.framed || p.first.World == nil || box.Overlaps(*p.first.World) })
	switch {
	case left:
		p.empty = 0
		if p.now = p.extent(flat, solid); !p.framed || p.bare && (p.now.World != nil || p.script.Spawned) {
			p.first, p.framed, p.bare = p.now, true, false
		}
	case hasAround || p.wanted.Surface && !p.script.Spawned:
		// It may be empty, so that the user can put the first thing there, or because
		// something is still to come.
		p.empty = 0
		if !p.framed {
			p.first, p.framed, p.bare = p.game.Extent(), true, true
			p.now = p.first
		}
	case p.empty < previewRest:
		p.empty++
	}
	switch {
	case p.script.Over || p.empty == previewRest && p.framed:
		p.start(real)
	case p.empty == previewRest:
		p.problem = "There is nothing to see."
	}
}

// read finds out what the script of the preview says.
func (p *previewer) read() {
	e := p.entity()
	if e == nil {
		return
	}
	fields, err := p.game.ScriptFields(e.Components[0])
	if err == nil {
		p.script = previewScript{}
		err = value.Into(api.Value{Kind: api.KindStruct, Fields: slices.DeleteFunc(fields, func(f api.Field) bool {
			_, isRead := reflect.TypeFor[previewScript]().FieldByName(string(f.Name))
			return !isRead
		})}, &p.script)
		p.game.dark, p.picture.black = p.script.Dark, p.script.Dark
	}
	if err != nil {
		p.problem = err.Error()
		return
	}
	for i, h := range p.script.Handles {
		for _, moved := range p.wanted.Handles {
			if moved.Name == h.Name {
				p.script.Handles[i].Place = moved.Place
			}
		}
	}
}

// extent returns how far what there is to see goes, with the handles and what the script wants
// to be seen. It has a World if anything is in 3D.
func (p *previewer) extent(flat []scene.Rect, solid []scene.Box) (all scene.Extent) {
	view := p.game.lens().camera
	switch half := p.script.Around.Mul(0.5); {
	case half.Z > 0:
		// An eye has room for the corners of a box, and those of a cube are √3 as far away as its
		// sides. Around is only about how far things go to each side, as it is in 2D.
		half = half.Mul(max(half.X, half.Y, half.Z) / half.Length())
		solid = append(solid, scene.Box{Min: half.Mul(-1), Max: half})
	case half != api.Vec3{}:
		flat = append(flat, view.Around(around(api.Vec2{X: p.script.Around.X, Y: p.script.Around.Y})))
	}
	for _, h := range p.script.Handles {
		if at := view.Apply(api.Vec2{X: h.Place.X, Y: h.Place.Y}); h.Is3D {
			solid = append(solid, scene.Box{Min: h.Place, Max: h.Place})
		} else {
			flat = append(flat, scene.Rect{Min: at, Max: at})
		}
	}
	if len(flat) > 0 {
		all.Screen = p.game.atLeast(union(flat))
	}
	for _, box := range solid {
		if all.World != nil {
			box = box.With(*all.World)
		}
		all.World = &box
	}
	return all
}

// entity returns the one that the script of the preview is on, or nil if it is gone.
func (p *previewer) entity() *scene.Entity {
	if p.game == nil || p.game.current == nil {
		return nil
	}
	return p.game.current.scene.Entity(p.middle)
}

// visible returns the area on the game's screen of everything there is to see, in pixels.
func (g *game) visible() (all []scene.Rect) {
	g.arrange()
	lens := g.lens()
	for _, e := range g.entities() {
		if e.Space() != nil {
			continue // it has no place on the screen of its own
		}
		look := lens.look(e)
		for _, c := range e.Components {
			v := g.visualOf(e, c)
			if v == nil || v.area().Min == v.area().Max {
				continue
			}
			all = append(all, look.Around(v.area()))
		}
	}
	for _, p := range g.drawnPictures() {
		if p.entity.Space() == nil {
			all = append(all, lens.look(p.entity).Mul(g.inLook(p)).Around(p.picture.visual.area()))
		}
	}
	return all
}

// Extent returns how far everything goes that the game shows now.
func (g *game) Extent() scene.Extent {
	screen := scene.Rect{Max: api.Vec2{X: float64(g.settings.Width), Y: float64(g.settings.Height)}}
	extent := scene.Extent{Screen: union(append(g.visible(), screen))}
	for _, box := range g.solid() {
		if extent.World != nil {
			box = extent.World.With(box)
		}
		extent.World = &box
	}
	return extent
}

// solid returns the box around each thing there is to see in the 3D world.
func (g *game) solid() (all []scene.Box) {
	// What always faces the camera is as large from everywhere.
	s, _ := g.sightOf(g.lensOf(&scene.Eye{Distance: 1}))
	add := func(shape []api.Vec3) {
		box := scene.Box{Min: shape[0], Max: shape[0]}
		for _, at := range shape {
			box = box.With(scene.Box{Min: at, Max: at})
		}
		all = append(all, box)
	}
	for _, e := range g.entities() {
		if e.Space() == nil {
			continue
		}
		for _, shape := range g.shapesIn3D(e, s) {
			add(shape)
		}
	}
	for _, p := range g.drawnPictures() {
		if at := p.entity.Space(); at != nil {
			unit := g.unit(p.entity)
			add(onPlaneOf(s.plane(at), p.entity.World().Mul(p.picture.inUnder(p.entity, unit)), p.picture.visual.area()))
		}
	}
	for i := range g.pictures.in3D {
		if box, ok := g.around3D(&g.pictures.in3D[i]); ok {
			all = append(all, box)
		}
	}
	return all
}

// union returns the smallest area that has all others in it. There must be one.
func union(areas []scene.Rect) scene.Rect {
	all := areas[0]
	for _, a := range areas[1:] {
		all.Min = api.Vec2{X: min(all.Min.X, a.Min.X), Y: min(all.Min.Y, a.Min.Y)}
		all.Max = api.Vec2{X: max(all.Max.X, a.Max.X), Y: max(all.Max.Y, a.Max.Y)}
	}
	return all
}

func overlap(a, b scene.Rect) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}

// atLeast returns an area that is large enough for a preview to look at, with another in
// its middle.
func (g *game) atLeast(seen scene.Rect) scene.Rect {
	least := previewShare * float64(g.settings.Height)
	grow := func(from, to *float64) {
		if more := (least - (*to - *from)) / 2; more > 0 {
			*from, *to = *from-more, *to+more
		}
	}
	grow(&seen.Min.X, &seen.Max.X)
	grow(&seen.Min.Y, &seen.Max.Y)
	return seen
}

// view returns the picture that the editor wants. Until the user looks somewhere else, it
// shows what there was to see at first.
func (p *previewer) view(real *game) editorlink.Wanted {
	wanted := p.wanted.Wanted
	look, eye := p.first.LookAll(p.game.screen(), wanted.Size, real.settings.WholeSteps)
	if wanted.Look == nil || (wanted.Eye == nil) != (eye == nil) { // or it is about what was here before
		wanted.Look, wanted.Eye = &look, eye
	}
	return wanted
}

// stepsPerPicture makes a preview that plays send 30 pictures a second: each one makes the
// editor draw a whole window.
const stepsPerPicture = window.UpdatesPerSecond / 30

// waits says if a picture is not needed yet.
func (p *previewer) waits() bool {
	plays := p.wanted.Speed > 0 && len(p.sent) > 0
	return !p.moved && (p.passed == 0 || plays && p.passed < stepsPerPicture)
}

// draw sends a picture if the preview looks different from the last one. Call it where
// the game is drawn.
func (p *previewer) draw(real *game) {
	if p.waits() || !p.framed || p.problem != "" || p.wanted.Size == (image.Point{}) {
		return
	}
	message := editorlink.PreviewPicture{
		ID: p.id, Of: p.wanted.Of, First: p.first, Now: p.now, Handles: p.script.Handles,
		Picture: p.picture.take(p.game, p.view(real)),
	}
	size := message.Picture.Size
	if n := 4 * size.X * size.Y; len(p.pixels) != n {
		p.pixels = make([]byte, n)
	}
	message.Picture.Read(p.pixels)
	message.Picture.Read = nil
	if e := p.entity(); e != nil && p.first.World == nil {
		message.View, message.Look, message.Entity = p.game.View(e), p.game.Look(e), e
	}
	if bytes.Equal(p.pixels, p.sent) && reflect.DeepEqual(message, p.sentFor) {
		p.moved, p.passed = false, 0
		return
	}
	p.sentFor = message
	message.Picture.Read = func(pixels []byte) { copy(pixels, p.pixels) }
	if real.editor.SendPreview(message) {
		p.sent, p.moved, p.passed = append(p.sent[:0], p.pixels...), false, 0
	} else {
		p.sent = p.sent[:0]
	}
}

// sized returns an empty target of a size, the old one if that fits.
func sized(old *graphics.Target, size image.Point) *graphics.Target {
	if old != nil && old.Bounds().Size() == size {
		old.Fill(color.Transparent)
		return old
	}
	if old != nil {
		old.Free()
	}
	return graphics.NewTarget(size)
}

// problemLog keeps the first warning or error, instead of writing any.
type problemLog struct{ first string }

func (l *problemLog) Enabled(_ context.Context, level slog.Level) bool {
	return level >= slog.LevelWarn
}

func (l *problemLog) Handle(_ context.Context, r slog.Record) error {
	if l.first != "" {
		return nil
	}
	l.first = r.Message
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "error" || a.Key == "detail" {
			l.first += ": " + a.Value.String()
		}
		return true
	})
	return nil
}

func (l *problemLog) WithAttrs([]slog.Attr) slog.Handler { return l }

func (l *problemLog) WithGroup(string) slog.Handler { return l }
