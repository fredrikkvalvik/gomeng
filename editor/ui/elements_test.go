package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Folding a part of the inspector makes all of its rows anew, so what gets its look later flickers.
func TestElementsLookRightFromTheFirstFrame(t *testing.T) {
	handled := fluidui.NewProperty[elementID]("sprite")
	chosen := tinted(fluidui.FlexRow(), handled, "sprite").Widget.Surface
	require.NotNil(t, chosen)
	assert.Equal(t, fluidui.Solid(handledFill), chosen.Fill)
	other := tinted(fluidui.FlexRow(), handled, "body").Widget.Surface
	require.NotNil(t, other)
	assert.Equal(t, paint(fluidui.ColorSecondary), other.Fill)

	assert.NotNil(t, faded(fluidui.Text("5"), fluidui.NewProperty(true)).Widget.Opacity)
	assert.Nil(t, faded(fluidui.Text("5"), fluidui.NewProperty(false)).Widget.Opacity)
}
