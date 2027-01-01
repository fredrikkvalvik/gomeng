package ui

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const paletteHeight = 180

// painting is what the scene panel keeps for it. It is for the UI thread, except for the brush.
type painting struct {
	// The mu of the workbench guards it, not that of the pictures: it belongs to the state of the
	// selected entity there.
	brush     *brush                    // nil if the user does not paint
	brushText *fluidui.Property[string] // what it does
	stroke    *stroke                   // nil unless a button is down
	pointed   api.Cell                  // the cell under the pointer
	pointing  bool                      // there is one
}

// brush is what the user paints with in the scene panel.
type brush struct {
	entity    api.EntityID
	component int // the index of its Tilemap
	tile      int // 0 is the eraser
}

// tilemapOf makes a Tilemap of a component's fields again.
func tilemapOf(c protocol.ComponentState) *scene.Tilemap {
	tiles := &scene.Tilemap{}
	for _, f := range c.Fields {
		_ = value.SetField(tiles, f.Name, f.Value) // they come from a Tilemap
	}
	return tiles
}

// brushed returns the brush and the map it is for, or nil if the user does not
// paint. Call it without the workbench's mu.
func (p *scenePanel) brushed() (*brush, *scene.Tilemap) {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	if p.brush == nil || p.m.state == nil {
		return nil, nil
	}
	return p.brush, tilemapOf(p.m.state.Components[p.brush.component])
}

// keepBrush puts the brush away if its map is no longer selected. Call it with
// the workbench's mu held.
func (p *scenePanel) keepBrush() {
	b, state := p.brush, p.m.state
	if b != nil && (state == nil || p.m.readOnly || state.ID != b.entity ||
		b.component >= len(state.Components) || state.Components[b.component].Type != api.TilemapComponent) {
		p.brush = nil
	}
	switch {
	case p.brush == nil:
		p.brushText.Set("Click a tile to paint with it")
	case p.brush.tile == 0:
		p.brushText.Set("Erasing")
	default:
		text := fmt.Sprintf("Painting tile %d", p.brush.tile)
		sheet := p.m.sheetAt(tilemapOf(state.Components[b.component]).Sheet)
		if sheet.IsMoving(p.brush.tile - 1) {
			text += " (animated)"
		}
		p.brushText.Set(text)
	}
}

// takeBrush begins or, with nil, ends painting.
func (p *scenePanel) takeBrush(b *brush) {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	p.brush = b
	p.m.rows.Set(p.m.showRows())
}

// tilemap adds the rows for a Tilemap.
func (f *entityForm) tilemap(i int, c protocol.ComponentState) {
	m, entity := f.m, f.state.ID
	tiles, key := tilemapOf(c), headerKey(entity, i)
	for _, field := range c.Fields {
		if field.Name == api.RowsField {
			f.show(key+"/Rows", scene.OwnField{Component: i, Field: api.SizeField}, vectorRow, sizeOf(tiles), api.FieldShape{Limits: &scene.MapLimits}, m.resize(entity, i))
			continue
		}
		f.add(i, m.components.Fields(c.Type), field.Name, field.Value)
	}
	if !f.form.folded && !m.readOnly && m.link == nil {
		f.form.rows = append(f.form.rows, row{kind: paletteRow, key: key + "/palette", entity: entity, component: i})
	}
	// Below the tiles, which must stay under the pointer when one is picked.
	if b := m.panel.brush; b != nil && b.component == i && b.tile > 0 && tiles.Sheet.IsSet() {
		f.form.add(m.groupsRow(key, tiles.Sheet, b.tile))
	}
}

// sizeOf shows the rows of a map as how many columns and rows there are.
func sizeOf(tiles *scene.Tilemap) api.Value {
	columns, rows := tiles.Size()
	size, _ := value.Of(api.Vec2{X: float64(columns), Y: float64(rows)}) // a Vec2 always converts
	return size
}

// resize makes the edit for another size of a map.
func (m *model) resize(entity api.EntityID, component int) func(api.Value) scene.Edit {
	return func(v api.Value) scene.Edit {
		whole := func(i int) int { return int(math.Round(v.List[i].Float)) }
		if m.trying {
			// The game loses the tiles outside a smaller map, so each try starts from all of them.
			d := m.dragged
			if d.tiles == nil {
				m.mu.Lock()
				d.tiles = tilemapOf(m.state.Components[component])
				m.mu.Unlock()
			}
			rows := make([][]int, whole(1))
			for y := range rows {
				rows[y] = make([]int, whole(0))
				for x := range rows[y] {
					rows[y][x] = d.tiles.Tile(api.Cell{X: x, Y: y})
				}
			}
			return scene.SetField{Entity: entity, Component: component, Field: api.RowsField, Value: valueOf(rows)}
		}
		return scene.ResizeTiles{Entity: entity, Component: component, Columns: whole(0), Rows: whole(1)}
	}
}

// groupsOf returns the keys of the groups that a frame is in.
func groupsOf(sheet *api.Sheet, frame int) string {
	var names []string
	for _, g := range sheet.Groups {
		if slices.Contains(g.Frames, frame) {
			names = append(names, g.Group.String())
		}
	}
	return strings.Join(names, ", ")
}

// regroup returns the groups of a sheet when a frame is in those with the keys in a
// text, and in no others.
func regroup(sheet *api.Sheet, frame int, text string) []api.FrameGroup {
	var names []string
	for name := range strings.SplitSeq(text, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	var groups []api.FrameGroup
	for _, g := range sheet.Groups {
		g.Frames = slices.DeleteFunc(slices.Clone(g.Frames), func(other int) bool { return other == frame })
		if at := slices.Index(names, g.Group.String()); at >= 0 {
			names = slices.Delete(names, at, at+1)
			g.Frames = append(g.Frames, frame)
			slices.Sort(g.Frames)
		}
		if len(g.Frames) > 0 {
			groups = append(groups, g)
		}
	}
	for _, name := range names {
		groups = append(groups, api.FrameGroup{Group: api.RefTo[api.TileGroupRef](name), Frames: []int{frame}})
	}
	return groups
}

// groupsRow lets the user change the groups of the tile that the brush has. They are
// in the sheet, so that is what changes. A group that is not there yet is made. Call it with
// mu held.
func (m *model) groupsRow(key elementID, sheet api.SheetRef, tile int) rowSpec {
	table, of := m.tableNamed(api.SheetTable), api.NewEntryKey(sheet.String())
	open := sheetIn(table, of)
	spec := rowSpec{
		key: key + "/Groups/" + elementID(strconv.Itoa(tile)), name: "Groups", kind: stringRow,
		value: api.Value{Kind: api.KindString, String: groupsOf(&open.sheet, tile-1)},
	}
	if whyReadOnly(table, of) != "" {
		spec.kind = readOnlyRow
	}
	from := session.Place{Scene: m.sceneFile.Get(), Entity: m.state.ID}
	spec.change = func(v api.Value) error {
		now := sheetIn(m.tableNamed(api.SheetTable), of)
		known := m.tableNamed(api.TileGroupTable)
		var edits []data.Edit
		var groups api.Value // without any, the file does not say so
		if all := regroup(&now.sheet, tile-1, v.String); len(all) > 0 {
			groups, _ = value.Of(all) // references and numbers always convert
			for _, g := range all {
				if key := api.NewEntryKey(g.Group.String()); data.EntryIndex(known.Entries, key) < 0 {
					edits = append(edits, data.Add{Table: api.TileGroupTable, Entry: api.DataEntry{Key: key}, At: len(known.Entries) + len(edits)})
				}
			}
		}
		return m.editDataAt(from, append(edits, data.SetField{Table: api.SheetTable, Key: of, Field: groupsField, Value: groups})...)
	}
	return spec
}

// palette shows the sheet of the selected map, to pick a tile from.
type palette struct {
	sheetPicture
	m     *model
	shown paintedPalette // what is on screen
}

// paintedPalette is everything that the look of a palette depends on.
type paintedPalette struct {
	dir    paths.OnDisk
	sheet  api.SheetRef
	tables *session.Table // the first one, which is another one when data has changed
	tile   int            // -1 if the user does not paint
}

// paletteElement is the row with the palette of a Tilemap.
func paletteElement(m *model, r row) fluidui.Element {
	p := &palette{m: m}
	surface := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Paint:   func(renderer *fluidui.Renderer, bounds fluidui.Rect) { p.paint(renderer, bounds, r) },
		Pointer: onSurface(func(event surfaceEvent) { p.pointer(event, r) }),
	}).ID(string(r.key)).AccessibleName("Tiles").Height(fluidui.Px(paletteHeight)).Width(fluidui.Percent(100))
	surface = inFrames(surface, func(*fluidui.UI) bool {
		if size, ok := m.sizeOnScreen(r.key); ok {
			p.arrange(size, r)
		}
		return p.now(r) != p.shown
	}, nil)
	tools := fluidui.FlexRow(
		iconButton(r.key+"/select", lucide.MousePointer, "Stop painting", func() { m.panel.takeBrush(nil) }),
		iconButton(r.key+"/erase", lucide.Eraser, "Erase", func() { m.panel.takeBrush(&brush{r.entity, r.component, 0}) }),
		fluidui.Text("").ID(string(r.key+"/brush")).BindText(m.panel.brushText).Muted().Grow(1),
	).Gap(space).Align(fluidui.AlignCenter).NoShrink()
	return fluidui.FlexColumn(tools, surface).Gap(space).Padding(space, 2*space).NoShrink()
}

func (p *palette) now(r row) paintedPalette {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	state := p.m.state
	if state == nil || state.ID != r.entity || r.component >= len(state.Components) {
		return p.shown // the row is about to go
	}
	now := paintedPalette{dir: p.m.dir.Get(), sheet: tilemapOf(state.Components[r.component]).Sheet, tables: p.m.tablesOf, tile: -1}
	if b := p.m.panel.brush; b != nil {
		now.tile = b.tile
	}
	return now
}

// sheet returns the sheet of the map.
func (p *palette) sheet(r row) api.Sheet {
	return p.m.sheetAt(p.now(r).sheet)
}

// arrange works out where the picture is on the surface, if there is one.
func (p *palette) arrange(size fluidui.Rect, r row) {
	p.scale = 0
	sheet := p.sheet(r)
	if !sheet.Image.IsSet() || p.loadImage(p.m.workbench, sheet.Image) != nil {
		return // the game says what is wrong too, with more words
	}
	p.scale = scaleFor(float64(p.size.X), float64(p.size.Y), size.W, size.H, p.m.density)
	p.where = fluidui.Rect{W: float64(p.size.X) * p.scale, H: float64(p.size.Y) * p.scale}
}

func (p *palette) paint(r *fluidui.Renderer, bounds fluidui.Rect, row row) {
	const mark = 5.0 // the size of the dot on animated tiles
	r.Fill(bounds, 0, r.Theme.Muted)
	p.shown, p.m.density = p.now(row), r.Scale()
	p.arrange(bounds, row)
	if p.scale == 0 {
		return
	}
	sheet := p.sheet(row)
	at := p.where
	at.X, at.Y = onPixel(bounds.X, r.Scale()), onPixel(bounds.Y, r.Scale())
	if !p.draw(r, at) {
		return
	}
	columns, rows := sheet.Grid(p.size)
	for frame := range columns * rows {
		box, _ := p.frameIn(at, &sheet, frame)
		r.Border(box, 0, 1, r.Theme.Border)
		if frame == p.shown.tile-1 {
			defer r.Border(box, 0, 2, r.Theme.Ring) // on top of those next to it
		}
		if sheet.IsMoving(frame) && min(box.W, box.H) > 2*mark {
			dot := fluidui.Rect{X: box.X + box.W - mark - 3, Y: box.Y + 3, W: mark, H: mark}
			r.Fill(fluidui.Rect{X: dot.X - 1, Y: dot.Y - 1, W: mark + 2, H: mark + 2}, mark/2+1, r.Theme.Background)
			r.Fill(dot, mark/2, r.Theme.Foreground) // to be seen on any tile
		}
	}
}

func (p *palette) pointer(event surfaceEvent, r row) {
	if event.phase != pointerDown {
		return
	}
	sheet := p.sheet(r)
	if frame, ok := p.frameAt(&sheet, event.X, event.Y); ok {
		p.m.panel.takeBrush(&brush{r.entity, r.component, frame + 1})
	}
}

// stroke is what is painted between pressing and releasing the button.
type stroke struct {
	brush  brush
	before *scene.Tilemap
	last   api.Cell
	edit   scene.PaintTiles // everything so far
}

var errPlaying = errors.New("pause the game to paint")

// paintWith handles the mouse while the user has a brush. at is on the game's
// screen.
func (p *scenePanel) paintWith(b *brush, tiles *scene.Tilemap, phase surfacePhase, at api.Vec2) {
	cell, ok := p.cellAt(b, tiles, at)
	p.pointAt(cell, ok && tiles.Has(cell))
	switch {
	case phase == pointerDown:
		if !p.canMove() {
			p.m.report(errPlaying)
			return
		}
		if ok {
			p.stroke = &stroke{brush: *b, before: tiles, last: cell, edit: scene.PaintTiles{Entity: b.entity, Component: b.component}}
			p.paintTo(cell)
		}
	case p.stroke == nil:
	case phase == pointerMove && ok:
		p.paintTo(cell)
	case phase == pointerUp:
		if ok {
			p.paintTo(cell)
		}
		done := p.stroke
		p.stroke = nil
		if len(done.edit.Tiles) > 0 {
			_ = p.m.edit(done.edit) // edit shows the error
		}
	}
}

// cellAt returns the cell of the brush's map at a point on the game's screen. It
// is false if the picture does not show where the map is yet.
func (p *scenePanel) cellAt(b *brush, tiles *scene.Tilemap, at api.Vec2) (api.Cell, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.newest == nil || p.newest.Selected == nil || p.newest.Selected.Entity != b.entity || tiles.CellSize.X <= 0 || tiles.CellSize.Y <= 0 {
		return api.Cell{}, false
	}
	on, ok := p.newest.Selected.ToMap(at)
	if !ok {
		return api.Cell{}, false
	}
	return tiles.CellAt(on), true
}

// paintTo paints from the last cell to another one, because a fast mouse skips
// some.
func (p *scenePanel) paintTo(cell api.Cell) {
	s := p.stroke
	var fresh []scene.PaintedTile
	for _, c := range cellsBetween(s.last, cell) {
		done := slices.ContainsFunc(s.edit.Tiles, func(t scene.PaintedTile) bool { return t.Cell == c })
		if !done && s.before.Has(c) && s.before.Tile(c) != s.brush.tile {
			t := scene.PaintedTile{Cell: c, Tile: s.brush.tile}
			fresh, s.edit.Tiles = append(fresh, t), append(s.edit.Tiles, t)
		}
	}
	s.last = cell
	if len(fresh) > 0 {
		p.m.session().Preview(scene.PaintTiles{Entity: s.edit.Entity, Component: s.brush.component, Tiles: fresh})
	}
}

// cellsBetween returns the cells on a line, with both ends.
func cellsBetween(from, to api.Cell) []api.Cell {
	steps := max(from.X-to.X, to.X-from.X, from.Y-to.Y, to.Y-from.Y)
	cells := []api.Cell{from}
	for i := 1; i <= steps; i++ {
		part := float64(i) / float64(steps)
		cells = append(cells, api.Cell{
			X: from.X + int(math.Round(float64(to.X-from.X)*part)),
			Y: from.Y + int(math.Round(float64(to.Y-from.Y)*part)),
		})
	}
	return cells
}

// unpaint puts back what the stroke has painted. It returns false if there is no
// stroke.
func (p *scenePanel) unpaint() bool {
	s := p.stroke
	if s == nil {
		return false
	}
	p.stroke = nil
	back := scene.PaintTiles{Entity: s.edit.Entity, Component: s.brush.component}
	for _, t := range s.edit.Tiles {
		back.Tiles = append(back.Tiles, scene.PaintedTile{Cell: t.Cell, Tile: s.before.Tile(t.Cell)})
	}
	if len(back.Tiles) > 0 {
		p.m.session().Preview(back)
	}
	return true
}

// pointAt marks the cell under the pointer.
func (p *scenePanel) pointAt(cell api.Cell, on bool) {
	if cell != p.pointed || on != p.pointing {
		p.pointed, p.pointing, p.stale = cell, on, true
	}
}

// paintPointed draws around the cell that the next stroke begins with. Call it
// with mu held.
func (p *scenePanel) paintPointed(tiles *scene.Tilemap, line func(points ...[2]float64)) {
	if !p.pointing || p.newest.Selected == nil {
		return
	}
	corner, size := tiles.Corner(p.pointed), tiles.CellSize
	var outline [][2]float64
	for _, by := range []api.Vec2{{}, {X: size.X}, size, {Y: size.Y}, {}} {
		at, ok := p.newest.Selected.FromMap(api.Vec2{X: corner.X + by.X, Y: corner.Y + by.Y})
		if !ok {
			return
		}
		x, y := p.shown.fromScreen(at)
		outline = append(outline, [2]float64{x, y})
	}
	line(outline...)
}
