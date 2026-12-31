package engine

import (
	"errors"
	"fmt"
	"iter"
	"math"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/editorlink"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// overlays are what only who makes the game sees, over the picture of it. Nothing in here is
// worked out before somebody looks.
type overlays struct {
	wanted editorlink.Overlays
	asking bool            // one is drawing, so nothing can change
	failed map[string]bool // those that stay off until the scripts reload, by their key

	listed bool // all has those of the systems and scripts that there are
	all    []overlay
	types  *api.Types // what Types returns, made from those of the scripts
	from   *api.Types

	fresh  bool // lines has those of this moment
	lines  []overlayLine
	places []api.Vec3 // of the lines
	strips draw.Lines // the same memory for every picture
	ends   []api.Vec2
	runs   []run
}

// overlay is one of a system, of a script or of the engine itself.
type overlay struct {
	api.OverlayType
	key  string // another one for each, also if they have the same name
	draw func(l *lines) error
}

// overlayLine is a path, or a circle.
type overlayLine struct {
	of          string // the name of the overlay
	quiet       bool   // it is off, but about the selected entity
	about       string // an ID, or empty
	in          onto
	first, last int // its places; for a circle its middle, and two ways from there to its edge
	closed      bool
	circle      bool
	color       api.Color
}

// onto is what the places of a line count on.
type onto struct {
	world bool          // the 3D world
	plane *scene.Entity // the 3D entity that has them on its plane, or nil
	fixed bool          // the game's screen, or else the scene
}

// changes stops an overlay that wants to change the game. Everything that changes something for
// a script or a system calls it.
func (g *game) changes() {
	if g.overlays.asking {
		panic(api.OnlyDraws)
	}
}

// listOverlays finds out which overlays there are. They stay the same until there are other
// systems or scripts.
func (g *game) listOverlays() {
	scripts := g.scripts.Types()
	if g.overlays.listed && g.overlays.from == scripts {
		return
	}
	all := []overlay{
		{OverlayType: api.OverlayType{Name: "Areas", Components: []string{"Area", "Button"}}, draw: g.drawAreas},
		{OverlayType: api.OverlayType{Name: "Hidden"}, draw: g.drawHidden},
	}
	for _, s := range g.systems {
		able, ok := s.System.(overlayer)
		if !ok || s.problem != "" {
			continue
		}
		var offered []api.Overlay
		if err := s.try(func() error { offered = able.Overlays(); return nil }); err != nil {
			g.stopSystem(s, err)
			continue
		}
		for i, o := range offered {
			made, err := g.overlayOf(s, o)
			if err != nil {
				g.failOnce("overlay not used", fmt.Errorf("system %s: %w", s.name(), err))
				continue
			}
			made.key = fmt.Sprintf("%s %d", s.name(), i)
			all = append(all, made)
		}
	}
	for _, s := range scripts.Scripts {
		if s.Overlay {
			all = append(all, overlay{
				OverlayType: api.OverlayType{Name: s.Name, Script: true}, key: "script " + s.Name,
				draw: func(l *lines) error { return g.drawScripts(s.Name, l) },
			})
		}
	}
	g.overlays.all, g.overlays.listed, g.overlays.fresh = all, true, false
	if types := overlayTypes(all); g.overlays.types == nil || g.overlays.from != scripts || !reflect.DeepEqual(types, g.overlays.types.Overlays) {
		described := *scripts
		described.Overlays = types
		g.overlays.types, g.overlays.from = &described, scripts
	}
}

// overlayOf checks an overlay of a system.
func (g *game) overlayOf(s *system, o api.Overlay) (made overlay, err error) {
	if o.Name == "" || o.Draw == nil {
		return made, errors.New("an overlay needs a Name and a Draw")
	}
	made.Name = o.Name
	for _, like := range o.For {
		name, ok := g.components.NameOf(reflect.TypeOf(like))
		if !ok {
			return made, fmt.Errorf("the overlay %s is For a %T, which is no component", o.Name, like)
		}
		made.Components = append(made.Components, name)
	}
	made.draw = func(l *lines) error {
		return s.try(func() error { o.Draw(systemGame{g}, l); return nil })
	}
	return made, nil
}

// overlayTypes describes overlays for the editor. Those with the same name are one there.
func overlayTypes(all []overlay) (types []api.OverlayType) {
	for _, o := range all {
		at := slices.IndexFunc(types, func(t api.OverlayType) bool { return t.Name == o.Name })
		if at < 0 {
			at = len(types)
			types = append(types, api.OverlayType{Name: o.Name})
		}
		types[at].Script = types[at].Script || o.Script
		types[at].Components = append(types[at].Components, o.Components...)
	}
	slices.SortFunc(types, func(a, b api.OverlayType) int { return strings.Compare(a.Name, b.Name) })
	return types
}

// isFor says if an overlay is for one of the components of an entity.
func (o overlay) isFor(e *scene.Entity) bool {
	return slices.ContainsFunc(e.Components, func(c *scene.Component) bool {
		if s, ok := c.Data.(*scene.Script); ok {
			return o.Script && s.Name == o.Name
		}
		return slices.Contains(o.Components, c.Type)
	})
}

// askOverlays collects the lines of all overlays that are wanted.
func (g *game) askOverlays() {
	o := &g.overlays
	if o.fresh {
		return
	}
	g.arrange()
	g.listOverlays()
	o.lines, o.places, o.fresh = o.lines[:0], o.places[:0], true
	selected := g.Entity(o.wanted.Selected)
	for _, one := range o.all {
		on := slices.Contains(o.wanted.On, one.Name)
		if o.failed[one.key] || !on && (selected == nil || !one.isFor(selected)) {
			continue
		}
		l := &lines{game: g, like: overlayLine{of: one.Name, quiet: !on}}
		if !on {
			l.only, l.beside = selected, true
		}
		l.clear()
		lines, places := len(o.lines), len(o.places)
		o.asking = true
		err := one.draw(l)
		o.asking = false
		if err != nil {
			o.lines, o.places = o.lines[:lines], o.places[:places]
			if o.failed == nil {
				o.failed = map[string]bool{}
			}
			o.failed[one.key] = true
			g.logger().Error("overlay turned off", "overlay", one.Name, "error", err)
		}
	}
}

// drawScripts draws the overlay of a script for every entity that has it.
func (g *game) drawScripts(name string, l *lines) error {
	for _, w := range g.worlds() {
		for e, c := range with(w.scene, api.Wanted{Script: name}) {
			id, attached := w.scripts[c]
			if !attached || l.only != nil && l.only != e {
				continue
			}
			l.clear()
			l.about(e)
			if err := g.scripts.Overlay(id, l); err != nil {
				return fmt.Errorf("entity %s: %w", e, err)
			}
		}
	}
	return nil
}

// drawAreas shows what reacts to the mouse.
func (g *game) drawAreas(l *lines) error {
	l.Color(api.Color{R: 0.35, G: 0.75, B: 1, A: 1})
	for e := range g.everything() {
		if !e.IsHidden() && l.about(e) {
			l.outline(e, g.touched(e))
		}
	}
	return nil
}

// drawHidden shows where hidden entities would be seen.
func (g *game) drawHidden(l *lines) error {
	l.Color(api.Color{R: 0.8, G: 0.55, B: 1, A: 1})
	for e := range g.everything() {
		if e.IsHidden() && l.about(e) {
			l.outline(e, g.seen(e))
		}
	}
	return nil
}

// everything goes through the entities of all scenes that run.
func (g *game) everything() iter.Seq[*scene.Entity] {
	return func(yield func(*scene.Entity) bool) {
		for _, w := range g.worlds() {
			for _, e := range w.scene.Entities() {
				if !yield(e) {
					return
				}
			}
		}
	}
}

// lines is the api.Lines that an overlay draws with.
type lines struct {
	game   *game
	only   *scene.Entity // the only entity that somebody looks at, or nil for all
	beside bool          // what is drawn now is not about it
	like   overlayLine   // what the next line has
	flat   scene.Matrix  // for places in 2D
	in3D   scene.Matrix3D
}

// clear makes the next lines about nothing.
func (l *lines) clear() {
	l.like.about, l.like.color = "", api.Color{R: 1, G: 0.85, B: 0.3, A: 1}
	l.like.in, l.flat, l.in3D = onto{}, scene.NewTransform().Matrix(), scene.Unmoved()
}

func (l *lines) About(on api.Subject) bool {
	e := l.game.Entity(on.Ref().String())
	l.beside = e == nil
	return e != nil && l.about(e)
}

func (l *lines) about(e *scene.Entity) bool {
	if l.beside = l.only != nil && l.only != e; l.beside {
		return false
	}
	l.like.about, l.flat, l.in3D = e.ID(), beside(e), scene.Unmoved()
	l.like.in = onto{plane: e.Space(), fixed: e.IsFixed()}
	if l.like.in.plane != nil {
		l.in3D = l.like.in.plane.Parent().World3D()
	}
	return true
}

func (l *lines) Color(c api.Color) { l.like.color = c }

func (l *lines) Path(through ...api.Vec2) { l.add2D(false, through...) }

func (l *lines) Loop(around ...api.Vec2) { l.add2D(true, around...) }

func (l *lines) Circle(middle api.Vec2, radius float64) {
	if l.beside {
		return
	}
	o := l.flat.Apply(api.Vec2{})
	right, down := l.flat.Apply(api.Vec2{X: radius}).Sub(o), l.flat.Apply(api.Vec2{Y: radius}).Sub(o)
	at := l.flat.Apply(middle)
	l.add(false, true, l.like.in, flatPlace(at), flatPlace(right), flatPlace(down))
}

func (l *lines) Path3D(through ...api.Vec3) { l.add3D(false, through...) }

func (l *lines) Loop3D(around ...api.Vec3) { l.add3D(true, around...) }

func (l *lines) Circle3D(middle, axis api.Vec3, radius float64) {
	if l.beside {
		return
	}
	axis = axis.Unit()
	aside := axis.Cross(api.Vec3{X: 1})
	if math.Abs(axis.X) > 0.9 {
		aside = axis.Cross(api.Vec3{Y: 1})
	}
	aside = aside.Unit()
	l.add(false, true, onto{world: true}, l.in3D.Apply(middle), l.in3D.Direct(aside.Mul(radius)), l.in3D.Direct(axis.Cross(aside).Mul(radius)))
}

func flatPlace(at api.Vec2) api.Vec3 { return api.Vec3{X: at.X, Y: at.Y} }

func (l *lines) add2D(closed bool, places ...api.Vec2) {
	if l.beside {
		return
	}
	all := &l.game.overlays.places
	first := len(*all)
	for _, p := range places {
		*all = append(*all, flatPlace(l.flat.Apply(p)))
	}
	l.keep(closed, false, l.like.in, first)
}

func (l *lines) add3D(closed bool, places ...api.Vec3) {
	if l.beside {
		return
	}
	all := &l.game.overlays.places
	first := len(*all)
	for _, p := range places {
		*all = append(*all, l.in3D.Apply(p))
	}
	l.keep(closed, false, onto{world: true}, first)
}

func (l *lines) add(closed, circle bool, in onto, places ...api.Vec3) {
	first := len(l.game.overlays.places)
	l.game.overlays.places = append(l.game.overlays.places, places...)
	l.keep(closed, circle, in, first)
}

// keep makes a line of the places that were added from first on.
func (l *lines) keep(closed, circle bool, in onto, first int) {
	o := &l.game.overlays
	sum := 0.
	for _, p := range o.places[first:] {
		sum += math.Abs(p.X) + math.Abs(p.Y) + math.Abs(p.Z)
	}
	if math.IsNaN(sum) || math.IsInf(sum, 0) {
		l.game.failOnce("line of an overlay not shown", fmt.Errorf("the overlay %s has a place that is not a number, or endless", l.like.of))
		o.places = o.places[:first]
		return
	}
	line := l.like
	line.in, line.closed, line.circle, line.first, line.last = in, closed, circle, first, len(o.places)
	o.lines = append(o.lines, line)
}

// outline draws around shapes of an entity.
func (l *lines) outline(e *scene.Entity, shapes []shape) {
	unit := l.game.unit(e)
	flat, in3D := l.flat, l.in3D
	l.flat, l.in3D = e.World().Mul(scene.Matrix{A: 1 / unit, D: 1 / unit}), e.World3D()
	for _, s := range shapes {
		switch s := s.(type) {
		case scene.Rect:
			corners := cornersOf(s)
			l.Loop(corners[:]...)
		case visual:
			corners := cornersOf(s.area())
			l.Loop(corners[:]...)
		case body:
			for _, t := range s.things {
				c := t.Around.Corners()
				for i, corner := range c {
					c[i] = t.Solid.Place.Apply(corner)
				}
				// The corners differ in one bit for each side.
				l.Loop3D(c[0], c[1], c[3], c[2])
				l.Loop3D(c[4], c[5], c[7], c[6])
				for i := range 4 {
					l.Path3D(c[i], c[i+4])
				}
			}
		}
	}
	l.flat, l.in3D = flat, in3D
}

// How overlays look, in pixels of the picture that they are drawn on.
const (
	overlayWidth = 2
	overlayEdge  = 1 // how far a dark line behind goes further, so that it is seen on every color
)

// drawOverlays draws the lines of the overlays over a picture. view turns places on the game's
// screen into places in target. The lines of what is off, but selected, are for the editor.
func (g *game) drawOverlays(target *graphics.Target, view scene.Matrix, lens lens, forEditor bool) {
	o := &g.overlays
	if len(o.wanted.On) == 0 && (!forEditor || o.wanted.Selected == "") {
		return
	}
	g.askOverlays()
	s, in3D := g.sightOf(lens)
	back, ok := s.picture.Inverse()
	seer := seer{in3D: in3D && ok, sight: s, back: view.Mul(back), flat: lens.eye == nil, screen: view, scene: view.Mul(lens.camera)}
	o.ends, o.runs = o.ends[:0], o.runs[:0]
	for _, l := range o.lines {
		if l.quiet && !forEditor {
			continue
		}
		o.ends = seer.add(o.ends, l, o.places)
		if n := len(o.runs); n > 0 && o.runs[n-1].color == l.color {
			o.runs[n-1].last = len(o.ends)
		} else {
			o.runs = append(o.runs, run{l.color, len(o.ends)})
		}
	}
	white, _ := g.plain.frame("#ffffff", "", unchanged)
	strip := func(ends []api.Vec2, width float64, tint graphics.Tint) {
		o.strips.Clear()
		o.strips.Width = width
		for i := 0; i < len(ends); i += 2 {
			o.strips.Add(ends[i], ends[i+1], target.Bounds())
		}
		o.strips.Draw(target, white.image, tint)
	}
	strip(o.ends, overlayWidth+2*overlayEdge, graphics.Tint{A: 0.4})
	first := 0
	for _, r := range o.runs {
		strip(o.ends[first:r.last], overlayWidth, tinted(graphics.White, r.color, false))
		first = r.last
	}
}

// run is where the lines of one color end.
type run struct {
	color api.Color
	last  int
}

// seer knows where the places of lines are on a picture.
type seer struct {
	flat          bool         // what is 2D can be seen
	screen, scene scene.Matrix // to the picture
	in3D          bool         // the 3D world can be seen
	sight         sight
	back          scene.Matrix // from the picture of the camera to this one
}

// add adds both ends of every straight piece of a line that can be seen.
func (s seer) add(ends []api.Vec2, l overlayLine, places []api.Vec3) []api.Vec2 {
	places = places[l.first:l.last]
	look, spatial := s.scene, l.in.world || l.in.plane != nil
	switch {
	case spatial && !s.in3D, !spatial && !s.flat:
		return ends
	case l.in.fixed:
		look = s.screen
	}
	plane := scene.Unmoved()
	if l.in.plane != nil && !l.in.world {
		plane = s.sight.plane(l.in.plane)
	}
	piece := func(a, b api.Vec3) {
		if !spatial {
			ends = append(ends, look.Apply(api.Vec2{X: a.X, Y: a.Y}), look.Apply(api.Vec2{X: b.X, Y: b.Y}))
		} else if from, to, ok := s.sight.camera.Line(plane.Apply(a), plane.Apply(b)); ok {
			ends = append(ends, s.back.Apply(from), s.back.Apply(to))
		}
	}
	if l.circle {
		pieces := 64
		if !spatial {
			// So many that nobody sees the corners.
			radius := max(places[1].Length(), places[2].Length()) * math.Hypot(look.A, look.B)
			pieces = int(min(max(4*math.Sqrt(radius), 12), 128))
		}
		last := places[0].Add(places[1])
		for i := range pieces {
			sin, cos := math.Sincos(2 * math.Pi * float64(i+1) / float64(pieces))
			next := places[0].Add(places[1].Mul(cos)).Add(places[2].Mul(sin))
			piece(last, next)
			last = next
		}
		return ends
	}
	for i := 1; i < len(places); i++ {
		piece(places[i-1], places[i])
	}
	if l.closed && len(places) > 2 {
		piece(places[len(places)-1], places[0])
	}
	return ends
}

// OverlayLine is a line of an overlay, for tests.
type OverlayLine struct {
	About api.EntityRef // nothing if it is about no entity
	// Places are in the scene, or on the game's screen for what is fixed there. Those in 2D
	// have no Z. A circle has only its middle.
	Places []api.Vec3
	Closed bool
	Radius float64 // 0 for what is no circle
	Color  api.Color
}

// Overlay returns the lines that an overlay with a name draws now. It is false if there is none
// with that name, or if it has failed.
func (s *Stage) Overlay(name string) (all []OverlayLine, ok bool) {
	g := s.g
	before := g.overlays.wanted
	g.overlays.wanted, g.overlays.fresh = editorlink.Overlays{On: []string{name}}, false
	g.askOverlays()
	g.overlays.wanted, g.overlays.fresh = before, false
	for _, l := range g.overlays.lines {
		places := g.overlays.places[l.first:l.last]
		made := OverlayLine{Closed: l.closed || l.circle, Color: l.color}
		if l.about != "" {
			made.About = entityRef(l.about)
		}
		if l.circle {
			made.Radius, places = places[1].Length(), places[:1]
		}
		made.Places = slices.Clone(places)
		all = append(all, made)
	}
	return all, slices.ContainsFunc(g.overlays.all, func(o overlay) bool { return o.Name == name && !g.overlays.failed[o.key] })
}

// ShowOverlays lets pictures have the overlays with these names from now on.
func (s *Stage) ShowOverlays(names ...string) {
	s.g.overlays.wanted = editorlink.Overlays{On: names}
}
