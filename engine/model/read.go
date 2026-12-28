package model

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // the image formats that glTF has
	_ "image/png"
	"io/fs"
	"maps"
	"math"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/qmuntal/gltf"
	"github.com/qmuntal/gltf/modeler"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// IsModel says if a path is that of a model.
func IsModel(file string) bool {
	ext := strings.ToLower(path.Ext(file))
	return ext == ".glb" || ext == ".gltf"
}

// unlit is the name of an extension of glTF for materials that take no light.
const unlit = "KHR_materials_unlit"

// Read reads a .glb or a .gltf file, with the files that this names beside it.
func Read(files fs.FS, file string) (m *Model, err error) {
	defer func() {
		// The library and the code here follow the numbers in the file, and those of a
		// broken one can lead anywhere.
		if problem := recover(); problem != nil {
			m, err = nil, fmt.Errorf("load model %s: the file is broken: %v", file, problem)
		}
	}()
	doc, err := decode(files, file)
	if err != nil {
		return nil, fmt.Errorf("load model %s: %w", file, err)
	}
	r := reader{doc: doc, files: files, dir: path.Dir(file), m: &Model{Files: []string{file}}, textures: map[int]*graphics.Texture{}}
	if err := r.read(); err != nil {
		return nil, fmt.Errorf("load model %s: %w", file, err)
	}
	for _, name := range named(doc) {
		r.m.Files = append(r.m.Files, path.Join(r.dir, name))
	}
	return r.m, nil
}

func decode(files fs.FS, file string) (*gltf.Document, error) {
	data, err := fs.ReadFile(files, file)
	if err != nil {
		return nil, err
	}
	doc := new(gltf.Document)
	if err := gltf.NewDecoderFS(bytes.NewReader(data), beside{files, path.Dir(file)}).Decode(doc); err != nil {
		return nil, err
	}
	for _, name := range doc.ExtensionsRequired {
		if name != unlit {
			return nil, fmt.Errorf("it needs %s, which is not supported: export it without that", name)
		}
	}
	return doc, nil
}

// beside has the files as they are named from a folder, which can also lead out of it.
type beside struct {
	files fs.FS
	dir   string
}

func (b beside) Open(name string) (fs.File, error) { return b.files.Open(path.Join(b.dir, name)) }

// Named returns the files that a .gltf file needs beside it, relative to its folder. A
// .glb file has everything in itself, but may name others too.
func Named(data []byte) ([]string, error) {
	doc := new(gltf.Document)
	// Without a file system, only what is in the file itself is read.
	err := gltf.NewDecoderFS(bytes.NewReader(data), nothing{}).Decode(doc)
	if names := named(doc); len(names) > 0 {
		return names, nil
	}
	return nil, err
}

type nothing struct{}

func (nothing) Open(name string) (fs.File, error) {
	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

// named returns the files that a document names, each once.
func named(doc *gltf.Document) (names []string) {
	add := func(uri string) {
		if uri == "" || strings.HasPrefix(uri, "data:") {
			return
		}
		if plain, err := url.PathUnescape(uri); err == nil {
			uri = plain
		}
		if !slices.Contains(names, uri) {
			names = append(names, uri)
		}
	}
	for _, b := range doc.Buffers {
		add(b.URI)
	}
	for _, i := range doc.Images {
		add(i.URI)
	}
	return names
}

// reader turns a document into a Model.
type reader struct {
	doc      *gltf.Document
	files    fs.FS
	dir      string
	m        *Model
	placed   map[int]int // where a node of the document is in the model
	textures map[int]*graphics.Texture
}

func (r *reader) read() error {
	if err := r.nodes(); err != nil {
		return err
	}
	for _, s := range r.doc.Skins {
		if err := r.skin(s); err != nil {
			return err
		}
	}
	for _, i := range slices.Sorted(maps.Keys(r.placed)) {
		n := r.doc.Nodes[i]
		if n.Mesh == nil {
			continue
		}
		for _, p := range r.doc.Meshes[*n.Mesh].Primitives {
			if err := r.part(r.placed[i], cmp.Or(n.Skin, new(-1)), p); err != nil {
				return err
			}
		}
	}
	if len(r.m.parts) == 0 {
		return errors.New("there is nothing to see in it")
	}
	for i, a := range r.doc.Animations {
		if err := r.animation(cmp.Or(a.Name, fmt.Sprintf("animation %d", i+1)), a); err != nil {
			return err
		}
	}
	r.m.still = r.m.Pose(Animation{}, 0)
	r.m.Box = boxOf(r.m.still)
	return nil
}

// nodes adds those of the scene in the document, or all if it has none.
func (r *reader) nodes() error {
	r.placed = map[int]int{}
	var roots []int
	if len(r.doc.Scenes) > 0 {
		first := 0
		if r.doc.Scene != nil {
			first = *r.doc.Scene
		}
		roots = r.doc.Scenes[first].Nodes
	} else {
		isChild := map[int]bool{}
		for _, n := range r.doc.Nodes {
			for _, c := range n.Children {
				isChild[c] = true
			}
		}
		for i := range r.doc.Nodes {
			if !isChild[i] {
				roots = append(roots, i)
			}
		}
	}
	var add func(i, parent int) error
	add = func(i, parent int) error {
		if _, twice := r.placed[i]; twice {
			return errors.New("a node of it is in two places")
		}
		n := r.doc.Nodes[i]
		at, size := n.TranslationOrDefault(), n.ScaleOrDefault()
		own := node{parent: parent, stance: stance{
			at: [4]float64{at[0], at[1], at[2]}, scale: [4]float64{size[0], size[1], size[2]}, turn: unit(n.RotationOrDefault()),
		}}
		if m := n.MatrixOrDefault(); m != gltf.DefaultMatrix {
			fixed := byRows(m)
			own.fixed = &fixed
		}
		r.placed[i] = len(r.m.nodes)
		r.m.nodes = append(r.m.nodes, own)
		for _, child := range n.Children {
			if err := add(child, r.placed[i]); err != nil {
				return err
			}
		}
		return nil
	}
	for _, i := range roots {
		if err := add(i, -1); err != nil {
			return err
		}
	}
	return nil
}

func byRows(columns [16]float64) (m scene.Matrix3D) {
	for i, v := range columns {
		m[i%4][i/4] = v
	}
	return m
}

func (r *reader) skin(s *gltf.Skin) error {
	own := skin{}
	for _, joint := range s.Joints {
		at, ok := r.placed[joint]
		if !ok {
			return errors.New("a bone is not in its scene")
		}
		own.joints = append(own.joints, at)
		own.inverses = append(own.inverses, scene.Unmoved())
	}
	if s.InverseBindMatrices != nil {
		inverses, err := modeler.ReadInverseBindMatrices(r.doc, r.doc.Accessors[*s.InverseBindMatrices], nil)
		if err != nil {
			return err
		}
		for i := range own.inverses {
			for row := range 4 {
				for column := range 4 {
					own.inverses[i][row][column] = float64(inverses[i][row][column])
				}
			}
		}
	}
	r.m.skins = append(r.m.skins, own)
	return nil
}

func (r *reader) part(at int, skin *int, p *gltf.Primitive) error {
	accessor := func(name string) *gltf.Accessor {
		if i, ok := p.Attributes[name]; ok {
			return r.doc.Accessors[i]
		}
		return nil
	}
	if accessor(gltf.POSITION) == nil || p.Mode == gltf.PrimitivePoints || p.Mode == gltf.PrimitiveLines ||
		p.Mode == gltf.PrimitiveLineLoop || p.Mode == gltf.PrimitiveLineStrip {
		return nil // there are no sides to see
	}
	places, err := modeler.ReadPosition(r.doc, accessor(gltf.POSITION), nil)
	if err != nil {
		return err
	}
	mesh := &graphics.Mesh{Points: make([]graphics.Point, len(places))}
	for i, at := range places {
		mesh.Points[i] = graphics.Point{At: vec3(at), Tint: graphics.White}
	}
	if err := r.corners(mesh, p); err != nil {
		return err
	}
	own := part{node: at, skin: *skin, mesh: mesh}
	if a := accessor(gltf.TEXCOORD_0); a != nil {
		from, err := modeler.ReadTextureCoord(r.doc, a, nil)
		if err != nil {
			return err
		}
		for i := range mesh.Points {
			mesh.Points[i].From = api.Vec2{X: float64(from[i][0]), Y: float64(from[i][1])}
		}
	}
	if a := accessor(gltf.COLOR_0); a != nil {
		colors, err := modeler.ReadColor64(r.doc, a, nil)
		if err != nil {
			return err
		}
		for i, c := range colors {
			var parts [4]float64
			for n := range c {
				parts[n] = float64(c[n]) / 0xffff
			}
			mesh.Points[i].Tint = tint(parts)
		}
	}
	if own.skin >= 0 {
		if own.pulls, err = r.pulls(accessor(gltf.JOINTS_0), accessor(gltf.WEIGHTS_0), len(places)); err != nil {
			return err
		}
	}
	if a := accessor(gltf.NORMAL); a != nil {
		normals, err := modeler.ReadNormal(r.doc, a, nil)
		if err != nil {
			return err
		}
		for i := range mesh.Points {
			mesh.Points[i].Normal = vec3(normals[i])
		}
	} else {
		own.flatten()
	}
	if own.look, err = r.look(p.Material); err != nil {
		return err
	}
	r.m.parts = append(r.m.parts, own)
	return nil
}

func vec3(v [3]float32) api.Vec3 {
	return api.Vec3{X: float64(v[0]), Y: float64(v[1]), Z: float64(v[2])}
}

// corners reads the triangles, which can be written as a strip or a fan too.
func (r *reader) corners(mesh *graphics.Mesh, p *gltf.Primitive) (err error) {
	var order []uint32
	if p.Indices != nil {
		if order, err = modeler.ReadIndices(r.doc, r.doc.Accessors[*p.Indices], nil); err != nil {
			return err
		}
	} else {
		for i := range mesh.Points {
			order = append(order, uint32(i))
		}
	}
	for _, corner := range order {
		if int(corner) >= len(mesh.Points) {
			return errors.New("a triangle has a corner that is not there")
		}
	}
	switch p.Mode {
	case gltf.PrimitiveTriangleStrip:
		for i := 0; i+2 < len(order); i++ {
			mesh.Corners = append(mesh.Corners, order[i], order[i+1+i%2], order[i+2-i%2])
		}
	case gltf.PrimitiveTriangleFan:
		for i := 1; i+1 < len(order); i++ {
			mesh.Corners = append(mesh.Corners, order[0], order[i], order[i+1])
		}
	default:
		mesh.Corners = order[:len(order)/3*3]
	}
	return nil
}

func (r *reader) pulls(joints, weights *gltf.Accessor, count int) ([][4]pull, error) {
	if joints == nil || weights == nil {
		return nil, errors.New("a mesh has a skeleton, but does not say which bones move it")
	}
	which, err := modeler.ReadJoints(r.doc, joints, nil)
	if err != nil {
		return nil, err
	}
	much, err := modeler.ReadWeights(r.doc, weights, nil)
	if err != nil {
		return nil, err
	}
	pulls := make([][4]pull, count)
	for i := range pulls {
		var sum float64
		for n := range 4 {
			pulls[i][n] = pull{int(which[i][n]), float64(much[i][n])}
			sum += pulls[i][n].weight
		}
		for n := range 4 {
			if sum > 0 {
				pulls[i][n].weight /= sum
			}
		}
	}
	return pulls, nil
}

// flatten gives every triangle points of its own, and the same light all over, as a mesh
// without normals should have.
func (p *part) flatten() {
	points := make([]graphics.Point, len(p.mesh.Corners))
	var pulls [][4]pull
	for i, corner := range p.mesh.Corners {
		points[i] = p.mesh.Points[corner]
		if p.pulls != nil {
			pulls = append(pulls, p.pulls[corner])
		}
	}
	corners := make([]uint32, len(points))
	for i := range corners {
		corners[i] = uint32(i)
		if i%3 == 2 {
			a, b, c := &points[i-2], &points[i-1], &points[i]
			normal := b.At.Sub(a.At).Cross(c.At.Sub(a.At)).Unit()
			a.Normal, b.Normal, c.Normal = normal, normal, normal
		}
	}
	p.mesh.Points, p.mesh.Corners, p.pulls = points, corners, pulls
}

// tint turns a color of glTF, which counts light, into one as the eye sees it.
func tint(c [4]float64) graphics.Tint {
	seen := func(part float64) float32 { return float32(math.Pow(max(part, 0), 1/2.2) * c[3]) }
	return graphics.Tint{R: seen(c[0]), G: seen(c[1]), B: seen(c[2]), A: float32(c[3])}
}

func (r *reader) look(material *int) (Look, error) {
	look := Look{Tint: graphics.White}
	if material == nil {
		return look, nil
	}
	m := r.doc.Materials[*material]
	_, look.Unlit = m.Extensions[unlit]
	look.Both = m.DoubleSided
	switch m.AlphaMode {
	case gltf.AlphaMask:
		look.Cutoff = max(m.AlphaCutoffOrDefault(), 1./255)
	case gltf.AlphaBlend:
		look.Through = true
	}
	surface := m.PBRMetallicRoughness
	if surface == nil {
		return look, nil
	}
	color := surface.BaseColorFactorOrDefault()
	if m.AlphaMode == gltf.AlphaOpaque {
		color[3] = 1
	}
	look.Tint = tint(color)
	if surface.BaseColorTexture == nil {
		return look, nil
	}
	var err error
	look.Texture, err = r.texture(surface.BaseColorTexture.Index)
	return look, err
}

func (r *reader) texture(i int) (*graphics.Texture, error) {
	if t := r.textures[i]; t != nil {
		return t, nil
	}
	t := r.doc.Textures[i]
	if t.Source == nil {
		return nil, errors.New("a texture has no image in a format that is supported")
	}
	img, err := r.image(r.doc.Images[*t.Source])
	if err != nil {
		return nil, err
	}
	smooth, repeat := true, true
	if t.Sampler != nil {
		s := r.doc.Samplers[*t.Sampler]
		smooth, repeat = s.MagFilter != gltf.MagNearest, s.WrapS != gltf.WrapClampToEdge
	}
	r.textures[i] = graphics.NewTexture(img, smooth, repeat)
	return r.textures[i], nil
}

func (r *reader) image(i *gltf.Image) (image.Image, error) {
	var data []byte
	var err error
	switch {
	case i.BufferView != nil:
		data, err = modeler.ReadBufferView(r.doc, r.doc.BufferViews[*i.BufferView])
	case i.IsEmbeddedResource():
		data, err = i.MarshalData()
	default:
		name, problem := url.PathUnescape(i.URI)
		if problem != nil {
			return nil, problem
		}
		data, err = fs.ReadFile(r.files, path.Join(r.dir, name))
	}
	if err != nil {
		return nil, err
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("image %s: %w", cmp.Or(i.Name, i.URI), err)
	}
	return img, nil
}

func (r *reader) animation(name string, a *gltf.Animation) error {
	own := Animation{Name: name}
	for _, c := range a.Channels {
		if c.Target.Node == nil {
			continue
		}
		at, ok := r.placed[*c.Target.Node]
		if !ok {
			continue // it moves something that is not seen
		}
		moves := channel{node: at}
		switch c.Target.Path {
		case gltf.TRSTranslation:
			moves.of = position
		case gltf.TRSRotation:
			moves.of = turn
		case gltf.TRSScale:
			moves.of = scale
		default:
			continue // the shape of a mesh cannot change in other ways yet
		}
		s := a.Samplers[c.Sampler]
		times, err := r.numbers(s.Input)
		if err != nil {
			return err
		}
		if moves.values, err = r.numbers(s.Output); err != nil {
			return err
		}
		for _, t := range times {
			moves.times = append(moves.times, t[0])
		}
		need := len(times)
		switch s.Interpolation {
		case gltf.InterpolationStep:
			moves.how = step
		case gltf.InterpolationCubicSpline:
			moves.how, need = curve, 3*need
		}
		if len(times) == 0 || len(moves.values) < need {
			return fmt.Errorf("the animation %q lacks some values", name)
		}
		own.Length = max(own.Length, moves.times[len(times)-1])
		own.channels = append(own.channels, moves)
	}
	r.m.Animations = append(r.m.Animations, own)
	return nil
}

// numbers reads up to four numbers for each thing that an accessor has.
func (r *reader) numbers(accessor int) (all [][4]float64, err error) {
	data, err := modeler.ReadAccessor(r.doc, r.doc.Accessors[accessor], nil)
	if err != nil {
		return nil, err
	}
	switch data := data.(type) {
	case []float32:
		for _, v := range data {
			all = append(all, [4]float64{float64(v)})
		}
	case [][3]float32:
		for _, v := range data {
			all = append(all, [4]float64{float64(v[0]), float64(v[1]), float64(v[2])})
		}
	case [][4]float32:
		for _, v := range data {
			all = append(all, [4]float64{float64(v[0]), float64(v[1]), float64(v[2]), float64(v[3])})
		}
	case [][4]int16:
		for _, v := range data {
			all = append(all, wholes(v, math.MaxInt16))
		}
	case [][4]int8:
		for _, v := range data {
			all = append(all, wholes(v, math.MaxInt8))
		}
	default:
		return nil, fmt.Errorf("an animation has values of a kind that is not supported: %T", data)
	}
	return all, nil
}

// wholes turns whole numbers that stand for those from -1 to 1 into these.
func wholes[T int8 | int16](v [4]T, most float64) (all [4]float64) {
	for i := range all {
		all[i] = max(float64(v[i])/most, -1)
	}
	return all
}
