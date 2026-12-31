package main

import (
	"bytes"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTheIconsAreThoseOfTheEditor(t *testing.T) {
	now, err := os.ReadFile("../../" + file)
	require.NoError(t, err)
	want, err := code()
	require.NoError(t, err)
	assert.True(t, bytes.Equal(want, now), "run mise run icons") // Equal would print all of both
}
