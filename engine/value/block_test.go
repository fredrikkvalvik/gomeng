package value

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type blockTest interface{ Size() int }

type small struct{ N int }

func (s small) Size() int { return s.N }

type pointed struct{ N int }

func (p *pointed) Size() int { return p.N }

type stranger struct{ N int }

func (s stranger) Size() int { return s.N }

func TestRegisterBlockRefuses(t *testing.T) {
	defer func(before []blockKind) { blockKinds = before }(blockKinds)
	register := func(name string, v any) error {
		return RegisterBlock(name, reflect.TypeOf(v), func() any { return reflect.New(reflect.TypeOf(v)).Interface() })
	}
	require.NoError(t, register("small", small{}))
	assert.ErrorContains(t, register("small", stranger{}), "two blocks are named small")
	assert.ErrorContains(t, register("other", small{}), "the same type")
	assert.ErrorContains(t, register("number", 1), "not a struct")
	assert.ErrorContains(t, register("odd", struct{ Kind int }{}), "cannot have a field Kind")

	holder := struct{ B blockTest }{stranger{}}
	_, err := DataFields(&holder)
	assert.ErrorContains(t, err, "stranger is not registered as a block")
	holder.B = small{3}
	fields, err := DataFields(&holder)
	require.NoError(t, err)
	assert.Equal(t, "small", KindOf(fields[0].Value))
	assert.Len(t, NewShapes(nil).FieldsOf(reflect.TypeOf(holder)), 0, "scripts in scenes have no blocks")

	require.NoError(t, register("pointed", pointed{}))
	_, err = NewShapes(nil).Of(reflect.TypeOf(holder))
	assert.ErrorContains(t, err, "write func (b pointed) instead of func (b *pointed)")
	_, err = NewShapes(nil).Of(reflect.TypeOf(struct{ A any }{}))
	assert.ErrorContains(t, err, "without methods")
}
