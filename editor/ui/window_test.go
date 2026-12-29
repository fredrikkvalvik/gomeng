package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func float(f float64) api.Value { return api.Value{Kind: api.KindFloat, Float: f} }

func TestTheThemeLoads(t *testing.T) {
	_, err := loadTheme()
	assert.NoError(t, err)
}

func TestFormat(t *testing.T) {
	for want, v := range map[string]api.Value{
		"0":            float(0),
		"437.282":      float(437.2819),
		"0.00001235":   float(0.0000123456),
		"-2.5":         float(-2.5),
		"1000000":      float(1e6),
		"[1, a]":       {Kind: api.KindList, List: []api.Value{{Kind: api.KindInt, Int: 1}, {Kind: api.KindString, String: "a"}}},
		"{Name: true}": {Kind: api.KindStruct, Fields: []api.Field{{Name: "Name", Value: api.Value{Kind: api.KindBool, Bool: true}}}},
	} {
		assert.Equal(t, want, format(v))
	}
}
