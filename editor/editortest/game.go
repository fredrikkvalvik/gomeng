package editortest

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/png" // the only image format games use
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/project"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const startScene paths.InGame = "scenes/main.toml"

// screenSize is that of every game here, in pixels.
var screenSize = image.Pt(640, 480)

// Game stands in for the game that the editor builds and runs. It has a real scene and the
// real scripts, which it takes edits to as a game does, but it never plays: scripts do not
// run, and its pictures are empty. TestGameIsLikeARealOne compares it to one.
//
// Places in its scenes are pixels on its screen.
type Game struct {
	t       testing.TB
	dir     paths.OnDisk
	settle  func() // lets the editor take in what has happened
	runGo   func() error
	takes   func() (build, start time.Duration) // see Outside
	preview func() int                          // the ID of the one in the window that the test is in

	mu            sync.Mutex
	edited        chan struct{} // closed when the code changes
	problem       string        // why the code does not build, or nothing
	refusal       string        // why the next edit is refused, or nothing
	run           *run          // what runs now, or ran last
	runs          int
	messagesHeard int
	last          []string // the newest messages, for when a test fails
	silent        bool
	waiting       []protocol.Message // what the game heard while it was silent
}

// run is one process of a game.
type run struct {
	conn        *protocol.Conn
	quit        chan error
	scene       *scene.Scene
	data        []api.DataTable
	host        *script.Host
	scripts     map[*scene.Component]int // the IDs in host
	written     []api.ScriptName         // those that are only in the project's files
	selected    api.EntityID
	show        protocol.Show
	standsStill bool // what the editor shows, see protocol.StandStill
	pictures    int  // of the scene that the editor got
	overlays    protocol.ShowOverlays
	previews    map[int]protocol.ShowPreview // those that the editor shows, by their ID
	hill        *scene.Box                   // what stands in all 3D previews, or nil
	begun       int                          // how often one of them has begun
	handles     []api.PreviewHandle          // in every preview
	playing     bool
	shown       []api.FieldName // the fields that a drag has shown other values of
	look        api.ToolAnswer  // what the tool that was used last looks like
	toolsUsed   int
	others      []beside
	current     paths.InGame    // the scene that the game has gone to, if that is not the open one
	told        protocol.Others // what the editor knows of those
}

func newGame(t testing.TB, dir paths.OnDisk) *Game {
	return &Game{
		t: t, dir: dir, edited: make(chan struct{}), settle: func() {}, preview: func() int { return 0 },
		runGo: func() error { return nil }, takes: func() (build, start time.Duration) { return 0, 0 },
	}
}

// Build is for the session, like Start and Clean.
func (g *Game) Build(ctx context.Context) (func(context.Context) bool, error) {
	buildTakes, _ := g.takes()
	if err := wait(ctx, buildTakes); err != nil {
		return func(context.Context) bool { return false }, err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	edited := g.edited
	changed := func(ctx context.Context) bool {
		select {
		case <-edited:
			return true
		case <-ctx.Done():
			return false
		}
	}
	if g.problem != "" {
		return changed, errors.New(g.problem)
	}
	return changed, g.runGo()
}

func (g *Game) Start(ctx context.Context) (<-chan net.Conn, <-chan error, error) {
	_, startTakes := g.takes()
	if err := wait(ctx, startTakes); err != nil {
		return nil, nil, err
	}
	theirs, ours := newConns()
	connected, exited := make(chan net.Conn, 1), make(chan error, 1)
	connected <- theirs
	go func() {
		defer ours.Close()
		exited <- g.play(ctx, protocol.NewConn(ours))
	}()
	return connected, exited, nil
}

// wait lets time pass, unless the editor gives up on the game first.
func wait(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// Folders finds the engine beside this package. The types of a test have their comments in the
// scripts of the project, if anywhere.
func (g *Game) Folders(_ context.Context, packages []string) (map[string]paths.OnDisk, error) {
	_, here, _, _ := runtime.Caller(0)
	module := strings.TrimSuffix(reflect.TypeFor[Game]().PkgPath(), "/editor/editortest")
	folders := map[string]paths.OnDisk{}
	for _, path := range packages {
		if strings.HasSuffix(path, "_test") {
			folders[path] = filekind.ScriptDir.OnDisk(g.dir)
		} else if in, ok := strings.CutPrefix(path, module); ok {
			folders[path] = paths.NewOnDisk(filepath.Join(filepath.Dir(here), "..", "..", in))
		}
	}
	return folders, nil
}

func (g *Game) Clean() {}

// Export makes a release that has only the scene that the game starts with.
func (g *Game) Export(context.Context) error {
	if err := g.runGo(); err != nil {
		return err
	}
	content, err := os.ReadFile(string(startScene.OnDisk(g.dir)))
	if err != nil {
		return err
	}
	release := startScene.OnDisk(project.Dir.OnDisk(g.dir))
	if err := os.MkdirAll(string(release.Folder()), 0o755); err != nil {
		return err
	}
	return os.WriteFile(string(release), content, 0o644)
}

// play does what a game does from its start to its end.
func (g *Game) play(ctx context.Context, conn *protocol.Conn) error {
	if err := conn.Send(protocol.Hello{Version: protocol.Version}); err != nil {
		return err
	}
	m, err := conn.Receive()
	if err != nil {
		return err
	}
	begin, ok := m.(protocol.Begin)
	if !ok {
		return fmt.Errorf("the editor's first message is %T, not Begin", m)
	}
	r := &run{conn: conn, quit: make(chan error, 1), data: begin.Data, playing: begin.Playing, host: script.NewHost(), previews: map[int]protocol.ShowPreview{}}
	scripts, err := r.loadScripts(g.dir)
	if err != nil {
		return err
	}
	g.mu.Lock()
	err = r.load(g.dir, begin.State)
	g.run = r
	g.runs++
	g.mu.Unlock()
	if err != nil {
		return errors.Join(err, conn.Send(protocol.Ready{Problem: err.Error()}))
	}
	for _, m := range append([]protocol.Message{protocol.Ready{}}, scripts...) {
		if err := conn.Send(m); err != nil {
			return err
		}
	}
	go g.listen(r)
	select {
	case err := <-r.quit:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (g *Game) listen(r *run) {
	for {
		m, err := r.conn.Receive()
		if err != nil {
			return
		}
		g.mu.Lock()
		g.messagesHeard++
		g.last = append(g.last, "to the game:   "+describe(m))
		if g.silent {
			g.waiting = append(g.waiting, m)
		} else {
			g.send(r, g.answer(r, m))
		}
		g.mu.Unlock()
	}
}

// send gives messages to the editor. It needs mu.
func (g *Game) send(r *run, messages []protocol.Message) {
	for _, m := range messages {
		if _, ok := m.(protocol.EntityState); !ok {
			g.last = append(g.last, "from the game: "+describe(m))
		}
		if r.conn.Send(m) != nil {
			break // the editor has gone, which Receive says too
		}
	}
	g.last = g.last[max(0, len(g.last)-12):]
}

// describe makes a message short enough to read.
func describe(m protocol.Message) string {
	switch m := m.(type) {
	case protocol.Picture:
		return fmt.Sprintf("Picture of %v", m.Size)
	case protocol.PreviewPicture:
		return fmt.Sprintf("PreviewPicture of %s %s %s", m.Of.Table, m.Of.Key, m.Problem)
	case protocol.Change:
		return fmt.Sprintf("Change %T%+v", m.Edit, m.Edit)
	case protocol.ChangeData:
		return fmt.Sprintf("ChangeData %T%+v", m.Edit, m.Edit)
	}
	text := fmt.Sprintf("%T%+v", m, m)
	return strings.TrimPrefix(text[:min(len(text), 200)], "protocol.")
}

// answer does what a message asks for. It needs mu.
func (g *Game) answer(r *run, m protocol.Message) (answers []protocol.Message) {
	switch m := m.(type) {
	case protocol.Select:
		r.selected = m.Entity
	case protocol.Change:
		if set, ok := m.Edit.(scene.SetField); ok && m.ID == 0 {
			r.shown = append(r.shown, set.Field)
		}
		if err := g.apply(r, m.Edit); err != nil {
			return []protocol.Message{protocol.Refused{ID: m.ID, Reason: err.Error()}}
		}
	case protocol.LoadData:
		r.data = m.Tables
	case protocol.ChangeData:
		edited, _, err := data.Apply(r.data, m.Edit)
		if err != nil {
			g.t.Errorf("the editor made an edit to data that the game cannot make: %v", err)
			return nil
		}
		r.data = edited
	case protocol.Show:
		r.show = m
	case protocol.ShowOverlays:
		r.overlays = m
		return nil
	case protocol.ShowPreview:
		if m.Space.X <= 0 || m.Space.Y <= 0 {
			delete(r.previews, m.ID)
			return nil
		}
		if was := r.previews[m.ID]; m.Of != was.Of || m.Round != was.Round {
			r.begun++
		}
		r.previews[m.ID] = m
		return []protocol.Message{r.previewPicture(m)}
	case protocol.Pick:
		return []protocol.Message{protocol.Picked{ID: m.ID, Hit: g.hit(r, m.At)}}
	case protocol.Measure:
		return []protocol.Message{protocol.Measured{ID: m.ID, Extent: scene.Extent{Screen: g.extent(r), World: r.extent3D()}}}
	case protocol.Touch:
		return []protocol.Message{protocol.Touched{ID: m.ID, Places: r.surface(m)}}
	case protocol.TouchPreview:
		return []protocol.Message{protocol.Touched{ID: m.ID, Places: r.previewSurface(m)}}
	case protocol.UseTool:
		r.toolsUsed++
		used := protocol.ToolUsed{ID: m.ID}
		answer, err := r.host.RunTool(m.Call)
		if err != nil {
			used.Problem = err.Error()
		}
		used.Answer, r.look = answer, answer
		return []protocol.Message{used}
	case protocol.Play:
		r.playing = m.Playing
	case protocol.StandStill:
		r.standsStill = m.On
	case protocol.Load:
		ready := protocol.Ready{}
		if err := r.load(g.dir, m.State); err != nil {
			ready.Problem = err.Error()
		}
		answers = append(answers, ready)
	case protocol.Save:
		doc, err := r.scene.Document()
		saved := protocol.Saved{State: scene.GameState{Current: scene.State{Document: doc}}}
		if err != nil {
			saved.Problem = err.Error()
		}
		return []protocol.Message{saved}
	default:
		g.t.Errorf("the game in the test does not know the message %T", m)
	}
	return append(append(answers, r.news()...), g.look(r)...)
}

// news is what the editor always gets to know, such as how the selected entity is.
func (r *run) news() (answers []protocol.Message) {
	answers = r.tellOthers()
	if e := r.entity(r.selected); e != nil {
		answers = append(answers, protocol.StateOf(e, r.fields))
	}
	return answers
}

// look is a picture of the scene, if the editor wants any.
func (g *Game) look(r *run) []protocol.Message {
	if r.show.Space.X <= 0 || r.show.Space.Y <= 0 {
		return nil
	}
	r.pictures++
	return []protocol.Message{g.picture(r)}
}

// moved tells the editor that the scripts have done something. It needs mu.
func (g *Game) moved(r *run) {
	news := r.news()
	if !r.playing || !r.standsStill {
		news = append(news, g.look(r)...)
	}
	g.send(r, news)
}

// gameTypes are the components of the engine and of the packages that the test imports.
func gameTypes() *scene.Catalogue { return scene.EngineTypes().With(api.Components()) }

func (r *run) load(dir paths.OnDisk, state scene.GameState) error {
	loaded, _, err := gameTypes().FromDocument(state.Current.Document)
	if err != nil {
		return err
	}
	r.scene, r.scripts, r.others, r.current = loaded, map[*scene.Component]int{}, nil, paths.NoFile
	settings, _ := data.SettingsIn(r.data)
	global := filekind.FileOf(settings.Global)
	if !settings.Global.IsSet() || state.Current.File == global {
		return nil
	}
	return r.runBeside(dir, global)
}

// place is all that a script gets of its game, because it does not run.
type place struct {
	api.Context
	entity api.EntityID
}

func (p place) Ref() api.EntityRef { return p.entity.Ref() }

// instance returns the ID of the script of a component in the host.
func (r *run) instance(c *scene.Component) (int, error) {
	if id, ok := r.scripts[c]; ok {
		return id, nil
	}
	id, from := len(r.scripts)+1, c.Data.(*scene.Script)
	if err := r.host.Create(id, from.Name, place{entity: r.withComponent(c)}); err != nil {
		return 0, err
	}
	for _, f := range from.Fields.Fields {
		_ = r.host.SetField(id, f.Name, f.Value) // a game keeps the default of what does not fit
	}
	r.scripts[c] = id
	return id, nil
}

// withComponent returns the entity that has a component.
func (r *run) withComponent(c *scene.Component) api.EntityID {
	for _, e := range r.all() {
		if slices.Contains(e.Components, c) {
			return e.ID()
		}
	}
	return api.NoEntity
}

func (r *run) fields(c *scene.Component) ([]api.Field, error) {
	if r.isWritten(c) {
		return nil, nil
	}
	id, err := r.instance(c)
	if err != nil {
		return nil, err
	}
	return r.host.Fields(id)
}

// apply makes an edit, or says why a game would not.
func (g *Game) apply(r *run, edit scene.Edit) error {
	if g.refusal != "" {
		defer func() { g.refusal = "" }()
		return errors.New(g.refusal)
	}
	if err := r.setInScripts(edit); err != nil {
		return err
	}
	lacked := g.lacking(r)
	undo, err := r.scene.Apply(edit)
	if err != nil {
		return err
	}
	for c, now := range g.lacking(r) {
		if lacked[c] != now {
			_, err := r.scene.Apply(undo)
			return errors.Join(errors.New(now), err)
		}
	}
	return nil
}

func (r *run) setInScripts(edit scene.Edit) error {
	switch edit := edit.(type) {
	case scene.SetField:
		return r.setInScript(edit)
	case scene.Together:
		for _, e := range edit.Edits {
			if err := r.setInScripts(e); err != nil {
				return err
			}
		}
	}
	return nil
}

func (r *run) setInScript(set scene.SetField) error {
	e, field := r.scene.Entity(set.Entity), string(set.Field)
	if e == nil || set.Component < 0 || set.Component >= len(e.Components) {
		return nil // the scene says what is wrong
	}
	c := e.Components[set.Component]
	if _, ok := c.Data.(*scene.Script); !ok {
		return nil
	}
	id, err := r.instance(c)
	if err != nil {
		return nil //nolint:nilerr // it is not running, so the edit is only for the scene
	}
	if set.Item > 0 {
		fields, err := r.host.Fields(id)
		if err != nil {
			return fmt.Errorf("entity %s: %w", e, err)
		}
		set.Value = set.Over(valueIn(fields, field))
	}
	if set.Value.Kind == 0 { // back to what the code says
		const fresh = 0 // no component has this ID
		if err := r.host.Create(fresh, c.Data.(*scene.Script).Name, place{entity: e.ID()}); err != nil {
			return err
		}
		fields, err := r.host.Fields(fresh)
		if err != nil {
			return err
		}
		set.Value = valueIn(fields, field)
	}
	if err := r.host.SetField(id, set.Field, set.Value); err != nil {
		return fmt.Errorf("entity %s: %w", e, err)
	}
	return nil
}

func valueIn(fields []api.Field, shown string) api.Value {
	if at := slices.IndexFunc(fields, func(f api.Field) bool { return isField(f.Name, shown) }); at >= 0 {
		return fields[at].Value
	}
	return api.Value{}
}

// lacking returns what is wrong with components, for those that need something that is not
// there.
func (g *Game) lacking(r *run) map[*scene.Component]string {
	lacking := map[*scene.Component]string{}
	for _, e := range r.scene.Entities() {
		for _, c := range e.Components {
			var err error
			switch of := c.Data.(type) {
			case *scene.Script:
				if r.isWritten(c) {
					continue
				}
				if _, err = r.instance(c); err != nil {
					err = fmt.Errorf("attach script: %w", err)
				}
			case *scene.Sprite:
				if of.Image.IsSet() {
					if _, err = fs.ReadFile(os.DirFS(string(g.dir)), of.Image.String()); err != nil {
						err = fmt.Errorf("load image: %w", err)
					}
				}
			default:
				err = r.scene.Types().Check(c)
			}
			if err != nil {
				lacking[c] = fmt.Sprintf("entity %s: %v", e, err)
			}
		}
	}
	return lacking
}

// areas returns what the components of an entity cover, in pixels around it.
func (g *Game) areas(r *run, e *scene.Entity) (areas []scene.Rect) {
	for _, c := range e.Components {
		switch of := c.Data.(type) {
		case *scene.Sprite:
			size := g.sizeOf(r, of)
			half := api.Vec2{X: float64(size.X) / 2, Y: float64(size.Y) / 2}
			areas = append(areas, scene.Rect{Min: api.Vec2{X: -half.X, Y: -half.Y}, Max: half})
		case *scene.Panel:
			size := g.sizeOfImage(of.Image)
			half := api.Vec2{X: cmp.Or(of.Size.X, float64(size.X)) / 2, Y: cmp.Or(of.Size.Y, float64(size.Y)) / 2}
			areas = append(areas, scene.Rect{Min: api.Vec2{X: -half.X, Y: -half.Y}, Max: half})
		case *scene.Tilemap:
			columns, rows := of.Size()
			areas = append(areas, scene.Rect{Max: api.Vec2{X: float64(columns) * of.CellSize.X, Y: float64(rows) * of.CellSize.Y}})
		}
	}
	return areas
}

// sizeOf returns how large a sprite is, which is nothing if its image is not there.
func (g *Game) sizeOf(r *run, of *scene.Sprite) image.Point {
	path := of.Image
	if of.Sheet.IsSet() {
		sheet := r.sheet(api.NewEntryKey(of.Sheet.String()))
		if sheet.FrameSize != (api.Vec2{}) {
			return image.Pt(int(sheet.FrameSize.X), int(sheet.FrameSize.Y))
		}
		path = sheet.Image
	}
	return g.sizeOfImage(path)
}

// sizeOfImage returns the size of a file, which is nothing if it is not there.
func (g *Game) sizeOfImage(path api.ImageRef) image.Point {
	file, err := os.Open(string(filekind.FileOf(path).OnDisk(g.dir)))
	if err != nil {
		return image.Point{}
	}
	defer file.Close()
	config, _, err := image.DecodeConfig(file)
	if err != nil {
		return image.Point{}
	}
	return image.Pt(config.Width, config.Height)
}

func (r *run) sheet(key api.EntryKey) (sheet api.Sheet) {
	for _, t := range r.data {
		for _, e := range t.Entries {
			if t.Name == api.SheetTable && e.Key == key {
				_ = value.Fill(&sheet, e.Fields) // what does not fit is as if it were not there
			}
		}
	}
	return sheet
}

func (g *Game) placementOf(r *run, e *scene.Entity) *protocol.Placement {
	view := scene.NewTransform().Matrix()
	placed := protocol.PlacementOf(e, view, view.Mul(e.World()), g.areas(r, e))
	placed.Outline = r.outline(e)
	return placed
}

// hit returns the topmost entity at a point on the screen, or nil.
func (g *Game) hit(r *run, at api.Vec2) *protocol.Placement {
	if r.show.Eye != nil && r.in3D() {
		return g.hitInWorld(r, at)
	}
	var top *scene.Entity
	for _, e := range r.all() {
		back, ok := e.World().Inverse()
		if !ok || e.IsHidden() || e.Space() != nil || top != nil && e.Transform.Layer < top.Transform.Layer {
			continue
		}
		in := back.Apply(at)
		if slices.ContainsFunc(g.areas(r, e), func(a scene.Rect) bool {
			return in.X >= a.Min.X && in.X < a.Max.X && in.Y >= a.Min.Y && in.Y < a.Max.Y
		}) {
			top = e
		}
	}
	if top == nil {
		if _, _, ok := r.sight(); ok { // the world is behind everything that is 2D
			return g.hitInWorld(r, at)
		}
		return nil
	}
	return g.placementOf(r, top)
}

// extent returns the area with the screen and everything else in it.
func (g *Game) extent(r *run) scene.Rect {
	all := scene.Rect{Max: api.Vec2{X: float64(screenSize.X), Y: float64(screenSize.Y)}}
	for _, e := range r.scene.Entities() {
		for _, a := range g.areas(r, e) {
			for _, corner := range []api.Vec2{a.Min, a.Max, {X: a.Min.X, Y: a.Max.Y}, {X: a.Max.X, Y: a.Min.Y}} {
				at := e.World().Apply(corner)
				all.Min = api.Vec2{X: min(all.Min.X, at.X), Y: min(all.Min.Y, at.Y)}
				all.Max = api.Vec2{X: max(all.Max.X, at.X), Y: max(all.Max.Y, at.Y)}
			}
		}
	}
	return all
}

func (g *Game) picture(r *run) protocol.Picture {
	look := scene.WholeScreen(screenSize, r.show.Space, false)
	if r.show.Look != nil {
		look = *r.show.Look
	}
	p := protocol.Picture{
		Size: r.show.Space, Screen: screenSize, Corner: look.Corner(r.show.Space), Scale: look.Scale,
		Scene: scene.NewTransform().Matrix(), Unit: 1, Pixels: make([]byte, 4*r.show.Space.X*r.show.Space.Y),
	}
	if r.show.Eye != nil && r.in3D() {
		world := worldFrom(r.show.Eye.Place())
		p.Eye, p.World = true, &world
	}
	if e := r.entity(r.selected); e != nil && (!p.Eye || e.Space() != nil) {
		p.Selected = g.placementOf(r, e)
	}
	return p
}
