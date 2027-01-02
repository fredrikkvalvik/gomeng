//go:build dev

package engine

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

func TestAMeshStaysOverAReload(t *testing.T) {
	skipIfShort(t)
	w := newWindy(t)
	scripts := strings.Replace(windyScripts, "{ breeze.Carry(ctx, script.Vec2{X: 10}) }", `{
	shape, _ := script.Get[script.MeshShape](ctx)
	shape.Show(&script.Mesh{Points: make([]script.MeshPoint, 3), Triangles: []int{0, 1, 2}})
	script.Set(ctx, shape)
}`, 1)
	w.write("scripts/scripts.go", scripts)
	w.write("scenes/main.toml", windyScene+"\n[[entity.component]]\ntype = \"Transform3D\"\n\n[[entity.component]]\ntype = \"MeshShape\"\n")
	require.NoError(t, w.start(), w.logs.String())
	w.step(1. / 60)
	shown := scene.ComponentsOf[scene.MeshShape](w.Entity("leaf"))[0]
	before := shown.Drawn()
	require.NotNil(t, before, w.logs.String())

	w.write("scripts/scripts.go", scripts+"// changed\n")
	w.until("scripts reloaded")
	w.step(1. / 60)
	assert.Same(t, before, shown.Drawn())
}
