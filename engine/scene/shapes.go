package scene

import (
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// engineData names the types of data that components can refer to.
var engineData = map[reflect.Type]string{reflect.TypeFor[api.Sheet](): api.SheetTable}

// ComponentShapes describes the fields of a type of component. It returns nil for a
// Script, whose fields depend on the script, and for a type that is not registered.
func ComponentShapes(name string) []api.FieldShape {
	start, ok := componentTypes[name]
	if !ok || start.Type() == reflect.TypeFor[Script]() {
		return nil
	}
	fields := value.NewShapes(engineData).FieldsOf(start.Type())
	for i, f := range fields {
		if f.Name == "Size" && (f.Shape.Vec2 || f.Shape.Vec3) && f.Gizmo == "" {
			fields[i].Gizmo = api.GizmoSize
		}
	}
	return fields
}

// TransformShapes describes the fields of a Transform.
func TransformShapes() []api.FieldShape {
	return value.NewShapes(engineData).FieldsOf(reflect.TypeFor[Transform]())
}
