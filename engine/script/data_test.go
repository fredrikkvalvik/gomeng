package script

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDataWithAKeyOfItsOwn(t *testing.T) {
	type door struct{ Key string }
	assert.PanicsWithValue(t, "script: the type of data doors cannot have a field Key, because files have the key of an entry there",
		func() { RegisterData("doors", func() door { return door{} }) })
}
