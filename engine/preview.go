package engine

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"log/slog"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/scripting"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

const (
	// previewMargin is how many pixels are around what a preview shows.
	previewMargin = 2
	// previewShare is the part of the screen's height that a preview shows at least, so
	// that small things look smaller than large ones.
	previewShare = 1. / 6
	// previewRest is how many updates a preview goes on when there is nothing left to
	// see, before it starts over.
	previewRest = 60
	// previewMost is how many times as wide and high as the screen a preview can be. It
	// keeps a mistake in the data from asking for a huge picture.
	previewMost = 4
	// previewRim is the part of the picture's width and height that is left free on each
	// side of what the editor wants to see.
	previewRim = 1. / 16
)

// previewer shows an entry of data by itself, for the editor. It runs a second, small
// game with its own copy of the scripts, so nothing that happens there gets to the real
// game. It does nothing while the editor asks for no entry. Use it in the loop.
type previewer struct {
	scripts *scripting.Manager
	types   *api.Types       // those of the real game when it was time to copy the scripts
	copying chan copyResult  // nil unless scripts are being copied
	log     *problemLog      // of scripts and game
	game    *game            // nil until there is something to show
	entry   editorlink.Entry // what it shows

	problem string     // why there is no picture
	told    bool       // the editor knows the problem
	middle  string     // the ID of the entity that the script of the preview is on
	near    scene.Rect // the part of the screen that has everything to see; it stays until the preview starts over
	framed  bool       // there is such a part
	part    scene.Rect // what the picture shows: near, and what the editor wants to see
	empty   int        // for how many updates there was nothing to see
	moved   bool       // it may look different from the last picture

	picture picture
	pixels  []byte      // of the picture
	sent    []byte      // the pixels of the last picture; empty if the editor has none of this entry
	sentFor image.Point // the size of that picture
	sentAt  [3]any      // where it showed things
}

type copyResult struct {
	scripts *scripting.Manager
	log     *problemLog
	err     error
}

// update lets the preview go on by one update, if the editor wants one.
func (p *previewer) update(real *game) {
	entry := real.editor.WantsEntry()
	if entry == nil {
		p.entry = editorlink.Entry{} // the next one starts from its beginning
		return
	}
	copied := p.copyScripts(real)
	if p.scripts == nil {
		return
	}
	if same := *entry; !copied && p.game != nil {
		if same.Space, same.Around = p.entry.Space, p.entry.Around; same == p.entry {
			if p.entry = *entry; p.framed {
				p.frame()
			}
			p.step(real)
			return
		}
	}
	p.entry = *entry
	p.start(real)
	p.step(real)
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
	g := newGameWith(real.config, p.scripts, noSaves())
	g.editor, g.log, g.alone = editorlink.None, slog.New(p.log), true
	if old != nil {
		old.end(old.global)
		old.end(old.current)
		g.images, g.files, g.fonts, g.plain = old.images, old.files, old.fonts, old.plain
	}
	p.game, p.log.first = g, ""
	p.problem, p.told, p.framed, p.empty, p.sent = "", false, false, 0, p.sent[:0]
	err := p.scripts.SetData(real.scripts.Data())
	if err == nil {
		g.global, err = g.newWorld(scene.State{Document: lookOf(real.global)})
	}
	if err == nil {
		g.current, err = g.newWorld(scene.State{Document: p.document()})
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
func (p *previewer) document() scene.Document {
	text := func(name, s string) api.Field {
		return api.Field{Name: name, Value: api.Value{Kind: api.KindString, String: s}}
	}
	p.middle = scene.NewID()
	return scene.Document{Format: scene.Format, Entities: []scene.EntityData{{
		ID: p.middle, Name: "Preview", Transform: scene.NewTransform(),
		Components: []scene.ComponentData{{Type: "Script", Fields: []api.Field{
			text("Name", api.PreviewScript),
			{Name: "Fields", Value: api.Value{Kind: api.KindStruct, Fields: []api.Field{text("Table", p.entry.Table), text("Key", p.entry.Key)}}},
		}}},
	}}}
}

// step lets one update pass. A preview with a problem stands still.
func (p *previewer) step(real *game) {
	if p.problem == "" {
		p.game.reloadImages()
		p.game.begin()
		p.game.step(1 / window.UpdatesPerSecond)
		p.moved = true
		p.look(real)
	}
	if p.problem != "" && !p.told {
		p.told = real.editor.SendEntry(editorlink.EntryPicture{Entry: p.entry, Problem: p.problem})
	}
}

// look finds out what there is to see, and if something is wrong.
func (p *previewer) look(real *game) {
	if p.problem = p.game.ScriptProblem(); p.problem == "" {
		p.problem = p.log.first
	}
	if p.problem != "" {
		return
	}
	seen := p.game.visible()
	left := slices.ContainsFunc(seen, func(area scene.Rect) bool { return !p.framed || overlap(area, p.near) })
	switch {
	case left && !p.framed:
		p.near, p.framed = p.game.around(union(seen)), true
		p.frame()
	case left:
		p.empty = 0
	case p.empty < previewRest:
		p.empty++
	case p.framed:
		p.start(real)
	default:
		p.problem = "There is nothing to see."
	}
}

// entity returns the one that the script of the preview is on, or nil if it is gone.
func (p *previewer) entity() *scene.Entity {
	if p.game == nil || p.game.current == nil {
		return nil
	}
	return p.game.current.scene.Entity(p.middle)
}

// frame decides what the picture shows. There must be a near part.
func (p *previewer) frame() {
	p.part, p.moved = p.near, true
	e, around := p.entity(), p.entry.Around
	if e == nil || around.Min == around.Max {
		return
	}
	at := e.Transform.Position
	around.Min, around.Max = api.Vec2{X: at.X + around.Min.X, Y: at.Y + around.Min.Y}, api.Vec2{X: at.X + around.Max.X, Y: at.Y + around.Max.Y}
	view := p.game.View(e)
	all := union([]scene.Rect{p.near, view.Around(around)})
	middle := view.Apply(at)
	// The side that is too far away is cut off, and the entity stays in the picture.
	cut := func(from, to, at float64, screen int) (float64, float64) {
		rim, most := previewRim*(to-from), previewMost*float64(screen)
		from, to = max(from-rim, at-most/2), min(to+rim, at+most/2)
		return math.Floor(from), math.Ceil(to)
	}
	p.part.Min.X, p.part.Max.X = cut(all.Min.X, all.Max.X, middle.X, p.game.config.Width)
	p.part.Min.Y, p.part.Max.Y = cut(all.Min.Y, all.Max.Y, middle.Y, p.game.config.Height)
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
	return all
}

// Extent returns how far everything goes that the game shows now.
func (g *game) Extent() scene.Extent {
	screen := scene.Rect{Max: api.Vec2{X: float64(g.config.Width), Y: float64(g.config.Height)}}
	extent := scene.Extent{Screen: union(append(g.visible(), screen))}
	// What always faces the camera is as large from everywhere.
	s, _ := g.sightOf(g.lensOf(&scene.Eye{Distance: 1}))
	for _, e := range g.entities() {
		if e.Space() == nil {
			continue
		}
		for _, shape := range g.shapesIn3D(e, s) {
			for _, at := range shape {
				box := scene.Box{Min: at, Max: at}
				if extent.World != nil {
					box = extent.World.With(box)
				}
				extent.World = &box
			}
		}
	}
	return extent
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

// around returns the part of the screen that a preview of something shows, in whole
// pixels. It is no larger than the screen.
func (g *game) around(seen scene.Rect) scene.Rect {
	least := previewShare * float64(g.config.Height)
	grow := func(from, to, most float64) (float64, float64) {
		length := min(max(to-from+2*previewMargin, least), most)
		start := math.Floor((from + to - length) / 2)
		return start, start + math.Ceil(length)
	}
	var part scene.Rect
	part.Min.X, part.Max.X = grow(seen.Min.X, seen.Max.X, float64(g.config.Width))
	part.Min.Y, part.Max.Y = grow(seen.Min.Y, seen.Max.Y, float64(g.config.Height))
	return part
}

// draw sends a picture if the preview looks different from the last one. Call it where
// the game is drawn.
func (p *previewer) draw(real *game) {
	space := p.entry.Space
	if !p.moved || !p.framed || p.problem != "" || space.X <= 0 || space.Y <= 0 {
		return
	}
	part := image.Pt(int(p.part.Max.X-p.part.Min.X), int(p.part.Max.Y-p.part.Min.Y))
	size := fit(part, space, real.config.WholeSteps)
	scale := float64(size.X) / float64(part.X)
	p.picture.draw(p.game, size, p.part.Min, scale, p.game.lens())
	if n := 4 * size.X * size.Y; len(p.pixels) != n {
		p.pixels = make([]byte, n)
	}
	p.picture.target.Read(p.pixels)
	message := editorlink.EntryPicture{Entry: p.entry, Entity: p.entity()}
	if message.Entity != nil {
		message.View, message.Look = p.game.View(message.Entity), p.game.Look(message.Entity)
	}
	at := [3]any{p.part.Min, message.View, message.Look}
	if size == p.sentFor && at == p.sentAt && bytes.Equal(p.pixels, p.sent) {
		p.moved = false
		return
	}
	message.Picture = editorlink.Picture{Size: size, Screen: part, Corner: p.part.Min, Scale: scale, Whole: real.config.WholeSteps, Read: func(pixels []byte) { copy(pixels, p.pixels) }}
	if real.editor.SendEntry(message) {
		p.sent, p.sentFor, p.sentAt, p.moved = append(p.sent[:0], p.pixels...), size, at, false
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
