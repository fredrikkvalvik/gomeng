package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNoMiddleWithoutAPicture(t *testing.T) { assert.Nil(t, newModel().panel.middleSpot()) }
