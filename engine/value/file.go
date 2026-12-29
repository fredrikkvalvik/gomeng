package value

import (
	"fmt"
	"reflect"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// fileOf returns the kind of file that the tag of a field asks for, or notes why it
// cannot have it.
func (s *Shapes) fileOf(of reflect.Type, f reflect.StructField, shape api.Shape) string {
	kind, tagged := f.Tag.Lookup("file")
	if !tagged {
		return ""
	}
	switch kind {
	case api.FileImage, api.FileModel, api.FileSound, api.FileFont, api.FileTemplate:
	default:
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: there is no kind of file %q", of.Name(), f.Name, kind))
		return ""
	}
	if shape.Kind != api.KindString || shape.RefersTo != "" || len(shape.Choices) > 0 {
		s.Problems = append(s.Problems, fmt.Sprintf("%s.%s: the tag file is for a string", of.Name(), f.Name))
		return ""
	}
	return kind
}
