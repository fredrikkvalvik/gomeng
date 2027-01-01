package ui

import (
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file has what the inspector of the main window shows of the selected entity.

// showState takes over the state of the selected entity.
func (m *model) showState(v session.View) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.state, m.name, m.readOnly, m.link = v.Selected, "", false, v.Link
	for _, e := range v.Entities {
		if v.Selected != nil && e.ID == v.Selected.ID {
			m.name, m.readOnly = e.Name, e.Running
		}
	}
	m.hasEntity.Set(v.Selected != nil && !m.readOnly)
	m.panel.followHandled()
}

// entityForm is the form of the selected entity. Use it with the model's mu held.
type entityForm struct {
	m     *model
	form  *form
	state *protocol.EntityState
	in3D  bool // it has a Transform3D
}

// showEntity updates the fields of the selected entity, and returns its rows. Call it with
// mu held.
func (m *model) showEntity() []row {
	m.panel.keepBrush()
	state := m.state
	if state == nil {
		return nil
	}
	form := &form{m: m.workbench, readOnly: m.readOnly, linked: m.link != nil}
	f := &entityForm{m: m, form: form, state: state, in3D: transform3DOf(state) >= 0}
	f.show(elementID(state.ID)+"/name", scene.OwnField{Component: scene.TransformIndex, Field: api.NameField}, stringRow, api.Value{Kind: api.KindString, String: m.name}, api.FieldShape{}, func(v api.Value) scene.Edit {
		return scene.Rename{Entity: state.ID, Name: scene.EntityName(v.String)}
	})
	form.rows = append(form.rows, m.templateRows(state.ID)...)
	f.transform()
	for i, c := range state.Components {
		f.component(i, c)
	}
	if m.readOnly || m.link != nil {
		return form.rows
	}
	return append(form.rows, row{kind: addRow, label: "Add component", key: elementID(state.ID) + "/add"})
}

// header begins the part of a component.
func (f *entityForm) header(component int, r row) {
	r.entity, r.component, r.key = f.state.ID, component, headerKey(f.state.ID, component)
	f.form.header(r)
}

// add adds the row of a field. known has the shapes of the fields, as far as there are any.
func (f *entityForm) add(component int, known []api.FieldShape, name api.FieldName, v api.Value) {
	kind, shape := kindOf(v), api.FieldShape{}
	if at := slices.IndexFunc(known, func(f api.FieldShape) bool { return f.Name == name }); at >= 0 {
		shape = known[at]
		kind = kindOfShape(shape.Shape)
	}
	entity := f.state.ID
	f.show(headerKey(entity, component)+"/"+elementID(name), scene.OwnField{Component: component, Field: name}, kind, v, shape, func(v api.Value) scene.Edit {
		return scene.SetField{Entity: entity, Component: component, Field: name, Value: v}
	})
}

// show is add for a row that is not simply that of its field. edit returns what changes it.
func (f *entityForm) show(key elementID, of scene.OwnField, kind rowKind, v api.Value, known api.FieldShape, edit func(api.Value) scene.Edit) {
	if known.Hidden {
		return
	}
	m, name := f.m, of.Field
	low, high := sliderOf(known)
	ofScript := of.Component != scene.TransformIndex && f.state.Components[of.Component].Script.IsSet()
	f.form.add(rowSpec{limits: limitsOf(known), low: low, high: high, strict: ofScript, link: m.linkRow(f.state, of), key: key, name: inWords(name), comment: m.comments.Get().Of(known), kind: kind, options: optionsFor(known.Shape, v), refers: known.Shape.Refers, required: !known.Optional, value: v, change: func(v api.Value) error {
		return m.edit(edit(v))
	}, changeItem: func(v api.Value, item int) error {
		made := edit(v)
		if set, ok := made.(scene.SetField); ok && set.Field == name { // or else it is not that vector
			set.Item = item
			made = set
		}
		return m.edit(made)
	}})
}

func (f *entityForm) transform() {
	f.header(scene.TransformIndex, row{label: "Transform", comment: f.m.comments.Get().OfType(scene.TransformFields()[0].In)})
	for _, field := range transformFields(f.state.Transform) {
		if f.in3D && slices.Contains([]api.FieldName{api.PositionField, api.RotationField, api.ScaleField}, field.Name) {
			continue // its Transform3D has those that count
		}
		f.add(scene.TransformIndex, scene.TransformFields(), field.Name, field.Value)
	}
}

func (f *entityForm) component(i int, c protocol.ComponentState) {
	m := f.m
	label := m.components.Title(c.Type)
	if c.Script.IsSet() {
		label += ": " + string(c.Script)
	}
	f.header(i, row{label: label, comment: componentComment(m.comments.Get(), m.components, m.types.Scripts, c.Type, c.Script), script: c.Script, overlays: overlaysFor(m.types.Overlays, c.Type, c.Script)})
	if c.Type == api.TilemapComponent {
		f.tilemap(i, c)
		return
	}
	if m.told && !m.components.Has(c.Type) && !f.form.folded {
		f.form.rows = append(f.form.rows, row{kind: problemRow, key: headerKey(f.state.ID, i) + "/problem", label: "The game has no " + string(c.Type)})
	}
	known := m.components.Fields(c.Type)
	if c.Script.IsSet() {
		known = m.scriptFields(c.Script)
	}
	on := m.scriptTarget(i, known, f.in3D)
	f.form.addTools(m.toolsOfScript(c.Script), on)
	if c.Type == api.SpriteComponent {
		entity := f.state.ID
		f.form.add(rowSpec{
			key: headerKey(entity, i) + "/picture", name: "Picture", kind: spriteRow, value: api.Value{Kind: api.KindStruct, Fields: c.Fields},
			change: func(v api.Value) error { return m.edit(spriteEdits(entity, i, c.Fields, v.Fields)) },
		})
	}
	for _, field := range c.Fields {
		inner, ok := on.all.At(on.types, api.PathTo(field.Name))
		if ok && c.Script.IsSet() && len(inner.Shape.Tools) == 0 && (isItems(inner.Shape) || isGroup(inner.Shape)) {
			f.form.addField(on, api.PathTo(field.Name), rowSpec{key: on.place + "/" + elementID(field.Name), link: m.linkRow(f.state, scene.OwnField{Component: i, Field: field.Name})})
			continue
		}
		f.add(i, known, field.Name, field.Value)
		if ok {
			f.form.addTools(inner.Shape.Tools, on.ofField(field.Name))
		}
	}
}

// scriptTarget returns the target for a component of the selected entity, whose fields known
// describes. Call it with mu held.
func (m *model) scriptTarget(i int, known []api.FieldShape, in3D bool) target {
	id, c := m.state.ID, m.state.Components[i]
	return target{
		at: session.ToolPlace{Place: session.Place{Entity: id}, Component: i}, in3D: in3D, place: headerKey(id, i),
		all: data.SpotOf(known, c.Fields, nil), types: m.types,
		set: func(field api.FieldName, v api.Value) error {
			return m.edit(scene.SetField{Entity: id, Component: i, Field: field, Value: v})
		},
		now: func() (target, bool) {
			if m.state == nil || m.state.ID != id || i >= len(m.state.Components) || m.state.Components[i].Script != c.Script {
				return target{}, false
			}
			return m.scriptTarget(i, m.scriptFields(c.Script), in3D), true
		},
	}
}

// scriptFields describes the fields of a script, if its name is not empty and the
// game has it. Call it with mu held.
func (m *model) scriptFields(name api.ScriptName) []api.FieldShape {
	if at := slices.IndexFunc(m.types.Scripts, func(t api.ScriptType) bool { return t.Name == name }); at >= 0 {
		return m.types.Scripts[at].Fields
	}
	return nil
}

// removeComponent takes the component under a header off the selected entity.
func (m *model) removeComponent(header row) {
	_ = m.edit(scene.RemoveComponent{Entity: header.entity, Index: header.component}) // edit shows the error
}

// edit makes an edit, or says why it could not be made.
func (m *model) edit(edit scene.Edit) error {
	if m.trying {
		m.session().Preview(edit)
		return nil
	}
	err := m.session().Edit(edit)
	m.report(err)
	return err
}

// componentHeader is headerElement for a component, or for an entry of a table.
func componentHeader(m *model, r row) fluidui.Element {
	more := overlayButtons(m, r)
	if r.script.IsSet() {
		more = append(more, iconButton(r.key+"/code", lucide.SquarePen, "Open the code of "+string(r.script), func() { m.openScript(r.script) }).
			WithTabStop(func() bool { return false }))
	}
	if r.to != (session.Place{}) {
		name, look := "Open its workbench", fluidui.Ghost
		if r.locked != "" {
			name, look = "Go to "+r.locked, fluidui.Secondary
		}
		more = append(more, iconButton(r.key+"/window", lucide.AppWindow, name, func() { m.openWorkbench(r.to) }).Variant(look).
			WithTabStop(func() bool { return false }))
	}
	if r.component != scene.TransformIndex && !r.readOnly { // every entity has a transform
		more = append(more, iconButton(r.key+"/remove", lucide.X, "Remove "+r.label, func() { m.removeComponent(r) }).
			WithTabStop(func() bool { return false }))
	}
	header := headerElement(m.workbench, r, more...)
	if !r.entity.IsSet() {
		return header
	}
	return tinted(header, m.panel.handledHeader, r.key)
}
