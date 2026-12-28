package value

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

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
	case api.GizmoBox, api.GizmoPoint:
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
