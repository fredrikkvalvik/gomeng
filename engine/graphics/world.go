package graphics

import (
	_ "embed"
	"image"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// World is a picture of something in 3D: what is there, and how it is seen. The package
// space says what is in there and in which order; here it is only drawn.
type World struct {
	Eye   Eye
	Sky   Tint       // behind everything; it can be see-through
	Light [3]float32 // from all sides, for the three colors: 1 keeps them as they are
	Sun   Sun
	Fog   Fog
	// Finer draws it with twice as many pixels in each direction, and then blends them,
	// so that nothing has jagged edges.
	Finer bool
	Steps []Step // from the first to the last
}

// Eye is where the world is seen from.
type Eye struct {
	// Sees turns places in the world into those in the picture: from -1 to 1 from left to
	// right, from the bottom to the top, and from close to far.
	Sees      scene.Matrix3D
	From, Way api.Vec3 // the place, and the direction with a length of 1
	Parallel  bool     // there is no perspective
}

// Sun is a light that comes from the same direction everywhere.
type Sun struct {
	Way   api.Vec3 // where it shines to, with a length of 1
	Light [3]float32
	// Sees is like that of an Eye, and says where there are shadows. A pixel of the
	// shadow map is Grain large in the world, and 0 if there are no shadows.
	Sees    scene.Matrix3D
	Grain   float64
	Shadows []Step // what throws them
}

// ShadowSize is how many pixels a shadow map has in each direction.
const ShadowSize = 2048

// Fog hides what is far away. It begins at a distance, and at another nothing else is
// seen. There is none if that is not larger.
type Fog struct {
	Color      [3]float32
	Start, End float64
}

// Step is a part of a World. It can have some solids, or some flats.
type Step struct {
	// Above makes the step cover everything that is there, however close that is.
	Above bool
	// Solids that are seen through must have a step of their own, with Through set.
	Solids  []Solid
	Through bool
	// Flats are drawn one over the other, and must be sorted for that. Only what was
	// there before the step can hide them.
	Flats []Flat
}

// Solid is a Mesh at a place in a World.
type Solid struct {
	Mesh    *Mesh
	Place   scene.Matrix3D
	Tint    Tint
	Texture *Texture // nil for only colors
	// Cutoff is how much of the texture there must be to be seen. The rest is whole
	// then. With 0 nothing is left out.
	Cutoff float64
	Lit    bool // it takes light
	Both   bool // its triangles are also seen from behind
}

// Flat is a Drawing on a plane in a World.
type Flat struct {
	Drawing Drawing
	Plane   scene.Matrix3D // from the sheet, where Z is 0, to the world
	// Normal is where the plane looks, for the light. It is zero if it takes none.
	Normal api.Vec3
	// LightAt is the place where all of it takes its light, unless it is nil.
	LightAt *api.Vec3
	// Above is how many others there are on the same plane, solids too, that it must cover.
	// They would flicker otherwise, like a rug on a floor.
	Above int
	// NoDepth is for what never has to hide something that is drawn after it. That saves
	// drawing it twice.
	NoDepth bool
}

// drawnWorld is a World whose vertices wait for Submit.
type drawnWorld struct {
	World
	finer  int
	steps  []drawnStep
	shades []drawnStep
}

type drawnStep struct {
	above, through, flat bool
	parts                []drawnPart
}

// drawnPart is what is drawn with one call.
type drawnPart struct {
	first, count int // in the vertices that wait, unless it is a mesh
	alone        *Solid

	picture textured // of flats
	noDepth bool     // the same
	look    look     // of solids
}

// look is what solids must share to be drawn with one call.
type look struct {
	texture *Texture
	cutoff  float64
	both    bool
}

// flatVertex is a corner of a triangle of a flat, as the shader gets it.
type flatVertex struct {
	at, lightAt, normal [3]float32
	from                [2]float32
	tint                Tint
	sides               [4]float32
	blending            Blending
	above               float32
}

var flatParts = []int32{3, 3, 3, 2, 4, 4, 1, 1}

// DrawWorld draws a World over all of the target.
func (t *Target) DrawWorld(w World) {
	if t.part.Empty() || t.sheet != nil {
		return
	}
	d := &drawnWorld{World: w, finer: 1}
	if w.Finer {
		d.finer = 2
	}
	d.steps = prepareSteps(w.Steps)
	if w.Sun.Grain > 0 {
		d.shades = prepareSteps(w.Sun.Shadows)
	}
	waiting.add(command{target: t.on, clip: t.part, world: d})
}

func prepareSteps(steps []Step) []drawnStep {
	drawn := make([]drawnStep, len(steps))
	for i, s := range steps {
		drawn[i] = drawnStep{above: s.Above, through: s.Through, flat: len(s.Flats) > 0}
		if len(s.Flats) > 0 {
			drawn[i].parts = joinFlats(s.Flats)
		} else {
			drawn[i].parts = joinSolids(s.Solids)
		}
	}
	return drawn
}

// joinSolids makes one part of all small ones that look the same.
func joinSolids(solids []Solid) (parts []drawnPart) {
	var looks []look // in their order, so that every picture is the same
	joined := map[look][]*Solid{}
	for i := range solids {
		s := &solids[i]
		l := look{s.Texture, s.Cutoff, s.Both}
		if !s.Mesh.joins() {
			parts = append(parts, drawnPart{alone: s, look: l})
			continue
		}
		if joined[l] == nil {
			looks = append(looks, l)
		}
		joined[l] = append(joined[l], s)
	}
	for _, l := range looks {
		first := len(waiting.solids)
		for _, s := range joined[l] {
			waiting.solids = s.join(waiting.solids)
		}
		parts = append(parts, drawnPart{first: first, count: len(waiting.solids) - first, look: l})
	}
	return parts
}

// join adds the triangles of a solid where it is.
func (s *Solid) join(vertices []solidVertex) []solidVertex {
	turn := s.turn()
	lit := float32(0)
	if s.Lit {
		lit = 1
	}
	points := make([]solidVertex, len(s.Mesh.Points))
	for i, p := range s.Mesh.Points {
		points[i] = solidVertex{three32(s.Place.Apply(p.At)), three32(turn.Direct(p.Normal)), [2]float32{float32(p.From.X), float32(p.From.Y)}, p.Tint.Mul(s.Tint), lit}
	}
	mirrored := s.Place.Volume() < 0
	for i := 0; i+2 < len(s.Mesh.Corners); i += 3 {
		a, b, c := s.Mesh.Corners[i], s.Mesh.Corners[i+1], s.Mesh.Corners[i+2]
		if mirrored { // or its front would be at the back
			b, c = c, b
		}
		vertices = append(vertices, points[a], points[b], points[c])
	}
	return vertices
}

// turn returns the matrix for the normals, whose lengths do not matter. They stay at a
// right angle to a plane, also when that is stretched.
func (s *Solid) turn() scene.Matrix3D {
	x, y, z := s.Place.Axis(0), s.Place.Axis(1), s.Place.Axis(2)
	nx, ny, nz := y.Cross(z), z.Cross(x), x.Cross(y)
	if s.Place.Volume() < 0 {
		nx, ny, nz = nx.Mul(-1), ny.Mul(-1), nz.Mul(-1)
	}
	return scene.Matrix3D{{nx.X, ny.X, nz.X, 0}, {nx.Y, ny.Y, nz.Y, 0}, {nx.Z, ny.Z, nz.Z, 0}, {0, 0, 0, 1}}
}

// joinFlats makes one part of those next to each other that have the same texture.
func joinFlats(flats []Flat) (parts []drawnPart) {
	for _, f := range flats {
		if len(f.Drawing.Quads) == 0 {
			continue
		}
		picture, moved := textureOf(f.Drawing.Image.from)
		first := len(waiting.flats)
		for _, quad := range f.Drawing.Quads {
			var corners [4]flatVertex
			for i, c := range quad {
				on := f.Drawing.Place.Apply(c.At)
				at := f.Plane.Apply(api.Vec3{X: on.X, Y: on.Y})
				lightAt := at
				if f.LightAt != nil {
					lightAt = *f.LightAt
				}
				corners[i] = flatVertex{
					at: three32(at), lightAt: three32(lightAt), normal: three32(f.Normal),
					from:     [2]float32{float32(c.From.X + float64(moved.X)), float32(c.From.Y + float64(moved.Y))},
					tint:     f.Drawing.Tint,
					sides:    [4]float32{float32(c.Sides[0]), float32(c.Sides[1]), float32(c.Sides[2]), float32(c.Sides[3])},
					blending: f.Drawing.Blending,
					above:    float32(f.Above),
				}
			}
			waiting.flats = append(waiting.flats, corners[0], corners[1], corners[2], corners[1], corners[2], corners[3])
		}
		count := len(waiting.flats) - first
		if n := len(parts); n > 0 && parts[n-1].picture == picture && parts[n-1].noDepth == f.NoDepth {
			parts[n-1].count += count
			continue
		}
		parts = append(parts, drawnPart{first: first, count: count, picture: picture, noDepth: f.NoDepth})
	}
	return parts
}

// make puts what the world needs on the graphics card.
func (w *drawnWorld) make() {
	for _, steps := range [][]drawnStep{w.steps, w.shades} {
		for _, s := range steps {
			for _, p := range s.parts {
				p.picture.make()
				if p.look.texture != nil {
					p.look.texture.make()
				}
				if p.alone != nil {
					p.alone.Mesh.make()
				}
			}
		}
	}
}

//go:embed light.glsl
var lightCode string

//go:embed solid.vert
var solidVertexCode string

//go:embed solid.frag
var solidFragmentCode string

//go:embed flat.vert
var flatVertexCode string

//go:embed flat.frag
var flatFragmentCode string

//go:embed copy.vert
var copyVertexCode string

//go:embed copy.frag
var copyFragmentCode string

// program is one for the graphics card, and where it takes what it is told.
type program struct {
	id     uint32
	places map[string]int32
}

func load(vertex, fragment string) *program {
	return &program{rl.LoadShaderProgram(vertex, fragment), map[string]int32{}}
}

func (p *program) place(name string) int32 {
	at, ok := p.places[name]
	if !ok {
		at = rl.GetLocationUniform(p.id, name)
		p.places[name] = at
	}
	return at
}

func (p *program) set(name string, to ...float32) {
	kinds := []int32{int32(rl.ShaderUniformFloat), int32(rl.ShaderUniformVec2), int32(rl.ShaderUniformVec3), int32(rl.ShaderUniformVec4)}
	rl.SetUniform(p.place(name), to, kinds[len(to)-1], 1)
}

func (p *program) setMatrix(name string, m scene.Matrix3D) {
	var f [16]float32
	for i := range f {
		f[i] = float32(m[i/4][i%4])
	}
	rl.SetUniformMatrix(p.place(name), rl.NewMatrix(f[0], f[1], f[2], f[3], f[4], f[5], f[6], f[7], f[8], f[9], f[10], f[11], f[12], f[13], f[14], f[15]))
}

// three is what every World needs on the graphics card.
var three struct {
	solid, flat, copied *program
	solids, flats       stream
	empty               uint32 // a layout for the vertices that the shader makes itself

	shadows, shadowMap uint32
	rooms              []*room
}

// room is where a World is drawn before it is copied to its target. Others of the same
// size use it too.
type room struct {
	size                      image.Point
	framebuffer, color, depth uint32
	used                      int // the number of the Submit that it was last needed for
}

func start3D() {
	if three.solid != nil {
		return
	}
	three.solid = load(solidVertexCode, version+lightCode+solidFragmentCode)
	three.flat = load(flatVertexCode, version+pictureCode+lightCode+flatFragmentCode)
	three.copied = load(copyVertexCode, copyFragmentCode)
	three.empty = rl.LoadVertexArray()
	three.shadows = rl.LoadFramebuffer()
	three.shadowMap = rl.LoadTextureDepth(ShadowSize, ShadowSize, false)
	rl.FramebufferAttach(three.shadows, three.shadowMap, rl.AttachmentDepth, rl.AttachmentTexture2d, 0)
}

func roomOf(size image.Point) *room {
	for _, r := range three.rooms {
		if r.size == size {
			r.used = submits
			return r
		}
	}
	forgetRooms(2) // a new size often replaces another, and while a window is resized, all are new
	r := &room{size: size, used: submits, framebuffer: rl.LoadFramebuffer(), color: newTexture(size, nil)}
	r.depth = rl.LoadTextureDepth(int32(size.X), int32(size.Y), true)
	rl.FramebufferAttach(r.framebuffer, r.color, rl.AttachmentColorChannel0, rl.AttachmentTexture2d, 0)
	rl.FramebufferAttach(r.framebuffer, r.depth, rl.AttachmentDepth, rl.AttachmentRenderbuffer, 0)
	three.rooms = append(three.rooms, r)
	return r
}

// forgetRooms gives back those that the last Submits did not draw.
func forgetRooms(patience int) {
	kept := three.rooms[:0]
	for _, r := range three.rooms {
		if submits-r.used < patience {
			kept = append(kept, r)
			continue
		}
		rl.UnloadFramebuffer(r.framebuffer) // with the depth
		rl.UnloadTexture(rl.Texture2D{ID: r.color})
	}
	clear(three.rooms[len(kept):])
	three.rooms = kept
}

// run draws the world into a part of a target.
func (w *drawnWorld) run(target *source, part image.Rectangle) {
	start3D()
	rl.EnableDepthTest()
	rl.EnableDepthMask()
	rl.DisableScissorTest()
	if len(w.shades) > 0 {
		rl.ActiveTextureSlot(shadowSlot)
		rl.EnableTexture(rl.GetTextureIdDefault()) // the shadow map cannot be read meanwhile
		rl.ActiveTextureSlot(0)
		rl.EnableFramebuffer(three.shadows)
		rl.Viewport(0, 0, ShadowSize, ShadowSize)
		rl.ClearScreenBuffers()
		for _, s := range w.shades {
			w.shade(s)
		}
	}

	r := roomOf(part.Size().Mul(w.finer))
	rl.EnableFramebuffer(r.framebuffer)
	rl.Viewport(0, 0, int32(r.size.X), int32(r.size.Y))
	sky := func(part float32) uint8 { return uint8(min(max(part, 0), 1)*255 + 0.5) }
	rl.ClearColor(sky(w.Sky.R), sky(w.Sky.G), sky(w.Sky.B), sky(w.Sky.A))
	rl.ClearScreenBuffers()
	w.look(three.solid)
	w.look(three.flat)
	for _, s := range w.steps {
		w.draw(s)
	}

	rl.DisableDepthTest()
	rl.DisableBackfaceCulling()
	rl.EnableScissorTest()
	rl.EnableFramebuffer(target.framebuffer)
	rl.Viewport(0, 0, int32(target.size.X), int32(target.size.Y))
	rl.Scissor(int32(part.Min.X), int32(part.Min.Y), int32(part.Dx()), int32(part.Dy()))
	rl.EnableShader(three.copied.id)
	three.copied.set("corner", float32(part.Min.X), float32(part.Min.Y))
	three.copied.set("finer", float32(w.finer))
	rl.EnableVertexArray(three.empty)
	rl.EnableTexture(r.color)
	rl.DrawVertexArray(0, 3)
}

// shadowSlot is the texture slot of the shadow map; that of a picture is 0.
const shadowSlot = 1

// look tells a program how the world is seen.
func (w *drawnWorld) look(p *program) {
	rl.EnableShader(p.id)
	sees := w.Eye.Sees
	for i := range sees[1] {
		sees[1][i] = -sees[1][i] // the first row of a target is the top of the picture
	}
	p.setMatrix("view", sees)
	p.set("everywhere", w.Light[:]...)
	toSun, eye, way := three32(w.Sun.Way.Mul(-1)), three32(w.Eye.From), three32(w.Eye.Way)
	p.set("toSun", toSun[:]...)
	p.set("sunColor", w.Sun.Light[:]...)
	p.setMatrix("sunSees", w.Sun.Sees)
	p.set("grain", float32(w.Sun.Grain))
	p.set("eye", eye[:]...)
	parallel, toEye := float32(0), [3]float32{}
	if w.Eye.Parallel {
		parallel, toEye = 1, three32(w.Eye.Way.Mul(-1))
	}
	p.set("ahead", way[0], way[1], way[2], parallel)
	if p == three.solid {
		p.set("toEye", toEye[:]...)
	}
	p.set("fogColor", w.Fog.Color[:]...)
	grows := float32(0)
	if w.Fog.End > w.Fog.Start {
		grows = float32(1 / (w.Fog.End - w.Fog.Start))
	}
	p.set("fogReach", float32(w.Fog.Start), grows)
	p.set("onlyDepth", 0)
	rl.SetUniform(p.place("shadows"), []int32{shadowSlot}, int32(rl.ShaderUniformInt), 1)
	rl.ActiveTextureSlot(shadowSlot)
	rl.EnableTexture(three.shadowMap)
	rl.ActiveTextureSlot(0)
}

// shade draws a step into the shadow map.
func (w *drawnWorld) shade(s drawnStep) {
	p := three.solid
	if s.flat {
		p = three.flat
	}
	rl.EnableShader(p.id)
	p.setMatrix("view", w.Sun.Sees)
	p.set("onlyDepth", 1)
	rl.DisableBackfaceCulling()
	w.drawParts(s, false)
}

func (w *drawnWorld) draw(s drawnStep) {
	if s.above {
		// Only the depth: the colors are kept.
		rl.ColorMask(false, false, false, false)
		rl.ClearScreenBuffers()
		rl.ColorMask(true, true, true, true)
	}
	p := three.solid
	if s.flat {
		p = three.flat
	}
	rl.EnableShader(p.id)
	onlyDepth := func() {
		s := s
		s.parts = slices.DeleteFunc(slices.Clone(s.parts), func(p drawnPart) bool { return p.noDepth })
		rl.ColorMask(false, false, false, false)
		p.set("onlyDepth", 1)
		w.drawParts(s, true)
		p.set("onlyDepth", 0)
		rl.ColorMask(true, true, true, true)
	}
	switch {
	case s.flat:
		// Their depth comes after all of their colors, or parts on the same plane would
		// hide each other.
		rl.DisableBackfaceCulling()
		rl.DisableDepthMask()
		w.drawParts(s, true)
		rl.EnableDepthMask()
		onlyDepth()
	case s.through:
		// The depth comes first, so that only its front is seen, not all that is inside.
		onlyDepth()
		w.drawParts(s, true)
	default:
		w.drawParts(s, true)
	}
}

// drawParts draws with the program that is set. If it culls, triangles are only seen from
// their front.
func (w *drawnWorld) drawParts(s drawnStep, culls bool) {
	if s.flat {
		rl.EnableVertexArray(three.flats.layout)
		for _, part := range s.parts {
			rl.EnableTexture(part.picture.id())
			rl.DrawVertexArray(int32(part.first), int32(part.count))
		}
		return
	}
	p := three.solid
	for _, part := range s.parts {
		mirrored := false
		if part.alone != nil {
			tint, light := part.alone.Tint, float32(0)
			if part.alone.Lit {
				light = 1
			}
			p.setMatrix("place", part.alone.Place)
			p.setMatrix("turn", part.alone.turn())
			p.set("shade", tint.R, tint.G, tint.B, tint.A)
			p.set("light", light)
			mirrored = part.alone.Place.Volume() < 0
			rl.EnableVertexArray(part.alone.Mesh.layout)
		} else {
			p.setMatrix("place", scene.Unmoved())
			p.setMatrix("turn", scene.Unmoved())
			p.set("shade", 1, 1, 1, 1)
			p.set("light", 1)
			rl.EnableVertexArray(three.solids.layout)
		}
		if part.look.texture != nil {
			rl.EnableTexture(part.look.texture.id)
		} else {
			rl.EnableTexture(rl.GetTextureIdDefault()) // a white pixel
		}
		p.set("cutoff", float32(part.look.cutoff))
		if culls {
			switch {
			case part.look.both:
				rl.DisableBackfaceCulling()
			case mirrored:
				rl.EnableBackfaceCulling()
				rl.SetCullFace(rl.CullFaceBack)
			default:
				// The picture is upside down for the graphics card, so what it calls the
				// front is the back.
				rl.EnableBackfaceCulling()
				rl.SetCullFace(rl.CullFaceFront)
			}
		}
		count := part.count
		if part.alone != nil {
			count = len(part.alone.Mesh.Corners)
		}
		rl.DrawVertexArray(int32(part.first), int32(count))
	}
	rl.SetCullFace(rl.CullFaceBack)
}
