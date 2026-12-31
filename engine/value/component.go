package value

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// EngineFields describes the fields of a struct of the engine that is in scenes, or of the
// GameSettings. It leaves out those that cannot be described.
func EngineFields(t reflect.Type) ([]api.FieldShape, error) {
	shapes := NewShapes()
	fields := shapes.FieldsOf(t)
	for i, known := range fields {
		f, _ := t.FieldByName(known.Name)
		fields[i].Hidden = f.Tag.Get("hidden") == "true"
	}
	if len(shapes.Problems) > 0 {
		return nil, errors.New(shapes.Problems[0])
	}
	return fields, nil
}

// ComponentFields describes the fields of a component of a package, or says what a component
// cannot have. A list or a map would be shared by all copies of one, and copies could not be
// compared.
func ComponentFields(t reflect.Type) ([]api.FieldShape, error) {
	if t.Kind() != reflect.Struct || t.PkgPath() == "" || t.Name() == "" {
		return nil, errors.New("a component is a struct with a name")
	}
	shapes := NewShapes()
	shapes.inScene = true
	in := shapes.nameOf(t)
	fields := make([]api.FieldShape, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		problem := ""
		switch shape, err := shapes.ofField(in, f); {
		case f.Anonymous:
			problem = "a component cannot embed another struct"
		case !f.IsExported():
			problem = "all fields of a component are in files, so it needs a capital"
		case f.Name == "Type":
			problem = "files use that name for the type of the component"
		case errors.As(err, &badReference{}):
			problem = err.Error()
		case err != nil, shape.Kind == api.KindStruct, shape.Kind == api.KindList && shape.Numbers() == 0:
			problem = fmt.Sprintf("a component cannot have a %s", f.Type)
		default:
			fields = append(fields, shapes.described(t, in, f, shape))
		}
		if problem != "" {
			return nil, fmt.Errorf("%s: %s", f.Name, problem)
		}
	}
	if len(shapes.Problems) > 0 {
		return nil, errors.New(shapes.Problems[0])
	}
	return fields, nil
}
