package api

import (
	"slices"
	"strconv"
	"strings"
)

// FieldPath leads to a value inside an entry, a script or another value, such as the damage of
// the first level of a tower. Without steps, it is all of it.
type FieldPath []FieldStep

// FieldStep is one step of a FieldPath: into a field or to an item of a list.
type FieldStep struct {
	Field FieldName
	Item  int // its place in the list, from 1, or 0 for a field
}

// PathTo returns the path to a field. Into and At go on from there.
func PathTo(field FieldName) FieldPath { return FieldPath{{Field: field}} }

// Into returns the path to a field of what the path leads to.
func (p FieldPath) Into(field FieldName) FieldPath {
	return append(slices.Clone(p), FieldStep{Field: field})
}

// At returns the path to an item of the list that the path leads to. i is its index, from 0.
func (p FieldPath) At(i int) FieldPath { return append(slices.Clone(p), FieldStep{Item: i + 1}) }

// Join returns a path that goes on with the steps of another one.
func (p FieldPath) Join(inside FieldPath) FieldPath { return slices.Concat(p, inside) }

// Parent returns the path to what has the value.
func (p FieldPath) Parent() FieldPath { return p[:max(len(p)-1, 0)] }

// First returns the field where the path begins, or none for all of it.
func (p FieldPath) First() FieldName {
	if len(p) == 0 {
		return NoField
	}
	return p[0].Field
}

// Last returns the last step. For all of it, that is no field and no item.
func (p FieldPath) Last() FieldStep {
	if len(p) == 0 {
		return FieldStep{}
	}
	return p[len(p)-1]
}

// Inside returns what leads on from another path to this one, or false if this one does not go
// through that.
func (p FieldPath) Inside(whole FieldPath) (FieldPath, bool) {
	if len(p) < len(whole) || !slices.Equal(p[:len(whole)], whole) {
		return nil, false
	}
	return p[len(whole):], true
}

// String returns the path as messages have it: Levels, item 1, Damage.
func (p FieldPath) String() string { return p.text(", ") }

// ID returns the path as a part of an ID.
func (p FieldPath) ID() string { return p.text(".") }

func (p FieldPath) text(between string) string {
	steps := make([]string, len(p))
	for i, step := range p {
		steps[i] = step.String()
	}
	return strings.Join(steps, between)
}

// String returns the name of the field, or the place of the item as people count: item 1.
func (s FieldStep) String() string {
	if s.Item > 0 {
		return "item " + strconv.Itoa(s.Item)
	}
	return string(s.Field)
}
