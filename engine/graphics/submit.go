package graphics

import (
	_ "embed"
	"image"
	"image/color"
	"runtime"
	"slices"
	"sync"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"

	_ "github.com/fredrikkvalvik/gomeng/engine/libffi" // for raylib on Linux
)

// command is something for the graphics card to do: to fill a part of a target, or to
// draw triangles or a World there.
type command struct {
	target *source
	clip   image.Rectangle

	fill  bool
	color color.RGBA

	texture      textured
	first, count int // vertices

	world *drawnWorld
}

// vertex is a corner of a triangle, as the shader gets it.
type vertex struct {
	at, from [2]float32
	tint     Tint
	sides    [4]float32
	blending Blending
}

// parts are how many numbers the parts of a vertex have, in the order of their locations
// in the shader.
var parts = []int32{2, 2, 4, 4, 1}

// queue is what waits for Submit.
type queue struct {
	commands []command
	vertices []vertex
	solids   []solidVertex
	flats    []flatVertex
}

var (
	waiting queue
	submits int // how many there have been
)

// add adds a command, or makes the last one longer if that does the same.
func (q *queue) add(c command) {
	if n := len(q.commands); n > 0 && !c.fill && c.world == nil {
		last := &q.commands[n-1]
		if !last.fill && last.world == nil && last.target == c.target && last.clip == c.clip && last.texture == c.texture {
			last.count += c.count
			return
		}
	}
	q.commands = append(q.commands, c)
}

// Submit lets the graphics card draw everything that waits for it. The window does it
// after each picture.
func Submit() {
	if !rl.IsWindowReady() {
		panic("graphics: there is no window; tests that draw must run inside of window.Beside")
	}
	if len(waiting.commands) > 0 {
		upload()
		run()
		clear(waiting.commands) // they would keep what they draw in memory
		waiting.commands, waiting.vertices = waiting.commands[:0], waiting.vertices[:0]
		waiting.solids, waiting.flats = waiting.solids[:0], waiting.flats[:0]
	}
	submits++
	forgetRooms(patience)
	forgetPages()
	deleteDiscarded()
}

// patience is for how many Submits something stays on the graphics card without being
// drawn, in case it comes back.
const patience = 60

// upload makes the textures and copies the pixels that the commands need.
func upload() {
	for _, p := range pages {
		if len(p.arriving) == 0 {
			continue
		}
		size := image.Pt(pageSize, pageSize)
		if p.texture == 0 {
			p.texture = newTexture(size, make([]byte, 4*size.X*size.Y))
		}
		for _, a := range p.arriving {
			to := rl.NewRectangle(float32(a.at.X), float32(a.at.Y), float32(a.pixels.Rect.Dx()), float32(a.pixels.Rect.Dy()))
			rl.UpdateTextureRec(texture(p.texture, size), to, a.pixels.Pix)
		}
		p.arriving = nil
	}
	for _, c := range waiting.commands {
		c.target.makeTarget()
		c.texture.make()
		if c.world != nil {
			c.world.make()
		}
	}
}

// make makes the texture, if it is one of its own.
func (t textured) make() {
	own := t.own
	switch {
	case own == nil || own.texture != 0:
	case own.pixels == nil:
		own.makeTarget() // nothing was ever drawn on it
	default:
		own.makeTexture()
	}
}

//go:embed blend.vert
var vertexCode string

//go:embed blend.frag
var fragmentCode string

//go:embed picture.glsl
var pictureCode string

// version must be the first line of a program.
const version = "#version 330\n"

// blend is the program for 2D, and what it needs.
var blend struct {
	program uint32
	size    int32 // where the program takes the size of the target
	stream  stream
}

// stream has the vertices of one kind that are new in each Submit.
type stream struct {
	layout, buffer uint32
	room           int // vertices in the buffer
}

// bind puts vertices on the graphics card and lets the next drawing take them. parts are
// how many numbers the parts of one have.
func bind[V any](s *stream, vertices []V, parts []int32) {
	if s.layout == 0 {
		s.layout = rl.LoadVertexArray()
	}
	rl.EnableVertexArray(s.layout)
	if len(vertices) <= s.room {
		if len(vertices) > 0 {
			rl.UpdateVertexBuffer(s.buffer, vertices, 0)
		}
		return
	}
	if s.buffer != 0 {
		rl.UnloadVertexBuffer(s.buffer)
	}
	s.room = 2 * len(vertices)
	filled := make([]V, s.room)
	copy(filled, vertices)
	s.buffer = rl.LoadVertexBuffer(filled, true)
	describe(int32(unsafe.Sizeof(filled[0])), parts)
}

// describe says how the vertices in the buffer that was just made are laid out.
func describe(size int32, parts []int32) {
	at := int32(0)
	for i, count := range parts {
		rl.SetVertexAttribute(uint32(i), count, rl.Float, false, size, at)
		rl.EnableVertexAttribute(uint32(i))
		at += 4 * count
	}
}

// prepare puts the vertices that wait on the graphics card.
func prepare() {
	if blend.program == 0 {
		blend.program = rl.LoadShaderProgram(vertexCode, version+pictureCode+fragmentCode)
		blend.size = rl.GetLocationUniform(blend.program, "size")
	}
	bind(&blend.stream, waiting.vertices, parts)
	if len(waiting.solids) > 0 {
		bind(&three.solids, waiting.solids, solidParts)
	}
	if len(waiting.flats) > 0 {
		bind(&three.flats, waiting.flats, flatParts)
	}
}

// run does what the commands say, and then leaves everything as raylib expects it.
func run() {
	prepare()
	start2D()
	var target *source
	for _, c := range waiting.commands {
		if c.world != nil {
			c.world.run(c.target, c.clip)
			start2D()
			target = nil
			continue
		}
		if c.target != target {
			target = c.target
			rl.EnableFramebuffer(target.framebuffer)
			rl.Viewport(0, 0, int32(target.size.X), int32(target.size.Y))
			rl.SetUniform(blend.size, []float32{float32(target.size.X), float32(target.size.Y)}, int32(rl.ShaderUniformVec2), 1)
		}
		rl.Scissor(int32(c.clip.Min.X), int32(c.clip.Min.Y), int32(c.clip.Dx()), int32(c.clip.Dy()))
		if c.fill {
			rl.ClearColor(c.color.R, c.color.G, c.color.B, c.color.A)
			rl.ClearScreenBuffers()
			continue
		}
		rl.EnableTexture(c.texture.id())
		rl.DrawVertexArray(int32(c.first), int32(c.count))
	}

	rl.DisableTexture()
	rl.DisableShader()
	rl.DisableVertexArray()
	rl.DisableFramebuffer()
	rl.DisableScissorTest()
	rl.EnableBackfaceCulling()
	rl.SetBlendMode(rl.BlendMode(rl.BlendAlpha))
}

// start2D makes everything ready for the commands that draw in 2D.
func start2D() {
	// This also draws what raylib itself has waiting and lets go of the shader, so it
	// must come first.
	rl.SetBlendFactors(rl.One, rl.OneMinusSrcAlpha, rl.FuncAdd)
	rl.SetBlendMode(rl.BlendMode(rl.BlendCustom))
	rl.EnableColorBlend()
	rl.DisableBackfaceCulling()
	rl.DisableDepthTest()
	rl.EnableScissorTest()
	rl.EnableShader(blend.program)
	rl.EnableVertexArray(blend.stream.layout)
	rl.ActiveTextureSlot(0)
}

func (t textured) id() uint32 {
	if t.page != nil {
		return t.page.texture
	}
	return t.own.texture
}

// handles name what something has on the graphics card. Those that are 0 it has not.
type handles struct{ texture, framebuffer, layout, buffer uint32 }

func (s *source) makeTexture() {
	if s.texture != 0 {
		return
	}
	var pixels []byte
	if s.pixels != nil {
		pixels = s.pixels.Pix
	}
	s.texture = newTexture(s.size, pixels)
	s.pixels = nil // the graphics card has them now
	s.cleanup = runtime.AddCleanup(s, discard, handles{texture: s.texture})
}

func (s *source) makeTarget() {
	if s.framebuffer != 0 {
		return
	}
	empty := s.pixels == nil && s.texture == 0
	s.makeTexture()
	s.framebuffer = rl.LoadFramebuffer()
	rl.FramebufferAttach(s.framebuffer, s.texture, rl.AttachmentColorChannel0, rl.AttachmentTexture2d, 0)
	if empty { // it has what was in that memory before
		rl.EnableFramebuffer(s.framebuffer)
		rl.ClearColor(0, 0, 0, 0)
		rl.ClearScreenBuffers()
		rl.DisableFramebuffer()
	}
	s.cleanup.Stop()
	s.cleanup = runtime.AddCleanup(s, discard, handles{texture: s.texture, framebuffer: s.framebuffer})
}

// newTexture returns a texture with these pixels. Without any, it can have every color.
func newTexture(size image.Point, pixels []byte) uint32 {
	img := rl.Image{Width: int32(size.X), Height: int32(size.Y), Mipmaps: 1, Format: rl.UncompressedR8g8b8a8}
	if pixels != nil {
		img.Data = unsafe.Pointer(&pixels[0])
	}
	return rl.LoadTextureFromImage(&img).ID
}

// texture is a texture as raylib's own functions want it.
func texture(id uint32, size image.Point) rl.Texture2D {
	return rl.Texture2D{ID: id, Width: int32(size.X), Height: int32(size.Y), Mipmaps: 1, Format: rl.UncompressedR8g8b8a8}
}

// discarded is what nothing has any more. Only the main thread can delete it.
var discarded struct {
	sync.Mutex
	all []handles
}

func discard(h handles) {
	discarded.Lock()
	defer discarded.Unlock()
	discarded.all = append(discarded.all, h)
}

func deleteDiscarded() {
	discarded.Lock()
	all := slices.Clone(discarded.all)
	discarded.all = discarded.all[:0]
	discarded.Unlock()
	for _, h := range all {
		if h.framebuffer != 0 {
			rl.UnloadFramebuffer(h.framebuffer)
		}
		if h.texture != 0 {
			rl.UnloadTexture(rl.Texture2D{ID: h.texture})
		}
		if h.buffer != 0 {
			rl.UnloadVertexArray(h.layout)
			rl.UnloadVertexBuffer(h.buffer)
		}
	}
}

// The ends of a copy from one framebuffer to another, and what is copied, as OpenGL names
// them.
const (
	readFramebuffer  = 0x8CA8
	writeFramebuffer = 0x8CA9
	colors           = 0x4000
)

// Show draws what is waiting and copies the target to the window, which must have as many
// pixels.
func (t *Target) Show() {
	Submit()
	t.on.makeTarget()
	x, y := int32(t.on.size.X), int32(t.on.size.Y)
	rl.BindFramebuffer(readFramebuffer, t.on.framebuffer)
	rl.BindFramebuffer(writeFramebuffer, 0)
	rl.BlitFramebuffer(0, 0, x, y, 0, y, x, 0, colors) // a window has its first row at the bottom
	rl.DisableFramebuffer()
}
