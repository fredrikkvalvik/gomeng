package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInWords(t *testing.T) {
	for name, words := range map[string]string{
		"": "", "Speed": "Speed", "EndColor": "End Color", "In3D": "In 3D", "AtOnce": "At Once", "SizeOverLife": "Size over Life",
		"StopAfter": "Stop After", "HTTPServer": "HTTP Server", "UseHTTP": "Use HTTP", "EnemyIDs": "Enemy IDs", "NPCs": "NPCs", "NPCsAtOnce": "NPCs at Once", "3DView": "3D View", "PCSpeed": "PC Speed", "P1": "P1", "Item2": "Item 2", "End Color": "End Color", "value": "value",
	} {
		assert.Equal(t, words, inWords(name), name)
	}
}
