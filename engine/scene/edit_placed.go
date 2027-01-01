package scene

import (
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// SetLinks changes what links entities to their templates, but none of their values.
// Scene.Unlink and Scene.Follow make some.
type SetLinks struct{ Links []Link }

// Link is what the Placed of an entity becomes.
type Link struct {
	Entity api.EntityID
	Placed *Placed // nil for an ordinary entity
}

func (edit SetLinks) apply(s *Scene) (undo Edit, err error) {
	var back SetLinks
	for _, l := range edit.Links {
		e, err := s.find(l.Entity)
		if err != nil {
			return nil, err
		}
		back.Links = append(back.Links, Link{l.Entity, e.placed})
	}
	for _, l := range edit.Links {
		s.byID[l.Entity].placed = l.Placed.clone()
	}
	return back, nil
}

// setOwn notes that the value of a field is the entity's own, or that it follows the
// template. It does nothing for an entity without one, or for its place.
func (e *Entity) setOwn(component int, field FieldName, own bool) {
	if e.placed == nil || e.placed.Top == e.id && IsPlace(e.typeOf(component), field) {
		return
	}
	of := OwnField{component, field}
	e.placed = e.placed.clone()
	e.placed.setOwn(of, own)
}

// inTemplate returns an error if the entity is part of a placed template, and not the one
// at its top. The template decides which parts there are, and where.
func (s *Scene) inTemplate(e *Entity) error {
	if e.placed == nil || e.placed.Top == e.id {
		return nil
	}
	return s.withoutLink(e)
}

// withoutLink returns an error if the entity comes from a placed template.
func (s *Scene) withoutLink(e *Entity) error {
	if e.placed == nil {
		return nil
	}
	name := ""
	if top := s.byID[e.placed.Top]; top != nil && top.placed != nil {
		name = " " + top.placed.Template
	}
	return fmt.Errorf("%q comes from the template%s: change that there, or unlink it here first", e.Name, name)
}

// checkLinks says why entities cannot be in this order, or some not have the parent that
// they have. A file has only a link for each placed template, so its parts are together and
// nothing else is under them.
func checkLinks(entities, some []*Entity) error {
	seen := map[api.EntityID]bool{}
	var last api.EntityID
	for _, e := range entities {
		var top api.EntityID
		if e.placed != nil {
			top = e.placed.Top
		}
		if top != last && seen[top] {
			return errors.New("nothing can be between the parts of a placed template")
		}
		if top.IsSet() {
			seen[top] = true
		}
		last = top
	}
	for _, e := range some {
		p := e.parent
		if p == nil || p.placed == nil || p.placed.Top == p.id || e.placed != nil && e.placed.Top == p.placed.Top {
			continue
		}
		for p.placed.Top != p.id && p.parent != nil {
			p = p.parent
		}
		return fmt.Errorf("%q is part of a placed template: put %q under %q itself", e.parent.Name, e.Name, p.Name)
	}
	return nil
}

// Place returns the edit that places a template at the end, linked to it, and the ID that
// its top entity will have. The parent can be empty.
func (s *Scene) Place(t *Template, from api.TemplateRef, parent api.EntityID) (add AddEntities, id api.EntityID) {
	id = s.unusedID()
	add.Entities = t.placed(id)
	top := &add.Entities[t.root]
	top.Parent, top.Placed.Template = parent, from.String()
	for i := range add.Entities {
		add.At = append(add.At, len(s.entities)+i)
	}
	return add, id
}

// MakeTemplate returns what belongs in the file of a new template, made from an entity and
// everything that moves with it. What points to something else in the scene is empty there:
// Swap keeps it in the scene.
func (s *Scene) MakeTemplate(entity api.EntityID) (*Scene, error) {
	e, err := s.find(entity)
	if err != nil {
		return nil, err
	}
	if err := s.inTemplate(e); err != nil {
		return nil, err
	}
	if e.placed != nil {
		return nil, fmt.Errorf("%q comes from the template %s already: unlink it first", e.Name, e.placed.Template)
	}
	var none api.EntityID
	doc := Document{Format: Format}
	family, _ := s.family(e)
	for _, member := range family {
		data, err := member.data()
		if err != nil {
			return nil, err
		}
		if member == e {
			data.Parent, data.Transform.Position = none, api.Vec2{}
			if e.Is3D() {
				data.SetPosition3D(api.Vec3{})
			}
		}
		data.Components = redirected(data.Components, func(id api.EntityID) api.EntityID {
			if inFamily(family, id) {
				return id
			}
			return none
		})
		doc.Entities = append(doc.Entities, data)
	}
	made, _, err := s.types.FromDocument(doc)
	return made, err
}

func inFamily(family []*Entity, id api.EntityID) bool {
	return slices.ContainsFunc(family, func(e *Entity) bool { return e.id == id })
}

// Swap returns the edits that put a template in the place of the entity it was made from,
// linked and with the same ID. Everything keeps pointing to what it did: the rest of the scene
// to the parts, which have other IDs now, and the parts to the rest of the scene, with values
// of their own.
func (s *Scene) Swap(entity api.EntityID, t *Template, from api.TemplateRef) ([]Edit, error) {
	e, err := s.find(entity)
	if err != nil {
		return nil, err
	}
	before, err := e.data()
	if err != nil {
		return nil, err
	}
	family, places := s.family(e)
	add := AddEntities{Entities: t.placed(e.id)}
	top := &add.Entities[t.root]
	top.Parent, top.Placed.Template = before.Parent, from.String()
	top.Transform.Position, top.Transform.Rotation = before.Transform.Position, before.Transform.Rotation
	for i, c := range top.Components {
		if c.Type != api.Transform3DComponent {
			continue
		}
		was := before.Components[slices.IndexFunc(before.Components, func(c ComponentData) bool { return c.Type == api.Transform3DComponent })]
		fields := slices.Clone(c.Fields)
		for j, f := range fields {
			name := FieldName(f.Name)
			if at := indexOf(was.Fields, name); at >= 0 && IsPlace(c.Type, name) {
				fields[j] = was.Fields[at]
			}
		}
		top.Components[i].Fields = fields
	}
	at := places[slices.Index(family, e)] // but without those of its family that are before it
	for _, place := range places {
		if place < at {
			at--
		}
	}
	for i := range add.Entities {
		add.At = append(add.At, at+i)
	}
	edits := []Edit{RemoveEntity{entity}, add}
	partOf := func(id api.EntityID) api.EntityID {
		if id == e.id || !inFamily(family, id) {
			return id
		}
		return partID(e.id, id)
	}
	outside := func(id api.EntityID) bool { return !inFamily(family, id) }
	for _, other := range s.entities {
		data, err := other.data()
		if err != nil {
			return nil, err
		}
		member := slices.Contains(family, other)
		for i, c := range data.Components {
			for _, f := range c.settable() {
				name := FieldName(f.Name)
				v, changed := redirectedValue(f.Value, partOf)
				switch {
				case member && slices.ContainsFunc(PointsTo(f.Value), outside):
					part := &add.Entities[slices.IndexFunc(add.Entities, func(p EntityData) bool { return p.Placed.Part == other.id })]
					part.Components[i] = part.Components[i].with(name, v)
					part.Placed.setOwn(OwnField{i, name}, true)
				case !member && changed:
					edits = append(edits, SetField{Entity: other.id, Component: i, Field: name, Value: v})
				}
			}
		}
	}
	return edits, nil
}

// linked returns the entity at the top of the placed template that e belongs to, and all
// that come from it.
func (s *Scene) linked(id api.EntityID) (top *Entity, parts []*Entity, err error) {
	e, err := s.find(id)
	if err != nil {
		return nil, nil, err
	}
	if e.placed == nil {
		return nil, nil, fmt.Errorf("%q does not come from a template", e.Name)
	}
	if top, err = s.find(e.placed.Top); err != nil {
		return nil, nil, err
	}
	for _, other := range s.entities {
		if other.placed != nil && other.placed.Top == top.id {
			parts = append(parts, other)
		}
	}
	return top, parts, nil
}

// Unlink returns the edit that makes ordinary entities of a placed template, which keep
// all their values.
func (s *Scene) Unlink(entity api.EntityID) (Edit, error) {
	top, parts, err := s.linked(entity)
	if err != nil {
		return nil, err
	}
	if top.placed.Problem != "" {
		return nil, fmt.Errorf("%q cannot be unlinked, because nothing is known about it: %s", top.Name, top.placed.Problem)
	}
	var edit SetLinks
	for _, e := range parts {
		edit.Links = append(edit.Links, Link{Entity: e.id})
	}
	return edit, nil
}

// Follow returns the edit that makes a field follow the template again. t is the template
// of the entity.
func (s *Scene) Follow(t *Template, entity api.EntityID, component int, field FieldName) (Edit, error) {
	e, err := s.find(entity)
	if err != nil {
		return nil, err
	}
	if e.placed == nil {
		return nil, fmt.Errorf("%q does not come from a template", e.Name)
	}
	at := slices.IndexFunc(t.entities, func(part EntityData) bool { return part.ID == e.placed.Part })
	if at < 0 {
		return nil, fmt.Errorf("the template no longer has %q", e.Name)
	}
	part := t.placed(e.placed.Top)[at]
	if component == TransformIndex {
		v := part.transformValue(field)
		if field == NameField {
			return Rename{Entity: entity, Name: EntityName(v.String), Follow: true}, nil
		}
		return SetField{Entity: entity, Component: component, Field: field, Value: v, Follow: true}, nil
	}
	if component < 0 || component >= len(part.Components) || component >= len(e.Components) || part.Components[component].Type != e.typeOf(component) {
		return nil, fmt.Errorf("the template of %q no longer has component %d", e.Name, component)
	}
	// Without a kind, the script decides.
	return SetField{Entity: entity, Component: component, Field: field, Value: find(part.Components[component].settable(), field), Follow: true}, nil
}

// FollowAll returns the edits that make everything about a placed template follow it again,
// except for its place. It forgets the values that no longer fit too.
func (s *Scene) FollowAll(t *Template, entity api.EntityID) (edits []Edit, err error) {
	top, parts, err := s.linked(entity)
	if err != nil {
		return nil, err
	}
	for _, e := range parts {
		for _, own := range e.placed.Own {
			edit, err := s.Follow(t, e.id, own.Component, own.Field)
			if err != nil {
				return nil, err
			}
			edits = append(edits, edit)
		}
	}
	if len(top.placed.Kept) > 0 {
		link := top.placed.clone()
		link.Own, link.Kept = nil, nil
		edits = append(edits, SetLinks{[]Link{{top.id, link}}})
	}
	if len(edits) == 0 {
		return nil, fmt.Errorf("%q has no values of its own", top.Name)
	}
	return edits, nil
}
