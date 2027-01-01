package ui

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// blockField is a field that holds blocks: a list of them, or one or none. It has no
// values, because rows outlive those: an edit starts from what is there when the user
// makes it.
type blockField struct {
	owner session.Place
	path  string // to the field, with a slash between its steps
	list  bool
}

// step returns what leads to a block from the field that it is in.
func (b blockField) step(at int) []string {
	if !b.list {
		return nil
	}
	return []string{strconv.Itoa(at)}
}

// blockShape returns the shape of the blocks in a field, or false if it has none.
func blockShape(shape api.Shape) (block api.Shape, ok bool) {
	if shape.Kind == api.KindList && shape.Item != nil {
		shape = *shape.Item
	}
	return shape, shape.Kind == api.KindStruct && shape.Block > 0
}

// blocksOf returns the blocks in the value of a field.
func blocksOf(v api.Value) []api.Value {
	switch v.Kind {
	case api.KindList:
		return v.List
	case api.KindStruct:
		return []api.Value{v}
	default:
	}
	return nil
}

// blockNames says which kinds of blocks a value has.
func blockNames(v api.Value) string {
	var names []string
	for _, b := range blocksOf(v) {
		names = append(names, blockName(b))
	}
	return strings.Join(names, ", ")
}

func blockName(block api.Value) string {
	if name := value.KindOf(block); name != "" {
		return name
	}
	return "(no kind)"
}

// addBlocks adds a field with blocks: a row to add one, and then for each block a row
// with its kind, and its fields.
func (f *form) addBlocks(of target, path []string, known data.Spot, as rowSpec) {
	if f.folded {
		return
	}
	shape, _ := blockShape(known.Shape)
	in := blockField{owner: of.at.Place, path: strings.Join(path, "/"), list: known.Shape.Kind == api.KindList}
	blocks := blocksOf(known.Now())
	top := row{kind: blocksRow, key: as.key + "/blocks", label: inWords(known.Name), comment: as.comment, blocks: in, lines: len(blocks), inside: as.inside, readOnly: f.readOnly}
	for _, k := range of.types.Blocks[shape.Block-1].Kinds {
		top.options = append(top.options, fluidui.SelectOption{Value: k.Name, Label: k.Name})
	}
	f.rows = append(f.rows, top)
	for i, b := range blocks {
		key := placeOfBlock(as.key, i, b)
		f.rows = append(f.rows, row{
			kind: blockRow, key: key + "/block", label: blockName(b), blocks: in, at: i, lines: len(blocks), inside: true,
			readOnly: f.readOnly || known.Value.Kind == 0 && !in.list, // that one is not in the file
		})
		place := slices.Concat(path, in.step(i))
		kind, ok := data.BlockKind(of.types, shape, b)
		if !ok {
			f.rows = append(f.rows, row{kind: noteRow, key: key + "/unknown", label: "The game has no such kind for this", inside: true})
			continue
		}
		for _, field := range of.types.Structs[kind.Struct].Fields {
			f.addField(whileKind(of, place, kind.Name), slices.Concat(place, []string{string(field.Name)}), rowSpec{key: key + "/" + string(field.Name), owner: as.owner, inside: true, optional: true})
		}
	}
}

// whileKind returns a target that is gone when a path no longer leads to a block of a kind.
func whileKind(of target, path []string, kind string) target {
	now := of.now
	of.now = func() (target, bool) {
		of, ok := now()
		if !ok {
			return target{}, false
		}
		block, ok := of.all.At(of.types, path...)
		return of, ok && value.KindOf(block.Now()) == kind
	}
	return of
}

// placeOfBlock is what the keys of a block's rows begin with. field is that of the
// field it is in.
func placeOfBlock(field string, at int, block api.Value) string {
	return field + "/" + strconv.Itoa(at) + "/" + value.KindOf(block)
}

// editBlocks changes the blocks in a field, in one step. change gets a copy of the list
// as it is now, and can change it in place.
func (m *workbench) editBlocks(of blockField, change func([]api.Value) []api.Value) error {
	m.mu.Lock()
	owner, ok := m.entryTarget(of.owner)
	m.mu.Unlock()
	if !ok {
		return nil
	}
	return m.changeAt(owner, strings.Split(of.path, "/"), func(now data.Spot) api.Value {
		blocks := change(slices.Clone(blocksOf(now.Now())))
		switch {
		case of.list:
			return api.Value{Kind: api.KindList, List: blocks}
		case len(blocks) > 0:
			return blocks[0]
		}
		return api.Value{} // it goes back to what it starts with
	})
}

// addBlock puts a new block after the others, or in the place of the only one.
func (m *workbench) addBlock(of blockField, kind string) {
	block := api.Value{Kind: api.KindStruct, Fields: []api.Field{{Name: api.BlockKindField, Value: api.Value{Kind: api.KindString, String: kind}}}}
	_ = m.editBlocks(of, func(blocks []api.Value) []api.Value { // it shows the error
		if !of.list {
			return []api.Value{block}
		}
		return append(blocks, block)
	})
}

func (m *workbench) moveBlock(r row, by int) {
	_ = m.editBlocks(r.blocks, func(blocks []api.Value) []api.Value {
		if to := r.at + by; r.at < len(blocks) && to >= 0 && to < len(blocks) {
			blocks[r.at], blocks[to] = blocks[to], blocks[r.at]
		}
		return blocks
	})
}

func (m *workbench) duplicateBlock(r row) {
	_ = m.editBlocks(r.blocks, func(blocks []api.Value) []api.Value {
		if r.at < len(blocks) {
			blocks = slices.Insert(blocks, r.at, blocks[r.at])
		}
		return blocks
	})
}

func (m *workbench) removeBlock(r row) {
	_ = m.editBlocks(r.blocks, func(blocks []api.Value) []api.Value {
		if r.at < len(blocks) {
			blocks = slices.Delete(blocks, r.at, r.at+1)
		}
		return blocks
	})
}

// blocksElement names the field, and has the menu for a new block.
func blocksElement(m *workbench, r row) fluidui.Element {
	parts := []fluidui.Element{wideName(m, fluidui.Text(r.label).Muted(), r.comment)}
	if !r.readOnly && len(r.options) > 0 {
		title := "Add"
		if !r.blocks.list && r.lines > 0 {
			title = "Change"
		}
		parts = append(parts, fluidui.NewDropdownMenu(title, fluidui.DropdownMenuProps{
			Variant: fluidui.Outline, Options: r.options, OnAction: func(kind string) { m.addBlock(r.blocks, kind) },
		}).ID(r.key+"/add").AccessibleName(title+" "+r.label).Height(fluidui.Px(rowHeight)))
	}
	return lineOf(r, parts...)
}

// blockElement is the first row of a block.
func blockElement(m *workbench, r row) fluidui.Element {
	parts := []fluidui.Element{fluidui.Text(r.label).Weight(600).Truncate().Grow(1)}
	button := func(id, icon, name string, enabled bool, do func()) {
		b := iconButton(r.key+"/"+id, icon, name, do).AccessibleName(name + " " + r.label)
		b.Widget.Disabled = !enabled
		parts = append(parts, b)
	}
	if r.blocks.list && !r.readOnly {
		button("up", "arrow-up", "Move up", r.at > 0, func() { m.moveBlock(r, -1) })
		button("down", "arrow-down", "Move down", r.at < r.lines-1, func() { m.moveBlock(r, 1) })
		button("duplicate", "copy", "Duplicate", true, func() { m.duplicateBlock(r) })
	}
	if !r.readOnly {
		button("remove", "trash", "Remove", true, func() { m.removeBlock(r) })
	}
	return lineOf(r, parts...)
}
