package model

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"testing"
	"testing/fstest"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/modelfile"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// arm is a document with a rod that is two high, whose upper half follows a bone that
// bends to the left in one second.
func arm(t *testing.T) *gltf.Document {
	doc := gltf.NewDocument()
	attributes, err := modeler.WritePrimitiveAttributes(doc,
		modeler.PrimitiveAttribute{Name: gltf.POSITION, Data: [][3]float32{{0, 0, 0}, {1, 0, 0}, {0, 2, 0}, {1, 2, 0}}},
		modeler.PrimitiveAttribute{Name: gltf.TEXCOORD_0, Data: [][2]float32{{0, 1}, {1, 1}, {0, 0}, {1, 0}}},
		modeler.PrimitiveAttribute{Name: gltf.JOINTS_0, Data: [][4]uint8{{0}, {0}, {1}, {1}}},
		modeler.PrimitiveAttribute{Name: gltf.WEIGHTS_0, Data: [][4]float32{{1}, {1}, {1}, {1}}},
	)
	require.NoError(t, err)
	var picture bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.White)
	require.NoError(t, png.Encode(&picture, img))
	drawn, err := modeler.WriteImage(doc, "skin", "image/png", &picture)
	require.NoError(t, err)
	doc.Samplers = []*gltf.Sampler{{MagFilter: gltf.MagNearest}}
	doc.Textures = []*gltf.Texture{{Source: new(drawn), Sampler: new(0)}}
	doc.Materials = []*gltf.Material{{
		PBRMetallicRoughness: &gltf.PBRMetallicRoughness{BaseColorFactor: &[4]float64{1, 0.2176, 0, 1}, BaseColorTexture: &gltf.TextureInfo{}},
		AlphaMode:            gltf.AlphaMask, DoubleSided: true,
	}}
	doc.Meshes = []*gltf.Mesh{{Primitives: []*gltf.Primitive{{
		Attributes: attributes, Indices: new(modeler.WriteIndices(doc, []uint16{0, 1, 3, 0, 3, 2})), Material: new(0),
	}}}}
	// Bones begin where they are in the picture; the second is one up.
	inverses := modeler.WriteInverseBindMatrices(doc, [][4][4]float32{
		{{1, 0, 0, 0}, {0, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}},
		{{1, 0, 0, 0}, {0, 1, 0, -1}, {0, 0, 1, 0}, {0, 0, 0, 1}},
	})
	doc.Skins = []*gltf.Skin{{Joints: []int{1, 2}, InverseBindMatrices: new(inverses)}}
	doc.Nodes = []*gltf.Node{
		{Name: "arm", Mesh: new(0), Skin: new(0)},
		{Name: "lower", Children: []int{2}},
		{Name: "upper", Translation: [3]float64{0, 1, 0}},
	}
	doc.Scenes[0].Nodes = []int{0, 1}
	half := float32(0.70710678)
	times := modeler.WriteAccessor(doc, gltf.TargetNone, []float32{0, 1})
	doc.Animations = []*gltf.Animation{{Name: "bend",
		Samplers: []*gltf.AnimationSampler{{Input: times, Output: modeler.WriteAccessor(doc, gltf.TargetNone, [][4]float32{{0, 0, 0, 1}, {0, 0, half, half}})}},
		Channels: []*gltf.AnimationChannel{{Target: gltf.AnimationChannelTarget{Node: new(2), Path: gltf.TRSRotation}}},
	}}
	return doc
}

// written returns a file system with a document, in one file.
func written(t *testing.T, doc *gltf.Document) fs.FS {
	t.Helper()
	var file bytes.Buffer
	e := gltf.NewEncoder(&file)
	e.AsBinary = true
	require.NoError(t, e.Encode(doc))
	return fstest.MapFS{"models/arm.glb": {Data: file.Bytes()}}
}

func close3D(t *testing.T, want, got api.Vec3) {
	t.Helper()
	assert.InDelta(t, 0, want.Sub(got).Length(), 1e-6, "want %v, got %v", want, got)
}

func TestReadAndPose(t *testing.T) {
	m, err := Read(written(t, arm(t)), "models/arm.glb")
	require.NoError(t, err)
	assert.Equal(t, []paths.InGame{"models/arm.glb"}, m.Files)
	assert.Equal(t, scene.Box{Max: api.Vec3{X: 1, Y: 2}}, m.Box)
	bend, ok := m.Animation("bend")
	require.True(t, ok)
	assert.Equal(t, 1., bend.Length)
	_, ok = m.Animation("jump")
	assert.False(t, ok)

	parts := m.Pose(bend, 1)
	require.Len(t, parts, 1)
	points := parts[0].Mesh.Points // three for each triangle, because the file has no normals
	close3D(t, api.Vec3{X: 1}, points[1].At)
	close3D(t, api.Vec3{X: -1, Y: 1}, points[5].At)
	close3D(t, api.Vec3{X: -1, Y: 2}, points[2].At)
	close3D(t, api.Vec3{X: -1}, parts[0].Box.Min)
	assert.True(t, parts[0].Mesh.Once)

	middle := m.Pose(bend, 0.5)[0].Mesh.Points[5].At
	close3D(t, api.Vec3{X: -0.70710678, Y: 1.70710678}, middle)

	look := parts[0].Look
	assert.InDelta(t, 0.5, look.Tint.G, 1e-3, "the file counts light, not what the eye sees")
	assert.NotNil(t, look.Texture)
	assert.Equal(t, 0.5, look.Cutoff)
	assert.True(t, look.Both)
	assert.False(t, look.Through)
	assert.Equal(t, api.Vec2{Y: 1}, points[0].From)
	close3D(t, api.Vec3{Z: 1}, points[0].Normal)
}

func TestReadWithOtherFiles(t *testing.T) {
	doc := arm(t)
	doc.Buffers[0].URI = "arm%20data.bin"
	doc.Images[0].BufferView, doc.Images[0].URI = nil, "skin.png"
	files := fstest.MapFS{}
	var file bytes.Buffer
	e := gltf.NewEncoderFS(&file, kept{files})
	e.AsBinary = false
	require.NoError(t, e.Encode(doc))
	files["models/arm.gltf"] = &fstest.MapFile{Data: file.Bytes()}

	content, err := modelfile.Read("models/arm.gltf", file.Bytes())
	require.NoError(t, err)
	assert.Equal(t, modelfile.Content{Files: []paths.InGame{"models/arm data.bin", "models/skin.png"}, Animations: []string{"bend"}}, content)
	_, err = Read(files, "models/arm.gltf")
	assert.ErrorContains(t, err, "skin.png")

	var picture bytes.Buffer
	require.NoError(t, png.Encode(&picture, image.NewRGBA(image.Rect(0, 0, 1, 1))))
	files["models/skin.png"] = &fstest.MapFile{Data: picture.Bytes()}
	m, err := Read(files, "models/arm.gltf")
	require.NoError(t, err)
	assert.Equal(t, []paths.InGame{"models/arm.gltf", "models/arm data.bin", "models/skin.png"}, m.Files)
}

// kept keeps the files that are written into a folder.
type kept struct{ fstest.MapFS }

func (k kept) Create(name string) (io.WriteCloser, error) { return &keptFile{to: k, name: name}, nil }

type keptFile struct {
	bytes.Buffer
	to   kept
	name string
}

func (f *keptFile) Close() error {
	f.to.MapFS["models/"+f.name] = &fstest.MapFile{Data: f.Bytes()}
	return nil
}

func TestBrokenModels(t *testing.T) {
	for problem, change := range map[string]func(*gltf.Document){
		"not supported":     func(d *gltf.Document) { d.ExtensionsRequired = []string{"KHR_draco_mesh_compression"} },
		"nothing to see":    func(d *gltf.Document) { d.Nodes[0].Mesh = nil },
		"file is broken":    func(d *gltf.Document) { d.Nodes[0].Mesh = new(7) },
		"in two places":     func(d *gltf.Document) { d.Nodes[2].Children = []int{1} },
		"lacks some values": func(d *gltf.Document) { d.Animations[0].Samplers[0].Input = 0 },
	} {
		doc := arm(t)
		if problem == "lacks some values" {
			doc.Animations[0].Samplers[0].Input = modeler.WriteAccessor(doc, gltf.TargetNone, []float32{0, 1, 2})
		} else {
			change(doc)
		}
		_, err := Read(written(t, doc), "models/arm.glb")
		assert.ErrorContains(t, err, problem)
	}
	_, err := Read(fstest.MapFS{"a.glb": {Data: []byte("glTF")}}, "a.glb")
	assert.Error(t, err)
	_, err = Read(fstest.MapFS{}, "a.glb")
	assert.ErrorIs(t, err, fs.ErrNotExist)
}

func TestFlatSidesWithoutNormals(t *testing.T) {
	doc := arm(t)
	delete(doc.Meshes[0].Primitives[0].Attributes, gltf.JOINTS_0)
	doc.Nodes[0].Skin = nil
	m, err := Read(written(t, doc), "models/arm.glb")
	require.NoError(t, err)
	assert.Len(t, m.parts[0].mesh.Points, 6, "each triangle has its own")
	for _, p := range m.parts[0].mesh.Points {
		close3D(t, api.Vec3{Z: 1}, p.Normal)
	}
}

func TestBetweenTimes(t *testing.T) {
	c := channel{of: position, times: []float64{1, 3}, values: [][4]float64{{0}, {4}}}
	for seconds, want := range map[float64]float64{0: 0, 1: 0, 2: 2, 2.5: 3, 3: 4, 9: 4} {
		assert.InDelta(t, want, c.at(seconds)[0], 1e-9)
	}
	c.how = step
	assert.Zero(t, c.at(2.9)[0])
	c.how, c.values = curve, [][4]float64{{}, {0}, {0}, {0}, {4}, {}}
	assert.InDelta(t, 2, c.at(2)[0], 1e-9)
	assert.InDelta(t, 0.625, c.at(1.5)[0], 1e-9, "it begins slowly")
}
