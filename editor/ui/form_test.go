package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func text(s string) api.Value       { return api.Value{Kind: api.KindString, String: s} }
func list(v ...api.Value) api.Value { return api.Value{Kind: api.KindList, List: v} }

func TestWordsWithACommaAreNotTornApart(t *testing.T) {
	_, err := changed("Lines", wordsRow, list(text("Yes, please"), text("No")), "Yes, please, No, Maybe")
	assert.ErrorContains(t, err, "Lines has a text with a comma")
	v, err := changed("Lines", wordsRow, list(text("Yes")), "Yes, No")
	assert.NoError(t, err)
	assert.Equal(t, list(text("Yes"), text("No")), v)
}

func TestCountOf(t *testing.T) {
	assert.Equal(t, "3 levels", countOf("Levels", 3))
	assert.Equal(t, "1 level", countOf("Levels", 1))
	assert.Equal(t, "1 enemy", countOf("Enemies", 1))
	assert.Equal(t, "0 levels", textOf("Levels", readOnlyRow, api.Value{Kind: api.KindList}))
}
