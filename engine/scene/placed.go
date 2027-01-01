package scene

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Placed says that an entity comes from a template that is placed in a scene, and stays
// linked to it. The file of the scene has only the link and what was set there. The rest
// is filled in when the file is read, so everything else sees ordinary entities.
type Placed struct {
	Template api.TemplateRef // for the entity at its top; empty for the others
	Top      api.EntityID    // that of the entity at the top, also for that one itself
	Part     api.EntityID    // the one that the entity has in the template
	Own      []OwnField
	Kept     []KeptValue // for the one at the top
	Problem  string      // why nothing is filled in, for the one at the top
}

// OwnField is a field whose value was set in the scene, so that it does not follow the
// template. The place of the entity at the top never does, and is not among them.
type OwnField struct {
	Component int           // index in Entity.Components, or TransformIndex
	Field     api.FieldName // api.NameField, or as in SetField
}

// KeptValue is a value for something that the template does not have. It stays in the
// file, because the template may get it back.
type KeptValue struct {
	Part      api.EntityID      // the one in the template, or empty for the one at the top
	Component api.ComponentName // or empty for the entity itself and for a script
	Script    api.ScriptName    // for the field of a script
	Nth       int               // which one it is if the entity has several, from 1; 0 is the first too
	Field     api.FieldName
	Value     api.Value
	Why       string // what is wrong with it
}

func (k KeptValue) String() string {
	parts := slices.DeleteFunc([]string{string(k.Part), string(k.Component), string(k.Script), string(k.Field)}, func(s string) bool { return s == "" })
	return strings.Join(parts, ", ")
}

func (p *Placed) clone() *Placed {
	if p == nil {
		return nil
	}
	c := *p
	c.Own, c.Kept = slices.Clone(p.Own), slices.Clone(p.Kept)
	return &c
}

// setOwn adds a field to Own or takes it out. They have an order, so that the same ones are
// always stored in the same way.
func (p *Placed) setOwn(of OwnField, own bool) {
	at, there := slices.BinarySearchFunc(p.Own, of, compareOwn)
	switch {
	case own && !there:
		p.Own = slices.Insert(p.Own, at, of)
	case !own && there:
		p.Own = slices.Delete(p.Own, at, at+1)
	}
	if len(p.Own) == 0 {
		p.Own = nil
	}
}

func compareOwn(a, b OwnField) int {
	return cmp.Or(cmp.Compare(a.Component, b.Component), cmp.Compare(a.Field, b.Field))
}

// isTop says if the entity is the one at the top of a placed template.
func (e EntityData) isTop() bool { return e.Placed != nil && e.Placed.Top == e.ID }

// IsPlace says if a field is part of where an entity is, which never comes from the
// template for the one at the top.
func IsPlace(component api.ComponentName, field api.FieldName) bool {
	return (!component.IsSet() || component == api.Transform3DComponent) && (field == api.PositionField || field == api.RotationField)
}

// Placed returns what links the entity to a template, or nil. Do not change it.
func (e *Entity) Placed() *Placed { return e.placed }

// IsOwn says if the value of a field was set in the scene and not in the template. It is
// also true for an entity that does not come from one.
func (e *Entity) IsOwn(component int, field api.FieldName) bool {
	if e.placed == nil || slices.Contains(e.placed.Own, OwnField{component, field}) {
		return true
	}
	return e.placed.Top == e.id && IsPlace(e.typeOf(component), field)
}

// typeOf returns the type of a component, or nothing for the transform.
func (e *Entity) typeOf(component int) api.ComponentName {
	if component < 0 || component >= len(e.Components) {
		return api.NoComponent
	}
	return e.Components[component].Type
}

// OwnFields returns those of the fields of a component that IsOwn is true for.
func (e *Entity) OwnFields(component int, fields []api.Field) []api.Field {
	if e.placed == nil {
		return fields
	}
	return slices.DeleteFunc(slices.Clone(fields), func(f api.Field) bool { return !e.IsOwn(component, f.Name) })
}

// LinkProblems says what is wrong with the placed templates: those that are not there,
// and values that no longer fit.
func (s *Scene) LinkProblems() (problems []string) {
	for _, e := range s.entities {
		if e.placed == nil {
			continue
		}
		if e.placed.Problem != "" {
			problems = append(problems, fmt.Sprintf("entity %s: %s", e, e.placed.Problem))
			continue // the values are waiting for it
		}
		for _, k := range e.placed.Kept {
			problems = append(problems, fmt.Sprintf("entity %s: the value set for %s is not used: %s", e, k, k.Why))
		}
		for _, own := range e.placed.Own {
			if own.Component < 0 || own.Component >= len(e.Components) || e.Components[own.Component].Data == nil {
				continue
			}
			if c := e.Components[own.Component]; find(c.unknown, own.Field).Kind != 0 {
				problems = append(problems, fmt.Sprintf("entity %s: the value set for %s, %s does not fit", e, c.Type, own.Field))
			}
		}
	}
	return problems
}

// filler fills in placed templates.
type filler struct {
	types *Catalogue
	files fs.FS          // those of the game
	open  []paths.InGame // the paths of the files that are being read, each because of the one before
	loop  *error         // gets the error for templates that hold each other, if it is not nil
}

// fill replaces every link in a document that was just read by the entities of its
// template. One that cannot be filled in stays an empty entity that says why.
func (f filler) fill(doc *Document) (warnings []string) {
	type loaded struct {
		t   *Template
		err error
	}
	templates := map[api.TemplateRef]loaded{}
	var entities []EntityData
	for _, e := range doc.Entities {
		if e.Placed == nil {
			entities = append(entities, e)
			continue
		}
		template := e.Placed.Template
		l, ok := templates[template]
		if !ok {
			var unused []string
			l.t, unused, l.err = f.template(template)
			for _, w := range unused {
				warnings = append(warnings, fmt.Sprintf("template %s: %s", template, w))
			}
			templates[template] = l
		}
		if l.err != nil {
			e.Name, e.Placed.Problem = template.String(), l.err.Error()
			entities = append(entities, e)
			continue
		}
		entities = append(entities, l.t.fillIn(e, f.types)...)
	}
	doc.Entities = entities
	return warnings
}

func (f filler) template(template api.TemplateRef) (*Template, []string, error) {
	file := filekind.FileOf(template)
	if at := slices.Index(f.open, file); at >= 0 {
		names := make([]string, 0, len(f.open))
		for _, open := range append(slices.Clone(f.open[at:]), file) {
			names = append(names, string(filekind.NameOf(open)))
		}
		err := errors.New("the templates hold each other: " + strings.Join(names, ", "))
		if f.loop != nil {
			*f.loop = err
		}
		return nil, nil, err
	}
	if f.files == nil {
		return nil, nil, fmt.Errorf("there is no template %s", template)
	}
	t, warnings, err := f.load(file)
	if errors.Is(err, fs.ErrNotExist) {
		err = fmt.Errorf("there is no template %s", template)
	}
	return t, warnings, err
}

func partID(top, part api.EntityID) api.EntityID {
	return api.MustEntityID(string(top) + "." + string(part))
}

// placed returns the entities of the template as they are with the given ID for the one
// at the top. The IDs of the others follow from it, so they are always the same, and so does
// what points from one to another.
func (t *Template) placed(top api.EntityID) []EntityData {
	root := t.entities[t.root].ID
	id := func(part api.EntityID) api.EntityID {
		if part == root {
			return top
		}
		return partID(top, part)
	}
	entities := make([]EntityData, len(t.entities))
	for i, e := range t.entities {
		e.Placed = &Placed{Top: top, Part: e.ID}
		e.ID, e.Unknown = id(e.ID), nil
		if e.Parent.IsSet() {
			e.Parent = id(e.Parent)
		}
		e.Components = slices.Clone(e.Components)
		if t.points {
			e.Components = redirected(e.Components, id)
		}
		entities[i] = e
	}
	return entities
}

// fillIn returns what a link from a file stands for.
func (t *Template) fillIn(link EntityData, types *Catalogue) []EntityData {
	entities := t.placed(link.ID)
	top := &entities[t.root]
	top.Parent, top.Unknown = link.Parent, link.Unknown
	top.Transform.Position, top.Transform.Rotation = link.Transform.Position, link.Transform.Rotation
	top.Placed.Template = link.Placed.Template
	for _, k := range link.Placed.Kept {
		e := top
		if k.Part.IsSet() {
			at := slices.IndexFunc(entities, func(e EntityData) bool { return e.Placed.Part == k.Part })
			if at < 0 {
				k.Why = "the template has no such part"
				top.Placed.Kept = append(top.Placed.Kept, k)
				continue
			}
			e = &entities[at]
		}
		component, err := e.setKept(k, types)
		if err != nil {
			k.Why = err.Error()
			top.Placed.Kept = append(top.Placed.Kept, k)
		} else if e != top || !IsPlace(k.Component, k.Field) || k.Script.IsSet() {
			e.Placed.setOwn(OwnField{component, k.Field}, true)
		}
	}
	return entities
}

// setKept puts a value from a file in its field, and returns the component that has it.
func (e *EntityData) setKept(k KeptValue, types *Catalogue) (component int, err error) {
	if !k.Component.IsSet() && !k.Script.IsSet() {
		if k.Field == api.NameField {
			return TransformIndex, value.Into(k.Value, &e.Name)
		}
		return TransformIndex, value.SetField(&e.Transform, k.Field, k.Value)
	}
	left := max(1, k.Nth)
	for i, c := range e.Components {
		if typ, script := c.names(); typ != k.Component || script != k.Script {
			continue
		}
		if left--; left > 0 {
			continue
		}
		if !k.Script.IsSet() && types.Has(c.Type) && find(c.Fields, k.Field).Kind == 0 {
			return 0, errors.New("the component has no such field")
		}
		e.Components[i] = c.with(k.Field, k.Value)
		return i, nil
	}
	return 0, errors.New("the template has no such component there")
}

// names returns the type of a component or, for a script, its name instead.
func (c ComponentData) names() (component api.ComponentName, script api.ScriptName) {
	if c.Type == api.ScriptComponent {
		return api.NoComponent, api.NewScriptName(find(c.Fields, api.NameField).String)
	}
	return c.Type, api.NoScript
}

// link returns what a file has about a placed template. parts are its entities, with the
// one at the top among them. It is the reverse of fillIn.
func link(parts []EntityData) (link EntityData) {
	var kept []KeptValue
	for _, e := range parts {
		k := KeptValue{Part: e.Placed.Part}
		own := slices.Clone(e.Placed.Own)
		if e.isTop() {
			link, k.Part = e, api.NoEntity
			for i, c := range e.Components {
				if c.Type == api.Transform3DComponent {
					own = append(own, OwnField{i, api.PositionField}, OwnField{i, api.RotationField})
				}
			}
		}
		slices.SortFunc(own, compareOwn)
		for _, o := range own {
			k := k
			k.Field = o.Field
			if o.Component == TransformIndex {
				k.Value = e.transformValue(o.Field)
			} else {
				c := e.Components[o.Component]
				k.Component, k.Script = c.names()
				for _, other := range e.Components[:o.Component] {
					if component, script := other.names(); component == k.Component && script == k.Script {
						k.Nth = max(1, k.Nth) + 1
					}
				}
				k.Value = find(c.settable(), o.Field)
			}
			kept = append(kept, k)
		}
	}
	link.Placed = link.Placed.clone()
	link.Placed.Kept = append(kept, link.Placed.Kept...)
	return link
}

func (e EntityData) transformValue(field api.FieldName) api.Value {
	if field == api.NameField {
		return api.Value{Kind: api.KindString, String: e.Name}
	}
	fields, err := value.Fields(&e.Transform)
	if err != nil {
		return api.Value{} // it cannot fail: a Transform has only plain fields
	}
	return find(fields, field)
}

// links returns the entities that a file has: those of the scene itself, and one for each
// placed template, where the first of its entities is.
func links(entities []EntityData) (stored []EntityData) {
	parts := map[api.EntityID][]EntityData{}
	for _, e := range entities {
		if e.Placed != nil {
			parts[e.Placed.Top] = append(parts[e.Placed.Top], e)
		}
	}
	for _, e := range entities {
		if e.Placed == nil {
			stored = append(stored, e)
		} else if all, ok := parts[e.Placed.Top]; ok {
			stored = append(stored, link(all))
			delete(parts, e.Placed.Top)
		}
	}
	return stored
}
