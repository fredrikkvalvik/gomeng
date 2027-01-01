package scene

import (
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Whoever copies entities also has to change what points from one to another. Values say for
// themselves that they point to an entity, so that this needs no types: a scene can be copied
// while the code of its game does not compile.

// redirect makes everything in entities that points to one of ids point to what that has for
// it. The entities do not share components that this changes with others.
func redirect(entities []EntityData, ids map[api.EntityID]api.EntityID) {
	to := func(id api.EntityID) api.EntityID {
		if other, ok := ids[id]; ok {
			return other
		}
		return id
	}
	for i, e := range entities {
		entities[i].Components = redirected(e.Components, to)
		if e.Placed != nil {
			for j, k := range e.Placed.Kept {
				e.Placed.Kept[j].Value, _ = redirectedValue(k.Value, to)
			}
		}
	}
}

// redirected returns components in which everything that points to an entity points to what to
// returns for its ID. What stays the same is shared.
func redirected(components []ComponentData, to func(id api.EntityID) api.EntityID) []ComponentData {
	cloned := false
	for i, c := range components {
		fields, changed := redirectedFields(c.Fields, to)
		if !changed {
			continue
		}
		if !cloned {
			components, cloned = slices.Clone(components), true
		}
		components[i].Fields = fields
	}
	return components
}

func redirectedFields(fields []api.Field, to func(id api.EntityID) api.EntityID) (all []api.Field, changed bool) {
	for i, f := range fields {
		v, hit := redirectedValue(f.Value, to)
		if !hit {
			continue
		}
		if !changed {
			fields, changed = slices.Clone(fields), true
		}
		fields[i].Value = v
	}
	return fields, changed
}

func redirectedValue(v api.Value, to func(id api.EntityID) api.EntityID) (made api.Value, changed bool) {
	switch v.Kind {
	case api.KindEntity:
		if v.String == "" {
			return v, false
		}
		id := string(to(api.MustEntityID(v.String)))
		changed = id != v.String
		v.String = id
	case api.KindStruct:
		v.Fields, changed = redirectedFields(v.Fields, to)
	case api.KindList:
		for i, item := range v.List {
			item, hit := redirectedValue(item, to)
			if !hit {
				continue
			}
			if !changed {
				v.List, changed = slices.Clone(v.List), true
			}
			v.List[i] = item
		}
	default:
	}
	return v, changed
}

// PointsTo returns the IDs of the entities that a value points to.
func PointsTo(v api.Value) (ids []api.EntityID) {
	redirectedValue(v, func(id api.EntityID) api.EntityID {
		ids = append(ids, id)
		return id
	})
	return ids
}

// pointToEntities says if anything in the entities points to one.
func pointToEntities(entities []EntityData) bool {
	return slices.ContainsFunc(entities, func(e EntityData) bool {
		return slices.ContainsFunc(e.Components, func(c ComponentData) bool {
			return len(PointsTo(api.Value{Kind: api.KindStruct, Fields: c.Fields})) > 0
		})
	})
}

// settable returns the fields of a component as SetField has them: those of a script are its
// own.
func (c ComponentData) settable() []api.Field {
	if c.Type == api.ScriptComponent {
		return find(c.Fields, api.FieldsField).Fields
	}
	return c.Fields
}

// with returns the component with another value in one of those fields.
func (c ComponentData) with(field api.FieldName, v api.Value) ComponentData {
	if c.Type == api.ScriptComponent {
		field, v = api.FieldsField, api.Value{Kind: api.KindStruct, Fields: setField(c.settable(), field, v)}
	}
	c.Fields = setField(c.Fields, field, v)
	return c
}
