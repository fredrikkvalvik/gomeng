package value

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestShapesRefuse(t *testing.T) {
	type part struct{ A int }
	for problem, v := range map[string]any{
		"cannot embed":       struct{ part }{},
		"use a list":         struct{ M map[string]int }{},
		"a ptr cannot be":    struct{ P *int }{},
		"field L: field F: ": struct{ L []struct{ F func() } }{},
		// Of is for data.
		"cannot refer to an entity": struct{ L []struct{ Of api.EntityRef } }{},
		"text called Entity":        struct{ In struct{ Entity string } }{},
	} {
		_, err := NewShapes().Of(reflect.TypeOf(v))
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

// Package data checks these limits, so Of and Fill must have the same.
func TestSizesOfNumbers(t *testing.T) {
	type sizes struct {
		Small int8
		Byte  uint8
		Short float32
		Usual int
	}
	var all sizes
	const in = "github.com/fredrikkvalvik/gomeng/engine/value.sizes"
	assert.Equal(t, []api.FieldShape{
		{Name: "Small", In: in, Shape: api.Shape{Kind: api.KindInt, Bits: 8}},
		{Name: "Byte", In: in, Shape: api.Shape{Kind: api.KindInt, Bits: 8, Unsigned: true}},
		{Name: "Short", In: in, Shape: api.Shape{Kind: api.KindFloat, Bits: 32}},
		{Name: "Usual", In: in, Shape: api.Shape{Kind: api.KindInt}},
	}, NewShapes().FieldsOf(reflect.TypeOf(all)))
	require.NoError(t, Fill(&all, []api.Field{
		{Name: "Small", Value: api.Value{Kind: api.KindInt, Int: 128}},
		{Name: "Byte", Value: api.Value{Kind: api.KindInt, Int: 255}},
		{Name: "Short", Value: api.Value{Kind: api.KindFloat, Float: 1e300}},
	}))
	assert.Zero(t, all.Small)
	assert.Zero(t, all.Short)
	assert.EqualValues(t, 255, all.Byte)
}
