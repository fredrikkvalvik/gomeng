package filekind

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func TestOf(t *testing.T) {
	for name, kind := range map[string]string{
		"assets/hero.png": api.RefImage, "assets/HERO.PNG": api.RefImage, "assets/click.wav": api.RefSound, "assets/wind.ogg": api.RefSound,
		"assets/rock.glb": api.RefModel, "assets/rock.gltf": api.RefModel, "assets/small.ttf": api.RefFont, "assets/small.otf": api.RefFont,
		"assets/rock.bin": "", "assets/hero.aseprite": "", "assets/hero": "", "": "",
	} {
		assert.Equal(t, kind, Of(name), name)
	}
}
