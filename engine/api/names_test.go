package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntityID(t *testing.T) {
	id, err := NewEntityID("hero")
	require.NoError(t, err)
	assert.True(t, id.IsSet())
	assert.True(t, id == id.Ref().ID())
	_, err = NewEntityID("")
	assert.Error(t, err)
	assert.Panics(t, func() { MustEntityID("") })

	var none EntityID
	assert.False(t, none.Ref().IsSet(), "nothing stays nothing")
}
