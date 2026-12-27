package value

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShapesRefuse(t *testing.T) {
	type part struct{ A int }
	for problem, v := range map[string]any{
		"cannot embed":       struct{ part }{},
		"use a list":         struct{ M map[string]int }{},
		"a ptr cannot be":    struct{ P *int }{},
		"field L: field F: ": struct{ L []struct{ F func() } }{},
	} {
		_, err := NewShapes(nil).Of(reflect.TypeOf(v))
		assert.ErrorContains(t, err, problem)
	}
}

func TestSeparate(t *testing.T) {
	type inner struct{ List []int }
	type outer struct {
		Name  string
		Inner []inner
		None  []int
	}
	a := outer{"a", []inner{{[]int{1}}}, nil}
	b := a
	Separate(&b)
	b.Inner[0].List[0] = 2
	assert.Equal(t, outer{"a", []inner{{[]int{1}}}, nil}, a)
	assert.Equal(t, outer{"a", []inner{{[]int{2}}}, nil}, b)
	assert.True(t, HoldsLists(reflect.TypeOf(a)))
	assert.False(t, HoldsLists(reflect.TypeOf(struct{ A int }{})))
}
