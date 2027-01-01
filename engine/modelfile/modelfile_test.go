package modelfile

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

func model(animations string) []byte {
	return []byte(`{"asset": {"version": "2.0"}, "animations": [` + animations + `]}`)
}

func TestTheNamesOfAnimations(t *testing.T) {
	c, err := Read("whale.gltf", model(`{"name": "swim"}, {}, {"name": "swim"}, {"name": "Fin|up"}`))
	assert.NoError(t, err)
	assert.Equal(t, []string{"swim", "animation 2", "swim 2", "Fin|up"}, c.Animations, "each has one of its own")
	_, err = Read("whale.gltf", []byte("glTF"))
	assert.Error(t, err)
}

func TestKnownFollowsTheFile(t *testing.T) {
	file := &fstest.MapFile{Data: model(`{"name": "swim"}`), ModTime: time.Unix(1, 0)}
	files := fstest.MapFS{"whale.gltf": file}
	swim := api.ModelAnimationOf(api.RefTo[api.ModelRef]("whale.gltf"), "swim")
	var k Known
	assert.True(t, k.Has(files, swim))
	file.Data, file.ModTime = model(`{"name": "dive"}`), time.Unix(2, 0)
	assert.False(t, k.Has(files, swim))
	file.Data, file.ModTime = model(`{"name": "swim"}`), time.Unix(3, 0)
	assert.True(t, k.Has(files, swim))
	delete(files, "whale.gltf")
	assert.False(t, k.Has(files, swim))
}
