package ui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnumerate(t *testing.T) {
	assert.Equal(t, "a", enumerate([]string{"a"}))
	assert.Equal(t, "a; b and c", enumerate([]string{"a", "b", "c"}))
	many := strings.Split("a b c d e f g h i", " ")
	assert.Equal(t, "a; b; c; d; e; f; g; h and i", enumerate(many))
	assert.Equal(t, "a; b; c; d; e; f; g; h and 2 more", enumerate(append(many, "j")))
}
