package api

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFieldPaths(t *testing.T) {
	damage := PathTo("Levels").At(0).Into("Damage")
	assert.Equal(t, "Levels, item 1, Damage", damage.String())
	assert.Equal(t, "Levels.item 1.Damage", damage.ID())
	assert.Equal(t, FieldName("Levels"), damage.First())
	assert.Equal(t, FieldStep{Field: "Damage"}, damage.Last())
	assert.Equal(t, PathTo("Levels").At(0), damage.Parent())
	assert.Equal(t, damage, PathTo("Levels").Join(FieldPath{}.At(0).Into("Damage")))

	inside, ok := damage.Inside(PathTo("Levels"))
	assert.True(t, ok)
	assert.Equal(t, FieldPath{}.At(0).Into("Damage"), inside)
	_, ok = damage.Inside(PathTo("Levels").At(1))
	assert.False(t, ok)

	assert.Equal(t, NoField, FieldPath(nil).First())
	assert.Zero(t, FieldPath(nil).Last())
	assert.Empty(t, FieldPath(nil).Parent())
}

// Paths that go on from the same one do not share what they add.
func TestFieldPathsStayApart(t *testing.T) {
	level := PathTo("Levels").At(0).Into("Waits")
	first, second := level.At(0), level.At(1)
	assert.Equal(t, "Levels, item 1, Waits, item 1", first.String())
	assert.Equal(t, "Levels, item 1, Waits, item 2", second.String())
}
