package value

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// described returns the shape of a field with what its tags say. in is the name of the struct.
func (s *Shapes) described(of reflect.Type, in string, f reflect.StructField, shape api.Shape) api.FieldShape {
	limits, err := limitsOf(f, shape)
	if err != nil {
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: %v", of.Name(), f.Name, err))
	}
	return api.FieldShape{Name: api.NewFieldName(f.Name), In: in, Shape: shape, Gizmo: s.gizmoOf(of, f, shape), Around: s.aroundOf(of, f), Optional: s.isOptional(of, f, shape), Limits: limits}
}

// limitsOf reads the tags that say between which values a number can be: least, above, most
// and whole. It returns nil if there are none.
func limitsOf(f reflect.StructField, shape api.Shape) (*api.Limits, error) {
	if f.Tag == "" {
		return nil, nil
	}
	limits, some := api.NoLimits(), false
	for _, tag := range []struct {
		name string
		to   *float64
	}{{"least", &limits.Least}, {"above", &limits.Least}, {"most", &limits.Most}} {
		text, ok := f.Tag.Lookup(tag.name)
		if !ok {
			continue
		}
		n, err := strconv.ParseFloat(text, 64)
		if err != nil {
			return nil, fmt.Errorf("the tag %s must have a number, not %q", tag.name, text)
		}
		*tag.to, some, limits.Above = n, true, limits.Above || tag.name == "above"
	}
	if text, ok := f.Tag.Lookup("whole"); ok {
		limits.Whole, some = text == "true", true
	}
	switch {
	case !some:
		return nil, nil
	case shape.Kind != api.KindInt && shape.Kind != api.KindFloat && shape.Numbers() == 0:
		return nil, errors.New("only numbers have limits")
	case limits.Least > limits.Most:
		return nil, fmt.Errorf("no number is %v", limits)
	}
	return &limits, nil
}

// allows says if the tags of a field allow a value. What is no number, or has the wrong tags, has
// no limits.
func allows(f reflect.StructField, v api.Value) bool {
	if f.Tag == "" {
		return true
	}
	numbers := Numbers(v)
	if len(numbers) == 0 {
		return true
	}
	limits, err := limitsOf(f, api.Shape{Kind: api.KindFloat})
	return err != nil || limits == nil || !slices.ContainsFunc(numbers, func(n float64) bool { return !limits.Allows(n) })
}

// Numbers returns the number that a value is, or those of a vector.
func Numbers(v api.Value) (numbers []float64) {
	switch v.Kind {
	case api.KindInt:
		return []float64{float64(v.Int)}
	case api.KindFloat:
		return []float64{v.Float}
	case api.KindList:
		for _, item := range v.List {
			if item.Kind == api.KindInt || item.Kind == api.KindFloat {
				numbers = append(numbers, Numbers(item)...)
			}
		}
	default:
	}
	return numbers
}

// aroundOf returns the field that a size is around, or notes why it cannot be around it.
func (s *Shapes) aroundOf(of reflect.Type, f reflect.StructField) api.FieldName {
	around, tagged := f.Tag.Lookup("around")
	if !tagged {
		return api.NoField
	}
	middle, ok := of.FieldByName(around)
	switch {
	case f.Tag.Get("gizmo") != api.GizmoSize:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag around is only for the gizmo %s", of.Name(), f.Name, api.GizmoSize))
	case !ok || middle.Type != f.Type || around == f.Name:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag around must name another Vec2, not %q", of.Name(), f.Name, around))
	default:
		return api.NewFieldName(around)
	}
	return api.NoField
}

// isOptional says if the tag of a field allows a reference to be empty, or notes why it
// has no effect. For a list, that is about its items.
func (s *Shapes) isOptional(of reflect.Type, f reflect.StructField, shape api.Shape) bool {
	tag, tagged := f.Tag.Lookup("optional")
	if !tagged {
		return false
	}
	for shape.Kind == api.KindList && shape.Item != nil {
		shape = *shape.Item
	}
	switch {
	case tag != "true":
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag optional can only be true", of.Name(), f.Name))
	case shape.Refers == (api.RefKind{}):
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: only a reference can be optional", of.Name(), f.Name))
	default:
		return true
	}
	return false
}

// gizmoOf returns the gizmo that the tag of a field asks for, or notes why it cannot
// have it.
func (s *Shapes) gizmoOf(of reflect.Type, f reflect.StructField, shape api.Shape) string {
	gizmo, tagged := f.Tag.Lookup("gizmo")
	if !tagged {
		return ""
	}
	var fits bool
	var needs string
	switch gizmo {
	case api.GizmoRadius:
		fits, needs = shape.Kind == api.KindFloat, "a float64"
	case api.GizmoBox, api.GizmoPoint, api.GizmoSize:
		fits, needs = shape.Vec2, "a Vec2"
	default:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: there is no gizmo %q", of.Name(), f.Name, gizmo))
		return ""
	}
	if !fits {
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the gizmo %s is for %s", of.Name(), f.Name, gizmo, needs))
		return ""
	}
	return gizmo
}
