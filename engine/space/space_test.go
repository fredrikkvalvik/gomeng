package space

import (
	"flag"
	"image"
	"image/color"
	"log"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/draw"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/engine/window"
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}
	code := 1
	if err := window.Beside(func() { code = m.Run() }); err != nil {
		log.Fatal(err)
	}
	os.Exit(code)
}

func skipIfShort(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("slow: needs a graphics card")
	}
}

func at(x, y, z float64) scene.Matrix3D { return scene.MoveTo(api.Vec3{X: x, Y: y, Z: z}) }

// from is a camera at a place that looks at another.
func from(place, to api.Vec3) Camera {
	return Camera{Place: scene.MoveTo(place).Mul(LookAlong(to.Sub(place))), Angle: 60, Height: 8, Far: 50, Ratio: 2}
}

func parallel(c Camera) Camera {
	c.Angle = 0
	return c
}

func TestCamera(t *testing.T) {
	seen := api.Vec3{X: 1, Y: 0.5, Z: -2}
	perspective := from(api.Vec3{X: 3, Y: 4, Z: 5}, api.Vec3{})
	for name, c := range map[string]Camera{"perspective": perspective, "parallel": parallel(perspective)} {
		p, far, ok := c.OnPicture(seen)
		require.True(t, ok, name)
		assert.InDelta(t, far, seen.Sub(c.Place.Origin()).Dot(c.Way()), 1e-9)
		ray := c.Ray(p)
		past := seen.Sub(ray.From)
		assert.InDelta(t, 0, past.Cross(ray.Way).Length(), 1e-9, "%s: the line goes through the place", name)

		// The matrix for the graphics card says the same.
		m, q := c.Sees(), [4]float64{}
		for r, row := range m {
			q[r] = row[0]*seen.X + row[1]*seen.Y + row[2]*seen.Z + row[3]
		}
		assert.InDelta(t, p.X, q[0]/q[3], 1e-9, name)
		assert.InDelta(t, p.Y, q[1]/q[3], 1e-9, name)

		center, _, _ := c.OnPicture(api.Vec3{})
		assert.InDelta(t, 0, center.X, 1e-9)
		assert.InDelta(t, 0, center.Y, 1e-9)
		above, _, _ := c.OnPicture(api.Vec3{Y: 1})
		assert.Greater(t, above.Y, 0.)
	}
	_, _, ok := perspective.OnPicture(api.Vec3{X: 6, Y: 8, Z: 10})
	assert.False(t, ok, "it is behind the camera")
	assert.InDelta(t, 100, parallel(perspective).Pixels(seen, 800), 1e-9)
	assert.False(t, hides(perspective.Sees(), scene.Box{Min: seen, Max: seen}))
	assert.True(t, hides(perspective.Sees(), scene.Box{Min: api.Vec3{X: 90}, Max: api.Vec3{X: 99, Y: 1, Z: 1}}))
}

// Something that is turned along a way points to where a step on that way is in the picture.
func TestTurnedAlongAWay(t *testing.T) {
	place := api.Vec3{X: 1, Y: 0.5, Z: -2}
	perspective := from(api.Vec3{X: 3, Y: 4, Z: 5}, api.Vec3{})
	perspective.Ratio = 1
	for name, c := range map[string]Camera{"perspective": perspective, "parallel": parallel(perspective)} {
		for _, way := range []api.Vec3{{X: 1}, {Y: 2}, {Z: 3}, {X: -1, Y: -1, Z: 1}} {
			a, _, _ := c.OnPicture(place)
			b, _, _ := c.OnPicture(place.Add(way.Mul(1e-6)))
			step := api.Vec2{X: b.X - a.X, Y: a.Y - b.Y}.Unit()
			turned := api.Vec2{X: 1}.Rotated(c.Turned(place, way))
			assert.InDelta(t, 0, step.Distance(turned), 1e-3, "%s %v", name, way)
		}
	}
	assert.Zero(t, perspective.Turned(place, api.Vec3{}))
	assert.Zero(t, parallel(perspective).Turned(place, perspective.Way()), "there is nothing to point at")
}

// The editor only knows how the world gets to its picture, and draws around what faces the camera.
func TestRightAndUpOfAPicture(t *testing.T) {
	onScreen := scene.Matrix{A: 200, D: -100, X: 200, Y: 100} // where Y goes down
	for name, c := range map[string]Camera{
		"in front":   from(api.Vec3{Z: 5}, api.Vec3{}),
		"beside":     from(api.Vec3{X: -3, Y: 4, Z: 5}, api.Vec3{X: 1}),
		"from above": {Place: scene.Turn(api.Vec3{X: -90, Y: 30}).Mul(scene.MoveTo(api.Vec3{Z: 9})), Angle: 60, Far: 50, Ratio: 2},
		"parallel":   parallel(from(api.Vec3{X: -3, Y: 4, Z: 5}, api.Vec3{})),
	} {
		c.Part = &scene.Matrix{A: 2, D: 2, X: 0.3, Y: -0.4}
		particle := Plane(scene.Unmoved(), api.TurnCamera, c.Place)
		right, up := c.Sees().Before(onScreen).RightAndUp()
		assert.InDelta(t, 0, right.Distance(particle.Axis(0)), 1e-9, name)
		assert.InDelta(t, 0, up.Distance(particle.Axis(1).Mul(-1)), 1e-9, name)
	}
}

func TestPlane(t *testing.T) {
	place := scene.MoveTo(api.Vec3{X: 5}).Mul(scene.Turn(api.Vec3{Y: 90})).Mul(scene.Stretch(api.Vec3{X: 2, Y: 3, Z: 4}))
	look := LookAlong(api.Vec3{Y: -1, Z: -1})
	goes := func(how api.Turn, x, y float64) api.Vec3 {
		return Plane(place, how, look).Apply(api.Vec3{X: x, Y: y}).Sub(api.Vec3{X: 5})
	}
	near := func(x, y, z float64, got api.Vec3) {
		t.Helper()
		assert.InDelta(t, 0, got.Sub(api.Vec3{X: x, Y: y, Z: z}).Length(), 1e-9, "%v", got)
	}
	near(0, 0, -2, goes(api.TurnEntity, 1, 0))
	near(0, -3, 0, goes(api.TurnEntity, 0, 1))
	near(0, 0, -2, goes(api.TurnGround, 1, 0))
	near(4, 0, 0, goes(api.TurnGround, 0, 1))
	near(2, 0, 0, goes(api.TurnUpright, 1, 0))
	near(0, -3, 0, goes(api.TurnUpright, 0, 1))
	near(2, 0, 0, goes(api.TurnCamera, 1, 0))
	down := 3 * 0.7071067811865476
	near(0, -down, down, goes(api.TurnCamera, 0, 1))
	near(2, 0, 0, Plane(place, api.TurnUpright, LookAlong(api.Vec3{Y: -1})).Direct(api.Vec3{X: 1}))
	assert.Equal(t, at(0, 0, 0), Plane(at(0, 0, 0), api.TurnGround, look).Mul(scene.Matrix3D{{1, 0, 0, 0}, {0, 0, 1, 0}, {0, 1, 0, 0}, {0, 0, 0, 1}}), "x, y is x, 0, y")
}

func TestMeshes(t *testing.T) {
	for _, form := range api.Form("").Choices() {
		m := Shape(api.Form(form))
		size := api.Vec3{X: 0.5, Y: 0.5, Z: 0.5}
		if form == "plane" {
			size.Y = 0
		}
		box := m.Box()
		assert.InDelta(t, 0, box.Max.Sub(size).Length(), 1e-9, form)
		assert.InDelta(t, 0, box.Min.Add(size).Length(), 1e-9, form)
		for i := 0; i < len(m.Corners); i += 3 {
			a, b, c := m.Points[m.Corners[i]], m.Points[m.Corners[i+1]], m.Points[m.Corners[i+2]]
			out := b.At.Sub(a.At).Cross(c.At.Sub(a.At))
			if out.Length() > 1e-9 { // at the ends of a ball some are only a line
				require.Greater(t, out.Dot(a.Normal), 0., "%s: triangle %d has its front outside", form, i/3)
			}
		}
	}
}

// painted is what is flat on a plane: squares with a color, one over the other.
func painted(plane scene.Matrix3D, size float64, colors ...color.Color) Thing {
	const fine = 64 // pixels of the sheet for a metre
	size *= fine
	sheet := &graphics.Sheet{}
	for _, c := range colors {
		img := image.NewRGBA(image.Rect(0, 0, 1, 1))
		img.Set(0, 0, c)
		part := graphics.NewImage(img)
		piece := draw.Whole(part)[0]
		piece.To = scene.Rect{Min: api.Vec2{X: -size / 2, Y: -size / 2}, Max: api.Vec2{X: size / 2, Y: size / 2}}
		draw.Image(sheet.Target(), part, scene.NewTransform().Matrix(), graphics.White, draw.Crisp, piece)
	}
	return Thing{Shadow: true, Flat: &Flat{Drawings: sheet.Drawings, Plane: plane.Mul(scene.Stretch(api.Vec3{X: 1. / fine, Y: 1. / fine, Z: 1}))}}
}

func solid(form api.Form, place scene.Matrix3D, c color.Color) Thing {
	mesh := Shape(form)
	_, _, _, a := c.RGBA()
	return Thing{Shadow: true, Around: mesh.Box(), Through: a < 0xffff, Solid: &graphics.Solid{Mesh: mesh, Place: place, Tint: graphics.White.Times(c), Lit: true}}
}

var (
	red   = color.RGBA{200, 0, 0, 255}
	green = color.RGBA{0, 200, 0, 255}
	blue  = color.RGBA{0, 0, 200, 255}
	clear = color.RGBA{0, 0, 100, 128} // blue, half of it to be seen
)

const width, height = 800, 400

// seen draws a world and returns a function for the color at a place in it.
func seen(t *testing.T, w *World, finer bool) func(place api.Vec3) color.RGBA {
	t.Helper()
	skipIfShort(t)
	if w.Light == [3]float32{} {
		w.Light = [3]float32{1, 1, 1}
	}
	picture := image.NewRGBA(image.Rect(0, 0, width, height))
	require.True(t, window.Do(func() {
		target := graphics.NewTarget(picture.Rect.Size())
		defer target.Free()
		target.DrawWorld(w.Picture(finer))
		target.Read(picture.Pix)
	}))
	return func(place api.Vec3) color.RGBA {
		p, _, ok := w.Camera.OnPicture(place)
		require.True(t, ok)
		return picture.RGBAAt(int((p.X+1)*width/2), int((1-p.Y)*height/2))
	}
}

func same(t *testing.T, want, got color.RGBA, why ...any) {
	t.Helper()
	for _, d := range []int{int(want.R) - int(got.R), int(want.G) - int(got.G), int(want.B) - int(got.B), int(want.A) - int(got.A)} {
		if d < -2 || d > 2 {
			assert.Equal(t, want, got, why...)
			return
		}
	}
}

func TestDepth(t *testing.T) {
	c := from(api.Vec3{Y: 4, Z: 6}, api.Vec3{})
	for _, camera := range []Camera{c, parallel(c)} {
		for _, finer := range []bool{false, true} {
			w := &World{Camera: camera, Things: []Thing{
				solid(api.FormBox, at(0, 0, 0), red),
				solid(api.FormBox, at(0, 0, -2), green),
				solid(api.FormPlane, at(0, -0.5, 0).Mul(scene.Stretch(api.Vec3{X: 9, Y: 1, Z: 9})), blue),
			}}
			look := seen(t, w, finer)
			same(t, red, look(api.Vec3{Y: 0.5}))
			same(t, red, look(api.Vec3{Z: 0.5}))
			same(t, green, look(api.Vec3{Y: 0.5, Z: -2}))
			same(t, blue, look(api.Vec3{X: 3, Y: -0.5}))
			assert.Zero(t, look(api.Vec3{X: 3, Y: 4}).A, "there is no sky")
		}
	}
}

func TestLayersInSpace(t *testing.T) {
	front, back := solid(api.FormBox, at(0, 0, 2), red), solid(api.FormBox, at(0, 0, 0), green)
	c := from(api.Vec3{Z: 6}, api.Vec3{})
	same(t, red, seen(t, &World{Camera: c, Things: []Thing{front, back}}, true)(api.Vec3{Z: 0.5}))
	back.Layer = 1
	same(t, green, seen(t, &World{Camera: c, Things: []Thing{front, back}}, true)(api.Vec3{Z: 0.5}), "a higher layer is in front")
}

func TestSunAndShadow(t *testing.T) {
	ground := solid(api.FormPlane, scene.Stretch(api.Vec3{X: 20, Y: 1, Z: 20}), color.White)
	above := solid(api.FormBox, at(0, 3, 0), red)
	w := &World{
		Camera: from(api.Vec3{X: 4, Y: 5, Z: 8}, api.Vec3{}), Light: [3]float32{0.25, 0.25, 0.25},
		Sun: Sun{Way: api.Vec3{Y: -1}, Light: [3]float32{0.75, 0.75, 0.75}, Reach: 40}, Things: []Thing{ground, above},
	}
	dark := color.RGBA{136, 136, 136, 255} // a quarter of the light, as the eye sees it
	look := seen(t, w, false)
	same(t, color.RGBA{255, 255, 255, 255}, look(api.Vec3{X: 2}), "all light together changes no color")
	same(t, dark, look(api.Vec3{}))
	w.Things[1].Shadow = false
	same(t, color.RGBA{255, 255, 255, 255}, seen(t, w, false)(api.Vec3{}))
	w.Things[1] = painted(scene.MoveTo(api.Vec3{Y: 3}).Mul(Plane(scene.Unmoved(), api.TurnGround, scene.Unmoved())), 1, red)
	w.Things[1].Shadow = true
	same(t, dark, seen(t, w, false)(api.Vec3{}), "what is flat has a shadow too")
	w.Things[1] = painted(scene.MoveTo(api.Vec3{Y: 3}).Mul(Plane(scene.Unmoved(), api.TurnGround, scene.Unmoved())), 1, color.RGBA{40, 0, 0, 40})
	same(t, color.RGBA{255, 255, 255, 255}, seen(t, w, false)(api.Vec3{}), "but not what can hardly be seen")
	w.Things[0].Solid.Lit = false
	w.Sun.Light = [3]float32{}
	same(t, color.RGBA{255, 255, 255, 255}, seen(t, w, false)(api.Vec3{}), "it takes no light")
}

func TestFog(t *testing.T) {
	w := &World{Camera: from(api.Vec3{Z: 10}, api.Vec3{}), Fog: graphics.Fog{Color: [3]float32{1, 1, 1}, Start: 5, End: 15}, Things: []Thing{
		painted(Plane(at(0, 0, 0), api.TurnEntity, scene.Unmoved()), 1, color.Black),
		painted(Plane(at(3, 0, 6), api.TurnEntity, scene.Unmoved()), 1, color.Black),
	}}
	look := seen(t, w, false)
	same(t, color.RGBA{127, 127, 127, 255}, look(api.Vec3{}))
	same(t, color.RGBA{0, 0, 0, 255}, look(api.Vec3{X: 2.6, Z: 6}))
}

func TestWhatIsFlatNeverFlickers(t *testing.T) {
	floor := solid(api.FormPlane, scene.Stretch(api.Vec3{X: 20, Y: 1, Z: 20}), green)
	lying := func(size float64, colors ...color.Color) Thing {
		return painted(Plane(scene.Unmoved(), api.TurnGround, scene.Unmoved()), size, colors...)
	}
	for _, place := range []api.Vec3{{X: 3, Y: 2, Z: 9}, {X: -9, Y: 3, Z: 2}, {Y: 40, Z: 0.1}, {X: 25, Y: 10, Z: 25}} {
		for _, camera := range []Camera{from(place, api.Vec3{}), parallel(from(place, api.Vec3{}))} {
			w := &World{Camera: camera, Things: []Thing{floor, lying(4, red), lying(2, green, blue)}}
			w.Things[1].Flat.Plane = scene.MoveTo(api.Vec3{X: 0.3, Z: 0.2}).Mul(w.Things[1].Flat.Plane)
			look := seen(t, w, false)
			for i := range 7 {
				same(t, blue, look(api.Vec3{X: float64(i)/5 - 0.6}), "from %v", place)
				same(t, red, look(api.Vec3{X: 1.3, Z: float64(i)/5 - 0.6}), "from %v", place)
			}
		}
	}
}

func TestSeeThroughFromTheBack(t *testing.T) {
	c := from(api.Vec3{Y: 1, Z: 8}, api.Vec3{Y: 1})
	standing := func(z float64, col color.Color) Thing {
		thing := painted(Plane(at(0, 1, z), api.TurnUpright, c.Place), 2, col)
		thing.Flat.Turned, thing.Flat.Shade = true, thing.Flat.Plane
		return thing
	}
	mixed := color.RGBA{100, 0, 100, 255}
	floor := painted(Plane(at(0, 0, 0), api.TurnGround, scene.Unmoved()), 20, green)
	for _, things := range [][]Thing{
		{standing(0, clear), standing(-1, red)},
		{standing(-1, red), standing(0, clear)},
		{standing(-1, red), standing(0, clear), floor},
		{solid(api.FormBox, at(0, 1, 0), clear), standing(-2, red), floor},
		{solid(api.FormBox, at(0, 1, -3), red), solid(api.FormBox, at(0, 1, 0), clear)},
		{painted(Plane(at(0, 1, 0), api.TurnEntity, scene.Unmoved()), 2, clear), standing(-0.1, red)},
	} {
		look := seen(t, &World{Camera: c, Things: things}, false)
		same(t, mixed, look(api.Vec3{Y: 1}))
	}
	look := seen(t, &World{Camera: c, Things: []Thing{standing(3, color.RGBA{50, 50, 50, 50}), standing(0, red)}}, false)
	assert.Greater(t, look(api.Vec3{Y: 1}).R, uint8(150), "what can hardly be seen hides nothing")
}

func TestOrderOnAFloor(t *testing.T) {
	c := from(api.Vec3{Y: 5, Z: 8}, api.Vec3{})
	floor := painted(Plane(at(0, 0, 4), api.TurnGround, scene.Unmoved()), 30, green)
	things := []Thing{floor}
	var want []*Thing
	for i := range 5 {
		thing := painted(Plane(at(float64(i), 0.5, float64(i*2)-9), api.TurnUpright, c.Place), 1, red)
		thing.Flat.Turned = true
		things = append(things, thing)
	}
	var all []through
	for i := range things {
		want = append(want, &things[i])
		corners := things[i].Flat.corners()
		all = append(all, through{thing: &things[i], corners: corners[:], flat: true, normal: things[i].Flat.Plane.Axis(0).Cross(things[i].Flat.Plane.Axis(1)).Unit()})
	}
	var got []*Thing
	for _, r := range fromTheBack(all, c) {
		got = append(got, r.thing)
	}
	assert.Equal(t, want, got, "the middle of the floor is closer than some that stand on it")
}

func Test2DAfterAWorld(t *testing.T) {
	skipIfShort(t)
	picture := image.NewRGBA(image.Rect(0, 0, 20, 10))
	require.True(t, window.Do(func() {
		target := graphics.NewTarget(picture.Rect.Size())
		defer target.Free()
		dot := image.NewRGBA(image.Rect(0, 0, 10, 10))
		for i := range dot.Pix {
			dot.Pix[i] = 255
		}
		img := graphics.NewImage(dot)
		show := func(x float64) {
			draw.Image(target, img, scene.Matrix{A: 1, D: 1, X: x}, graphics.White, draw.Crisp, draw.Whole(img)...)
		}
		target.Fill(color.Black)
		show(0)
		w := World{Camera: from(api.Vec3{Z: 9}, api.Vec3{}), Sky: graphics.White.Times(red)}
		target.Part(image.Rect(5, 0, 15, 10)).DrawWorld(w.Picture(true))
		show(12)
		target.Read(picture.Pix)
	}))
	same(t, color.RGBA{255, 255, 255, 255}, picture.RGBAAt(2, 5))
	same(t, red, picture.RGBAAt(8, 5), "only in its part, over what is there")
	same(t, color.RGBA{255, 255, 255, 255}, picture.RGBAAt(14, 5))
}

func TestLinesMeetSolids(t *testing.T) {
	ball := Shape(api.FormBall)
	thing := Thing{Around: ball.Box(), Solid: &graphics.Solid{Mesh: ball, Place: scene.MoveTo(api.Vec3{Z: -10}).Mul(scene.Stretch(api.Vec3{X: 4, Y: 4, Z: 4}))}}
	meets := func(x, y, way float64) (float64, bool) {
		return thing.Meets(api.Ray{From: api.Vec3{X: x, Y: y}, Way: api.Vec3{Z: way}})
	}
	d, ok := meets(0.01, 0.02, -1)
	assert.True(t, ok)
	assert.InDelta(t, 8, d, 0.05)
	_, ok = meets(1.6, 1.6, -1)
	assert.False(t, ok, "it is in the box, but beside the ball")
	_, ok = meets(3, 0, -1)
	assert.False(t, ok)
	_, ok = meets(0, 0, 1)
	assert.False(t, ok, "it is behind")

	plane := Shape(api.FormPlane)
	thing = Thing{Around: plane.Box(), Solid: &graphics.Solid{Mesh: plane, Place: scene.Unmoved()}}
	from := func(y float64) bool {
		_, ok := thing.Meets(api.Ray{From: api.Vec3{X: 0.1, Y: y, Z: 0.2}, Way: api.Vec3{Y: -y}})
		return ok
	}
	assert.True(t, from(1))
	assert.False(t, from(-1), "it has no back")
	thing.Solid.Both = true
	assert.True(t, from(-1))
	thing.Solid.Place = scene.Stretch(api.Vec3{X: 1, Z: 1})
	assert.False(t, from(1), "it has no size")
}
