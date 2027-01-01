package ui

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/icon"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestEveryComponentOfTheEngineHasAnIcon(t *testing.T) {
	types := scene.EngineTypes()
	seen := map[mark]api.ComponentName{}
	for _, name := range types.Names() {
		if name == api.ScriptComponent {
			continue // each script is shown instead
		}
		m := componentMark(types, name)
		assert.NotEqual(t, lucide.Package, m.icon, name)
		assert.Empty(t, seen[m], "%s has the same", name)
		seen[m] = name
	}
}

func TestIconsOfPackages(t *testing.T) {
	types := scene.EngineTypes().Described([]api.ComponentType{{Name: "wind.Sail", Icon: icon.Sailboat.Name()}, {Name: "wind.Kite"}})
	assert.Equal(t, mark{lucide.Sailboat, templateInk}, componentMark(types, "wind.Sail"))
	assert.Equal(t, mark{lucide.Package, templateInk}, componentMark(types, "wind.Kite"))
}
