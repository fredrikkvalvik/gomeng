package space

import (
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// World is everything that is in 3D, and how it is seen.
type World struct {
	Camera Camera
	Sky    graphics.Tint
	Light  [3]float32 // from all sides
	Sun    Sun
	Fog    graphics.Fog
	Things []Thing // in the order of the scene
}

// Sun is a light that comes from the same direction everywhere.
type Sun struct {
	Way   api.Vec3 // where it shines to, with a length of 1
	Light [3]float32
	Reach float64 // how far from the camera there are shadows; 0 for none
}

// Thing is something in the world: a solid, or what is flat.
type Thing struct {
	Layer  int
	Shadow bool // it throws one
	Solid  *graphics.Solid
	Around scene.Box // the smallest box around the solid, before it is placed
	// Through is set if the solid can be seen through.
	Through bool
	Flat    *Flat
}

func (t *Thing) box() scene.Box {
	if t.Solid != nil {
		return t.Solid.Place.Around(t.Around)
	}
	corners := t.Flat.corners()
	return boxOf(corners[:]...)
}

// hardlySeen is how much there must be of something for a shadow.
const hardlySeen = 0.5

// Picture says how the world is drawn. A finer one has no jagged edges.
func (w *World) Picture(finer bool) graphics.World {
	picture := graphics.World{Eye: w.Camera.eye(), Sky: w.Sky, Light: w.Light, Fog: w.Fog, Finer: finer}
	picture.Sun = graphics.Sun{Way: w.Sun.Way, Light: w.Sun.Light}

	boxes := make([]scene.Box, len(w.Things))
	things := make([]*Thing, 0, len(w.Things))
	for i := range w.Things {
		t := &w.Things[i]
		if t.Flat != nil && t.Flat.isEmpty() {
			continue
		}
		boxes[len(things)] = t.box()
		things = append(things, t)
	}
	boxes = boxes[:len(things)]
	w.addShadows(&picture, things, boxes)

	byLayer := map[int][]*Thing{}
	var layers []int
	for i, t := range things {
		if hides(picture.Eye.Sees, boxes[i]) {
			continue
		}
		if byLayer[t.Layer] == nil {
			layers = append(layers, t.Layer)
		}
		byLayer[t.Layer] = append(byLayer[t.Layer], t)
	}
	slices.Sort(layers)
	for i, layer := range layers {
		first := len(picture.Steps)
		picture.Steps = w.addLayer(picture.Steps, byLayer[layer])
		if i > 0 && len(picture.Steps) > first {
			picture.Steps[first].Above = true
		}
	}
	return picture
}

// addLayer adds what is in one layer: first the solids, which hide each other whatever
// their order is, and then the rest from the back.
func (w *World) addLayer(steps []graphics.Step, things []*Thing) []graphics.Step {
	var solids []graphics.Solid
	var rest []through
	for _, t := range things {
		switch {
		case t.Flat != nil:
			corners := t.Flat.corners()
			normal := t.Flat.Plane.Axis(0).Cross(t.Flat.Plane.Axis(1)).Unit()
			rest = append(rest, through{thing: t, corners: corners[:], normal: normal, flat: true})
		case t.Through:
			corners := t.Solid.Place.Around(t.Around).Corners()
			rest = append(rest, through{thing: t, corners: corners[:]})
		default:
			solids = append(solids, *t.Solid)
		}
	}
	if len(solids) > 0 {
		steps = append(steps, graphics.Step{Solids: solids})
	}
	together := false // the last step has only what is turned to the camera
	for _, r := range fromTheBack(rest, w.Camera) {
		if r.thing.Solid != nil {
			steps = append(steps, graphics.Step{Solids: []graphics.Solid{*r.thing.Solid}, Through: true})
			together = false
			continue
		}
		flats := w.flats(r.thing.Flat, r.above)
		// These are parallel, so they are in the right order and do not need the depth of
		// each other. That is much faster for a crowd.
		if together && r.thing.Flat.Turned {
			last := &steps[len(steps)-1]
			last.Flats = append(last.Flats, flats...)
			continue
		}
		steps = append(steps, graphics.Step{Flats: flats})
		together = r.thing.Flat.Turned
	}
	return steps
}

// flats returns the drawings of a Flat, which lies on a number of others.
func (w *World) flats(f *Flat, above int) []graphics.Flat {
	normal := api.Vec3{}
	var lightAt *api.Vec3
	switch {
	case !f.Lit:
	case f.Turned:
		normal = api.Vec3{Y: 1}
		// It would be in its own shadow without a step towards the sun.
		place := f.Plane.Origin().Add(w.Sun.Way.Mul(-0.2))
		lightAt = &place
	default:
		normal = f.Plane.Axis(0).Cross(f.Plane.Axis(1)).Unit()
		if w.Camera.towards(f.Plane.Origin()).Dot(normal) > 0 {
			normal = normal.Mul(-1) // it is seen from behind
		}
	}
	flats := make([]graphics.Flat, len(f.Drawings))
	for i, d := range f.Drawings {
		flats[i] = graphics.Flat{Drawing: d, Plane: f.Plane, Normal: normal, LightAt: lightAt, Above: above + 1, NoDepth: f.NoDepth}
	}
	return flats
}

// towards returns the direction from the camera to a place.
func (c Camera) towards(place api.Vec3) api.Vec3 {
	if c.Angle == 0 {
		return c.Way()
	}
	return place.Sub(c.Place.Origin())
}

// addShadows says what the sun sees.
func (w *World) addShadows(picture *graphics.World, things []*Thing, boxes []scene.Box) {
	if w.Sun.Reach <= 0 || w.Sun.Light == [3]float32{} || len(things) == 0 {
		return
	}
	var all scene.Box
	some := false
	for i, t := range things {
		if !t.takesPart() {
			continue
		}
		if !some {
			all, some = boxes[i], true
		}
		all = all.With(boxes[i])
	}
	if !some {
		return
	}
	middle, radius := w.shaded(all)
	place := LookAlong(w.Sun.Way)
	// The shadow map moves in whole pixels, and its size in steps, so that the edges of
	// shadows do not crawl when the camera moves.
	radius = math.Exp2(math.Ceil(math.Log2(radius)*4) / 4)
	grain := 2 * radius / graphics.ShadowSize
	view := viewFrom(place)
	at := view.Apply(middle)
	at.X, at.Y = math.Round(at.X/grain)*grain, math.Round(at.Y/grain)*grain
	low, high := math.Inf(1), math.Inf(-1)
	for _, p := range all.Corners() {
		z := view.Apply(p).Z
		low, high = min(low, z), max(high, z)
	}
	low, high = low-1, high+1
	fit := scene.Matrix3D{{1 / radius, 0, 0, -at.X / radius}, {0, 1 / radius, 0, -at.Y / radius}, {0, 0, -2 / (high - low), (high + low) / (high - low)}, {0, 0, 0, 1}}
	picture.Sun.Sees, picture.Sun.Grain = fit.Mul(view), grain

	var solids []graphics.Solid
	var flats []graphics.Flat
	for i, t := range things {
		if !t.Shadow || hides(picture.Sun.Sees, boxes[i]) {
			continue
		}
		if t.Solid != nil {
			if t.Solid.Tint.A < hardlySeen {
				continue
			}
			s := *t.Solid
			if t.Through && s.Texture != nil {
				s.Cutoff = hardlySeen
			}
			solids = append(solids, s)
			continue
		}
		plane := t.Flat.Plane
		if t.Flat.Turned {
			plane = t.Flat.Shade
		}
		for _, d := range t.Flat.Drawings {
			flats = append(flats, graphics.Flat{Drawing: d, Plane: plane})
		}
	}
	if len(solids) > 0 {
		picture.Sun.Shadows = append(picture.Sun.Shadows, graphics.Step{Solids: solids})
	}
	if len(flats) > 0 {
		picture.Sun.Shadows = append(picture.Sun.Shadows, graphics.Step{Flats: flats})
	}
}

// takesPart says if a thing has to do with shadows: it throws one, or can have one on it.
func (t *Thing) takesPart() bool {
	return t.Shadow || t.Solid != nil && t.Solid.Lit || t.Flat != nil && t.Flat.Lit
}

// shaded returns the ball in which there are shadows: what the camera sees as far as they
// reach, or everything if that is less.
func (w *World) shaded(all scene.Box) (middle api.Vec3, radius float64) {
	c := w.Camera
	reach := min(w.Sun.Reach, c.Far)
	at, up := reach/2, c.Height/2
	if c.Angle != 0 {
		// The ball through the corners of what it sees, or around the far ones.
		slope := c.slope() * math.Hypot(1, c.Ratio)
		at, up = min(reach, reach/2*(1+slope*slope)), reach*c.slope()
	}
	out := up * math.Hypot(1, c.Ratio)
	middle, radius = c.Place.Origin().Add(c.Way().Mul(at)), math.Hypot(out, reach-at)
	if size := all.Max.Sub(all.Min).Length() / 2; size <= radius {
		return all.Min.Add(all.Max).Mul(0.5), max(size, 0.01)
	}
	return middle, radius
}

// LookAlong returns the matrix of something at the origin that looks a way along its -Z.
func LookAlong(way api.Vec3) scene.Matrix3D {
	t := api.Transform3D{}
	t.LookAt(way)
	return scene.Turn(t.Rotation)
}

// Alike returns look turned half around if its right is the left of another, so that a
// picture that is turned towards both is not mirrored in one.
func Alike(look, other scene.Matrix3D) scene.Matrix3D {
	if look.Axis(0).Dot(other.Axis(0)) >= 0 {
		return look
	}
	return look.Mul(scene.Stretch(api.Vec3{X: -1, Y: 1, Z: -1}))
}
