package filekind

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestOf(t *testing.T) {
	for name, kind := range map[string]string{
		"assets/hero.png": api.FileImage, "assets/HERO.PNG": api.FileImage, "assets/click.wav": api.FileSound, "assets/wind.ogg": api.FileSound,
		"assets/rock.glb": api.FileModel, "assets/rock.gltf": api.FileModel, "assets/small.ttf": api.FileFont, "assets/small.otf": api.FileFont,
		"assets/rock.bin": "", "assets/hero.aseprite": "", "assets/hero": "", "": "",
	} {
		assert.Equal(t, kind, Of(name), name)
	}
}
