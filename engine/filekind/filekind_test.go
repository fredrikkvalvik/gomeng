package filekind

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

func TestOf(t *testing.T) {
	for name, kind := range map[paths.InGame]api.RefType{
		"assets/hero.png": api.RefImage, "assets/HERO.PNG": api.RefImage, "assets/click.wav": api.RefSound, "assets/wind.ogg": api.RefSound,
		"assets/rock.glb": api.RefModel, "assets/rock.gltf": api.RefModel, "assets/small.ttf": api.RefFont, "assets/small.otf": api.RefFont,
		"assets/rock.bin": "", "assets/hero.aseprite": "", "assets/hero": "", "": "",
		"scenes/main.toml": api.RefScene, "templates/rock.toml": api.RefTemplate, "data/rocks.toml": "", "game.toml": "",
	} {
		assert.Equal(t, kind, Of(name), name)
	}
}

func TestNames(t *testing.T) {
	for file, name := range map[paths.InGame]api.RefName{
		"scenes/main.toml": "main", "scenes/all/global.toml": "all/global", "templates/rock.toml": "rock", "assets/hero.png": "assets/hero.png",
	} {
		assert.Equal(t, name, NameOf(file))
		assert.Equal(t, file, Path(Of(file), name))
	}
}
