package space

import (
	"cmp"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// through is something that must be drawn after all that is behind it: what is flat, or
// can be seen through.
type through struct {
	thing   *Thing
	at      int // its place in the scene
	corners []api.Vec3
	far     float64 // of its middle, along the way that the camera looks
	normal  api.Vec3
	flat    bool // it has a plane with that normal
	above   int  // how many others on the same plane it lies on
}

// mostCompared is how many pairs are compared in one picture.
const mostCompared = 200_000

// fromTheBack sorts what must be drawn from the back. What is turned towards the camera is
// sorted by how far away it is, because all of that is parallel. Each of the others then
// gets its place between them: on which side of a plane something is counts for more than
// how far away its middle is, as for a floor and those who stand on it. Where two planes
// cut each other no order is right, but the depth that they leave still hides most.
func fromTheBack(all []through, c Camera) []through {
	from, way := c.Place.Origin(), c.Way()
	for i := range all {
		t := &all[i]
		box := boxOf(t.corners...)
		// Not exact, because things next to each other would else change places by rounding.
		t.far = math.Round(box.Min.Add(box.Max).Mul(0.5).Sub(from).Dot(way)*1024) / 1024
		t.at = i
	}
	byDistance := func(a, b through) int { return cmp.Compare(b.far, a.far) }
	slices.SortStableFunc(all, byDistance)
	var sorted, others []through
	for _, t := range all {
		if t.flat && t.thing.Flat.Turned {
			sorted = append(sorted, t)
		} else {
			others = append(others, t)
		}
	}
	if len(others)*len(all) > mostCompared {
		return all
	}
	for _, t := range others {
		at := len(sorted)
		for i, o := range sorted {
			if inFront(o, t, c) {
				at = i
				break
			}
			if t.flat && o.flat && sideOf(o, t, c) == on {
				t.above = max(t.above, o.above+1)
			}
		}
		for i, o := range sorted[at:] {
			if t.flat && o.flat && sideOf(t, o, c) == on {
				sorted[at+i].above = max(o.above, t.above+1)
			}
		}
		sorted = slices.Insert(sorted, at, t)
	}
	return sorted
}

// inFront says if a must be drawn after b.
func inFront(a, b through, c Camera) bool {
	if b.flat {
		switch sideOf(b, a, c) {
		case closer:
			return true
		case behind:
			return false
		case on:
			return a.at > b.at
		case across: // it says nothing
		}
	}
	if a.flat {
		switch sideOf(a, b, c) {
		case closer:
			return false
		case behind:
			return true
		case across, on: // it says nothing
		}
	}
	return a.far < b.far
}

// side is where something is, as seen from a plane.
type side int

const (
	across side = iota // on both sides alike
	closer             // where the camera is
	behind
	on // on the plane itself
)

// sideOf says where o is, as seen from the plane of t.
func sideOf(t, o through, c Camera) side {
	at := t.corners[0]
	eye := c.Place.Origin().Sub(at).Dot(t.normal)
	if c.Angle == 0 {
		eye = -c.Way().Dot(t.normal)
	}
	var low, high float64
	for i, p := range o.corners {
		d := p.Sub(at).Dot(t.normal)
		if i == 0 {
			low, high = d, d
		}
		low, high = min(low, d), max(high, d)
	}
	const touching = 1e-3
	most := (high - low) / 4 // the feet of a figure can be a little below the floor
	switch {
	case low >= -touching && high <= touching:
		return on
	case low >= -most && eye > 0, high <= most && eye < 0:
		return closer
	case low >= -most, high <= most:
		return behind
	}
	return across
}
