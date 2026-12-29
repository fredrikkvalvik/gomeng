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

// blockField is a field of an entry that holds blocks: a list of them, or one or none.
// It has no values, because rows outlive those: an edit starts from what is there when
// the user makes it.
type blockField struct {
	owner session.Place
	name  string
	list  bool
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
func (f *form) addBlocks(place string, t session.Table, known api.FieldShape, v, start api.Value) {
	if f.folded {
		return
	}
	shape, _ := blockShape(known.Shape)
	of := blockField{owner: session.Place{Table: t.Name, Key: f.m.entry.Get()}, name: known.Name, list: known.Shape.Kind == api.KindList}
	place += "/" + known.Name
	blocks := blocksOf(orStart(v, start))
	top := row{kind: blocksRow, key: place + "/blocks", label: known.Name, blocks: of, lines: len(blocks), readOnly: f.readOnly}
	for _, k := range t.Types.Blocks[shape.Block-1].Kinds {
		top.options = append(top.options, fluidui.SelectOption{Value: k.Name, Label: k.Name})
	}
	f.rows = append(f.rows, top)
	for i, b := range blocks {
		key := placeOfBlock(place, i, b)
		f.rows = append(f.rows, row{
			kind: blockRow, key: key + "/block", label: blockName(b), blocks: of, at: i, lines: len(blocks), inside: true,
			readOnly: f.readOnly || v.Kind == 0 && !of.list, // that one is not in the file
		})
		f.addBlock(key, t, of, i, shape, b)
	}
}

// addBlock adds the fields of a block.
func (f *form) addBlock(place string, t session.Table, of blockField, at int, shape api.Shape, block api.Value) {
	kind, ok := data.BlockKind(*t.Types, shape, block)
	if !ok {
		f.rows = append(f.rows, row{kind: noteRow, key: place + "/unknown", label: "The game has no such kind for this", inside: true})
		return
	}
	for _, known := range t.Types.Structs[kind.Struct].Fields {
		v, start := valueIn(block.Fields, known.Name), valueIn(kind.Fresh, known.Name)
		f.add(rowSpec{
			key: place + "/" + known.Name, name: known.Name, kind: kindOfShape(known.Shape), inside: true,
			table: known.Shape.RefersTo, file: known.Shape.File, options: f.m.optionsFor(known.Shape, v, start),
			value: filledIn(v, start), start: start, optional: true, gizmo: known.Gizmo != "", limits: limitsOf("", known),
			change: func(v api.Value) error { return f.m.setBlockField(of, at, kind.Name, known.Name, v) },
		})
	}
}

// placeOfBlock is what the keys of a block's rows begin with. field is that of the
// field it is in.
func placeOfBlock(field string, at int, block api.Value) string {
	return field + "/" + strconv.Itoa(at) + "/" + value.KindOf(block)
}

// setBlockField changes a field of a block, if that is still of the same kind.
func (m *workbench) setBlockField(of blockField, at int, kind, field string, v api.Value) error {
	return m.editBlocks(of, func(blocks []api.Value) []api.Value {
		if at < len(blocks) && value.KindOf(blocks[at]) == kind {
			blocks[at].Fields = withField(blocks[at].Fields, field, v)
		}
		return blocks
	})
}

// withField returns fields with another value for one of them, or without it if the
// value has no kind.
func withField(fields []api.Field, name string, v api.Value) []api.Field {
	at := slices.IndexFunc(fields, func(f api.Field) bool { return f.Name == name })
	fields = slices.Clone(fields)
	switch {
	case at < 0 && v.Kind == 0:
	case at < 0:
		fields = append(fields, api.Field{Name: name, Value: v})
	case v.Kind == 0:
		fields = slices.Delete(fields, at, at+1)
	default:
		fields[at].Value = v
	}
	return fields
}

// editBlocks changes the blocks in a field, in one step. change gets a copy of the list
// as it is now, and can change it in place.
func (m *workbench) editBlocks(of blockField, change func([]api.Value) []api.Value) error {
	t := m.tableNamed(of.owner.Table)
	at := entryIndex(t, of.owner.Key)
	if at < 0 {
		return nil
	}
	now := orStart(valueIn(t.Entries[at].Fields, of.name), valueIn(t.Fresh, of.name))
	blocks := change(slices.Clone(blocksOf(now)))
	v := api.Value{Kind: api.KindList, List: blocks}
	if !of.list {
		v = api.Value{} // it goes back to what it starts with
		if len(blocks) > 0 {
			v = blocks[0]
		}
	}
	return m.editData(data.SetField{Table: of.owner.Table, Key: of.owner.Key, Field: of.name, Value: v})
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
	parts := []fluidui.Element{fluidui.Text(r.label).Muted().Truncate().Grow(1)}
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
