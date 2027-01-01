package value

import (
	"math"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

type base struct{ A int }

func TestComponentFields(t *testing.T) {
	type sail struct {
		Way    api.Vec2     `gizmo:"point"`
		Size   api.Vec3     `least:"0.5" most:"2"`
		Weight float32      `above:"0"`
		Holes  uint8        `most:"3"`
		Steps  float64      `whole:"true"`
		Sound  api.SoundRef // it has no limits
		Sheet  api.SheetRef
		Torn   bool
	}
	fields, err := ComponentFields(reflect.TypeFor[sail]())
	require.NoError(t, err)
	limits := map[api.FieldName]*api.Limits{}
	for _, f := range fields {
		limits[f.Name] = f.Limits
	}
	none := math.Inf(1)
	assert.Equal(t, map[api.FieldName]*api.Limits{
		"Way": nil, "Sound": nil, "Sheet": nil, "Torn": nil,
		"Size":   {Least: 0.5, Most: 2},
		"Weight": {Most: none, Above: true},
		"Holes":  {Least: -none, Most: 3},
		"Steps":  {Least: -none, Most: none, Whole: true},
	}, limits)
	assert.Equal(t, api.GizmoPoint, fields[0].Gizmo)
	assert.Equal(t, api.RefKind{What: api.RefSound}, fields[5].Shape.Refers)
	assert.Equal(t, api.RefKind{What: api.RefData, Table: api.SheetTable}, fields[6].Shape.Refers)
}

func TestWhatAComponentCannotHave(t *testing.T) {
	type (
		list      struct{ Items []int }
		table     struct{ Items map[string]int }
		array     struct{ Items [2]int }
		pointer   struct{ To *int }
		inner     struct{ In base }
		embedding struct{ base }
		anything  struct{ Any any }
		function  struct{ Do func() }
		small     struct{ a int }
		typed     struct{ Type string }
		word      struct {
			A string `least:"1"`
		}
		text struct {
			A int `least:"one"`
		}
		nothing struct {
			A int `least:"3" most:"1"`
		}
		gizmo struct {
			A int `gizmo:"radius"`
		}
		middle struct {
			A api.Vec2 `gizmo:"size" around:"B"`
			B float64
		}
		around struct {
			A api.Vec2 `gizmo:"box" around:"B"`
			B api.Vec2
		}
	)
	for problem, of := range map[string]any{
		"Items: a component cannot have a []int":                           list{},
		"Items: a component cannot have a map[string]int":                  table{},
		"Items: a component cannot have a [2]int":                          array{},
		"To: a component cannot have a *int":                               pointer{},
		"In: a component cannot have a value.base":                         inner{},
		"base: a component cannot embed another struct":                    embedding{},
		"Any: a component cannot have a interface {}":                      anything{},
		"Do: a component cannot have a func()":                             function{},
		"a: all fields of a component are in files, so it needs a capital": small{a: 1},
		"Type: files use that name for the type of the component":          typed{},
		"A: only numbers have limits":                                      word{},
		`A: the tag least must have a number, not "one"`:                   text{},
		"A: no number is a number from 3 to 1":                             nothing{},
		"gizmo.A: the gizmo radius is for a float64":                       gizmo{},
		`middle.A: the tag around must name another Vec2, not "B"`:         middle{},
		"around.A: the tag around is only for the gizmo size":              around{},
		"a component is a struct with a name":                              3,
		"a component is a struct with a name ":                             struct{ A int }{},
	} {
		_, err := ComponentFields(reflect.TypeOf(of))
		require.Error(t, err, problem)
		assert.Contains(t, err.Error()+" ", problem)
	}
}
