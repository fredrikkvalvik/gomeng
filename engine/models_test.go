package engine

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// writeModel writes a model of a green square of this size, which rises by one in the
// two seconds of its animation "rise".
func writeModel(t *testing.T, path string, size float32) {
	t.Helper()
	doc := gltf.NewDocument()
	half := size / 2
	at := modeler.WritePosition(doc, [][3]float32{{-half, -half, 0}, {half, -half, 0}, {half, half, 0}, {-half, half, 0}})
	corners := modeler.WriteIndices(doc, []uint16{0, 1, 2, 0, 2, 3})
	doc.Materials = []*gltf.Material{{PBRMetallicRoughness: &gltf.PBRMetallicRoughness{BaseColorFactor: &[4]float64{0, 1, 0, 1}}}}
	doc.Meshes = []*gltf.Mesh{{Primitives: []*gltf.Primitive{{Indices: &corners, Material: new(0), Attributes: gltf.PrimitiveAttributes{gltf.POSITION: at}}}}}
	doc.Nodes = []*gltf.Node{{Mesh: new(0)}}
	doc.Scenes[0].Nodes = []int{0}
	doc.Animations = []*gltf.Animation{{Name: "rise",
		Samplers: []*gltf.AnimationSampler{{
			Input:  modeler.WriteAccessor(doc, gltf.TargetNone, []float32{0, 2}),
			Output: modeler.WriteAccessor(doc, gltf.TargetNone, [][3]float32{{}, {0, 1, 0}}),
		}},
		Channels: []*gltf.AnimationChannel{{Target: gltf.AnimationChannelTarget{Node: new(0), Path: gltf.TRSTranslation}}},
	}}
	var file bytes.Buffer
	require.NoError(t, gltf.NewEncoder(&file).Encode(doc))
	require.NoError(t, os.WriteFile(path, file.Bytes(), 0o644))
}

func (h *hand) top(id api.EntityID) float64 {
	h.t.Helper()
	solids := h.g.solidsOf(h.g.Entity(id), h.g.Entity(id).Components[1])
	require.Len(h.t, solids, 1)
	return solids[0].Solid.Place.Around(solids[0].Around).Max.Y
}

func TestModelPlays(t *testing.T) {
	h := newHand(t)
	t.Chdir(t.TempDir()) // a whole path has a colon on Windows
	writeModel(t, "lift.glb", 2)
	rise := api.ModelAnimationOf(api.RefTo[api.ModelRef]("lift.glb"), "rise")
	add(t, h.g, part(t, "lift", "", in3D(0, 0, 0), &scene.Model{File: api.RefTo[api.ModelRef]("other.glb"), Animation: rise, Rate: 1}))
	m := scene.ComponentsOf[scene.Model](h.g.Entity("lift"))[0]
	assert.InDelta(t, 1, h.top("lift"), 1e-9)
	h.g.step(1)
	assert.InDelta(t, 1.5, h.top("lift"), 1e-9)
	h.g.step(1.5)
	assert.InDelta(t, 1.25, h.top("lift"), 1e-9, "it began again")
	m.Once = true
	h.g.step(9)
	assert.InDelta(t, 2, h.top("lift"), 1e-9, "it stays at the end")
	m.Rate = -1
	h.g.step(1)
	assert.InDelta(t, 1.5, h.top("lift"), 1e-9)
	m.Play(rise)
	assert.InDelta(t, 1, m.Time, 1e-9, "it plays already")
	m.File = rise.Model()
	m.Play(api.ModelAnimationRef{})
	assert.InDelta(t, 1, h.top("lift"), 1e-9, "it stands still")
}

func TestModelsInPictures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sign.glb")
	writeModel(t, path, 2)
	h := newRoom(t, part(t, "sign", "", in3D(3, 0, 0), &scene.Model{File: api.RefTo[api.ModelRef](path)}))
	assert.Equal(t, green, h.pixels()(3, 0.8))
	assert.Equal(t, black, h.pixels()(3, 1.2))
	scene.ComponentsOf[scene.Transform3D](h.g.Entity("sign"))[0].Scale = api.Vec3{X: -1, Y: 2, Z: 1}
	assert.Equal(t, green, h.pixels()(3, 1.2), "it is mirrored, but still seen from its front")
	scene.ComponentsOf[scene.Transform3D](h.g.Entity("sign"))[0].Rotation.Y = 180
	assert.Equal(t, black, h.pixels()(3, 0), "its back is not seen")
}

func TestModelsThatAreNotThere(t *testing.T) {
	h := newHand(t)
	t.Chdir(t.TempDir())
	path, late := "a.glb", "late.glb"
	writeModel(t, path, 2)
	add(t, h.g, part(t, "a", "", in3D(0, 0, 0), &scene.Model{File: api.RefTo[api.ModelRef](path)}))
	set := func(field scene.FieldName, to string) error {
		return h.g.Apply(scene.SetField{Entity: "a", Component: 1, Field: field, Value: textValue(to)})
	}
	assert.ErrorContains(t, set("Animation", "a.glb:fall"), `no model animation "a.glb:fall"`)
	assert.ErrorContains(t, set("Animation", "late.glb:rise"), "late.glb")
	assert.ErrorContains(t, set("Animation", "rise"), `no model animation "rise"`, "as older files have it")
	assert.ErrorContains(t, set("File", late), "late.glb")
	require.NoError(t, set("Animation", "a.glb:rise"))

	h.redraws()
	h.g.files = allChanged{}
	writeModel(t, path, 4)
	h.g.reloadImages()
	assert.InDelta(t, 2, h.top("a"), 1e-9)
	logs := logged(t)
	require.NoError(t, os.WriteFile(path, []byte("half a mod"), 0o644))
	h.g.reloadImages()
	assert.InDelta(t, 2, h.top("a"), 1e-9, "it keeps the old one")
	assert.Contains(t, logs.String(), "model not reloaded")

	m := scene.ComponentsOf[scene.Model](h.g.Entity("a"))[0]
	m.File, m.Animation = api.RefTo[api.ModelRef](late), api.ModelAnimationRef{} // as in a file
	h.g.lookAgain()
	writeModel(t, late, 6)
	h.g.reloadImages()
	assert.InDelta(t, 3, h.top("a"), 1e-9)
}

func TestChecksIn3D(t *testing.T) {
	h := newRoom(t, part(t, "box", "", in3D(0, 0, 0), boxOfSize(1, "#ffffff")))
	vector := func(x, y, z float64) api.Value {
		return api.Value{Kind: api.KindList, List: []api.Value{number(x), number(y), number(z)}}
	}
	for problem, edit := range map[string]scene.Edit{
		"from 0 up":           scene.SetField{Entity: "box", Component: 1, Field: "Size", Value: vector(1, -1, 1)},
		"must be one of box":  scene.SetField{Entity: "box", Component: 1, Field: "Form", Value: textValue("egg")},
		"must look like":      scene.SetField{Entity: "box", Component: 1, Field: "Color", Value: textValue("red")},
		"from 0 to 170":       scene.SetField{Entity: "eye", Component: 1, Field: "Angle", Value: number(180)},
		"more than 0":         scene.SetField{Entity: "eye", Component: 1, Field: "Height", Value: number(0)},
		"must look like #ffc": scene.SetField{Entity: "around", Component: 0, Field: "Sky", Value: textValue("blue")},
	} {
		assert.ErrorContains(t, h.g.Apply(edit), problem)
	}
}
