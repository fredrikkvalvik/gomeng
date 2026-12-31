package value

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// described returns the shape of a field with what its tags say. in is the name of the struct.
func (s *Shapes) described(of reflect.Type, in string, f reflect.StructField, shape api.Shape) api.FieldShape {
	return api.FieldShape{Name: f.Name, In: in, Shape: shape, Gizmo: s.gizmoOf(of, f, shape), Around: s.aroundOf(of, f), Optional: s.isOptional(of, f, shape)}
}

// aroundOf returns the field that a size is around, or notes why it cannot be around it.
func (s *Shapes) aroundOf(of reflect.Type, f reflect.StructField) string {
	around, tagged := f.Tag.Lookup("around")
	if !tagged {
		return ""
	}
	middle, ok := of.FieldByName(around)
	switch {
	case f.Tag.Get("gizmo") != api.GizmoSize:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag around is only for the gizmo %s", of.Name(), f.Name, api.GizmoSize))
	case !ok || middle.Type != f.Type || around == f.Name:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag around must name another Vec2, not %q", of.Name(), f.Name, around))
	default:
		return around
	}
	return ""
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
	fits, needs := false, ""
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
