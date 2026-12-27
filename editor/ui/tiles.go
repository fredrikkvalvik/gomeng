package ui

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	_ "image/png" // the only image format games use
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/value"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const paletteHeight = 180

// brush is what the user paints with in the scene panel.
type brush struct {
	entity    string // an ID
	component int    // the index of its Tilemap
	tile      int    // 0 is the eraser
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
// paint. Call it without mu.
func (m *model) brushed() (*brush, *scene.Tilemap) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.brush == nil || m.state == nil {
		return nil, nil
	}
	return m.brush, tilemapOf(m.state.Components[m.brush.component])
}

// keepBrush puts the brush away if its map is no longer selected. Call it with
// mu held.
func (m *model) keepBrush() {
	b, state := m.brush, m.state
	if b != nil && (state == nil || m.readOnly || state.ID != b.entity ||
		b.component >= len(state.Components) || state.Components[b.component].Type != "Tilemap") {
		m.brush = nil
	}
	switch {
	case m.brush == nil:
		m.brushText.Set("Click a tile to paint with it")
	case m.brush.tile == 0:
		m.brushText.Set("Erasing")
	default:
		m.brushText.Set(fmt.Sprintf("Painting tile %d", m.brush.tile))
	}
}

// takeBrush begins or, with nil, ends painting.
func (m *model) takeBrush(b *brush) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.brush = b
	m.rows.Set(m.showEntity())
}

// sizeOf shows the rows of a map as how many columns and rows there are.
func sizeOf(tiles *scene.Tilemap) api.Value {
	columns, rows := tiles.Size()
	size, _ := value.Of(api.Vec2{X: float64(columns), Y: float64(rows)}) // a Vec2 always converts
	return size
}

func resize(entity string, component int) func(api.Value) scene.Edit {
	return func(v api.Value) scene.Edit {
		whole := func(i int) int { return int(math.Round(v.List[i].Float)) }
		return scene.ResizeTiles{Entity: entity, Component: component, Columns: whole(0), Rows: whole(1)}
	}
}

// groupsOf returns the names of the groups that a tile is in.
func groupsOf(tiles *scene.Tilemap, tile int) string {
	var names []string
	for name, members := range tiles.Groups {
		if slices.Contains(members, tile) {
			names = append(names, name)
		}
	}
	slices.Sort(names)
	return strings.Join(names, ", ")
}

// regroup returns the groups of a map when a tile is in those with the names in
// a text, and in no others.
func regroup(tiles *scene.Tilemap, tile int, text string) map[string][]int {
	groups := map[string][]int{}
	for name, members := range tiles.Groups {
		if rest := slices.DeleteFunc(slices.Clone(members), func(other int) bool { return other == tile }); len(rest) > 0 {
			groups[name] = rest
		}
	}
	for name := range strings.SplitSeq(text, ",") {
		if name = strings.TrimSpace(name); name != "" && !slices.Contains(groups[name], tile) {
			groups[name] = append(groups[name], tile)
			slices.Sort(groups[name])
		}
	}
	return groups
}

// regroupEdit is the edit for a text with the groups of the brush's tile.
func (m *model) regroupEdit(b brush) func(api.Value) scene.Edit {
	return func(v api.Value) scene.Edit {
		m.mu.Lock()
		defer m.mu.Unlock()
		tiles := &scene.Tilemap{}
		if m.state != nil && b.component < len(m.state.Components) {
			tiles = tilemapOf(m.state.Components[b.component])
		}
		groups, _ := value.Of(regroup(tiles, b.tile, v.String)) // lists of numbers always convert
		return scene.SetField{Entity: b.entity, Component: b.component, Field: "Groups", Value: groups}
	}
}

// palette shows the sheet of the selected map, to pick a tile from.
type palette struct {
	m       *model
	sheet   *fluidui.Bitmap
	size    image.Point // of the sheet, in its own pixels
	path    string
	changed time.Time // of the file

	shown paintedPalette // what is on screen
	where fluidui.Rect   // the sheet, relative to the surface
	scale float64
}

// paintedPalette is everything that the look of a palette depends on.
type paintedPalette struct {
	dir, image string
	tileSize   api.Vec2
	tile       int // -1 if the user does not paint
}

// paletteElement is the row with the palette of a Tilemap.
func paletteElement(m *model, r row) fluidui.Element {
	p := &palette{m: m}
	surface := fluidui.NewEmbeddedSurface(fluidui.EmbeddedSurfaceProps{
		Update:  func() bool { now, _ := p.now(r); return now != p.shown },
		Paint:   func(renderer *fluidui.Renderer, bounds fluidui.Rect) { p.paint(renderer, bounds, r) },
		Pointer: func(event fluidui.SurfacePointer) { p.pointer(event, r) },
	}).ID(r.key).AccessibleName("Tiles").Height(fluidui.Px(paletteHeight)).Width(fluidui.Percent(100))
	tools := fluidui.FlexRow(
		iconButton(r.key+"/select", "mouse-pointer", "Stop painting", func() { m.takeBrush(nil) }),
		iconButton(r.key+"/erase", "eraser", "Erase", func() { m.takeBrush(&brush{r.entity, r.component, 0}) }),
		fluidui.Text("").ID(r.key+"/brush").BindText(m.brushText).Muted().Grow(1),
	).Gap(space).Align(fluidui.AlignCenter).NoShrink()
	return fluidui.FlexColumn(tools, surface).Gap(space).Padding(space, 2*space).NoShrink()
}

func (p *palette) now(r row) (paintedPalette, *scene.Tilemap) {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	state := p.m.state
	if state == nil || state.ID != r.entity || r.component >= len(state.Components) {
		return p.shown, nil // the row is about to go
	}
	tiles := tilemapOf(state.Components[r.component])
	now := paintedPalette{dir: p.m.dir, image: tiles.Image, tileSize: tiles.TileSize, tile: -1}
	if p.m.brush != nil {
		now.tile = p.m.brush.tile
	}
	return now, tiles
}

func (p *palette) paint(r *fluidui.Renderer, bounds fluidui.Rect, row row) {
	r.Fill(bounds, 0, r.Theme.Muted)
	now, tiles := p.now(row)
	if tiles == nil {
		return
	}
	p.shown, p.scale = now, 0
	if tiles.Image == "" {
		return
	}
	if err := p.load(filepath.Join(now.dir, tiles.Image)); err != nil {
		return // the game says so too, with more words
	}
	p.scale = min(bounds.W/float64(p.size.X), bounds.H/float64(p.size.Y))
	if p.scale > 1 {
		p.scale = math.Floor(p.scale)
	}
	p.where = fluidui.Rect{W: float64(p.size.X) * p.scale, H: float64(p.size.Y) * p.scale}
	at := p.where
	at.X, at.Y = bounds.X, bounds.Y
	if err := r.DrawBitmap(at, p.sheet, fluidui.ImageFill, 0); err != nil {
		p.sheet = nil // so that it is loaded again
		return
	}
	columns, rows := p.grid(tiles)
	for tile := 1; tile <= columns*rows; tile++ {
		x, y := float64((tile-1)%columns), float64((tile-1)/columns)
		w, h := tiles.TileSize.X*p.scale, tiles.TileSize.Y*p.scale
		left, top := at.X+x*w, at.Y+y*h
		width, color := 1.0, r.Theme.Border
		if tile == now.tile {
			width, color = 2, r.Theme.Ring
		}
		defer r.Stroke([][2]float64{{left, top}, {left + w, top}, {left + w, top + h}, {left, top + h}, {left, top}}, width, color)
	}
}

// grid is how many tiles there are beside and below each other in the sheet.
func (p *palette) grid(tiles *scene.Tilemap) (columns, rows int) {
	if tiles.TileSize.X < 1 || tiles.TileSize.Y < 1 {
		return 0, 0
	}
	return p.size.X / int(tiles.TileSize.X), p.size.Y / int(tiles.TileSize.Y)
}

// load reads the sheet if it is another one than last time.
func (p *palette) load(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if p.sheet != nil && path == p.path && info.ModTime().Equal(p.changed) {
		return nil
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	picture, _, err := image.Decode(file)
	if err != nil {
		return err
	}
	sheet, err := fluidui.NewBitmap(enlarged(picture))
	if err != nil {
		return err
	}
	p.sheet, p.size, p.path, p.changed = sheet, picture.Bounds().Size(), path, info.ModTime()
	return nil
}

// enlarged makes small pictures larger with hard edges, because FluidUI would
// blur them.
func enlarged(picture image.Image) image.Image {
	const wanted = 1024
	size := picture.Bounds().Size()
	times := wanted / max(size.X, size.Y, 1)
	if times <= 1 {
		return picture
	}
	source := image.NewNRGBA(image.Rectangle{Max: size})
	draw.Draw(source, source.Bounds(), picture, picture.Bounds().Min, draw.Src)
	large := image.NewNRGBA(image.Rectangle{Max: size.Mul(times)})
	for y := range large.Rect.Max.Y {
		for x := range large.Rect.Max.X {
			copy(large.Pix[large.PixOffset(x, y):], source.Pix[source.PixOffset(x/times, y/times):][:4])
		}
	}
	return large
}

func (p *palette) pointer(event fluidui.SurfacePointer, r row) {
	_, tiles := p.now(r)
	if event.Phase != "down" || p.scale == 0 || tiles == nil {
		return
	}
	columns, rows := p.grid(tiles)
	x := int(math.Floor(event.X / p.scale / tiles.TileSize.X))
	y := int(math.Floor(event.Y / p.scale / tiles.TileSize.Y))
	if x >= 0 && y >= 0 && x < columns && y < rows {
		p.m.takeBrush(&brush{r.entity, r.component, y*columns + x + 1})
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
func (p *scenePanel) paintWith(b *brush, tiles *scene.Tilemap, phase string, at api.Vec2) {
	cell, ok := p.cellAt(b, tiles, at)
	p.pointAt(cell, ok && tiles.Has(cell))
	switch {
	case phase == "down":
		if !p.canMove() {
			p.m.report(errPlaying)
			return
		}
		if ok {
			p.stroke = &stroke{brush: *b, before: tiles, last: cell, edit: scene.PaintTiles{Entity: b.entity, Component: b.component}}
			p.paintTo(cell)
		}
	case p.stroke == nil:
	case phase == "move" && ok:
		p.paintTo(cell)
	case phase == "up":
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
	if p.newest == nil || p.newest.Selected == nil || p.newest.Selected.Entity != b.entity || tiles.TileSize.X <= 0 || tiles.TileSize.Y <= 0 {
		return api.Cell{}, false
	}
	inverse, ok := p.newest.Selected.World.Inverse()
	if !ok {
		return api.Cell{}, false
	}
	return tiles.CellAt(inverse.Apply(at)), true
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
		p.m.session().Preview(scene.PaintTiles{Entity: s.brush.entity, Component: s.brush.component, Tiles: fresh})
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
	back := scene.PaintTiles{Entity: s.brush.entity, Component: s.brush.component}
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
	corner, size := tiles.Corner(p.pointed), tiles.TileSize
	var outline [][2]float64
	for _, by := range []api.Vec2{{}, {X: size.X}, size, {Y: size.Y}, {}} {
		x, y := p.shown.fromScreen(p.newest.Selected.World.Apply(api.Vec2{X: corner.X + by.X, Y: corner.Y + by.Y}))
		outline = append(outline, [2]float64{x, y})
	}
	line(outline...)
}
