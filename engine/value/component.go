package value

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// EngineFields describes the fields of a struct of the engine that is in scenes, or of the
// GameSettings. It leaves out those that cannot be described.
func EngineFields(t reflect.Type) ([]api.FieldShape, error) {
	fields := NewShapes().FieldsOf(t)
	for i, known := range fields {
		f, _ := t.FieldByName(known.Name)
		fields[i].Hidden = f.Tag.Get("hidden") == "true"
	}
	return fields, addLimits(t, fields)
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
	return fields, addLimits(t, fields)
}

// addLimits reads the tags that say between which values a number can be: least, above, most
// and whole.
func addLimits(t reflect.Type, fields []api.FieldShape) error {
	for i, known := range fields {
		f, _ := t.FieldByName(known.Name)
		limits, some := api.NoLimits(), false
		number := func(tag string, to *float64) error {
			text, ok := f.Tag.Lookup(tag)
			if !ok {
				return nil
			}
			n, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return fmt.Errorf("%s: the tag %s must have a number, not %q", f.Name, tag, text)
			}
			*to, some = n, true
			return nil
		}
		if err := errors.Join(number("least", &limits.Least), number("most", &limits.Most)); err != nil {
			return err
		}
		if _, limits.Above = f.Tag.Lookup("above"); limits.Above {
			if err := number("above", &limits.Least); err != nil {
				return err
			}
		}
		if text, ok := f.Tag.Lookup("whole"); ok {
			limits.Whole, some = text == "true", true
		}
		if !some {
			continue
		}
		if known.Shape.Kind != api.KindInt && known.Shape.Kind != api.KindFloat && known.Shape.Numbers() == 0 {
			return fmt.Errorf("%s: only numbers have limits", f.Name)
		}
		if limits.Least > limits.Most {
			return fmt.Errorf("%s: no number is %v", f.Name, limits)
		}
		fields[i].Limits = &limits
	}
	return nil
}
