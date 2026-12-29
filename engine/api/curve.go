package api

import (
	"math"
	"slices"
)

// Curve says how a value changes over time: points in the order of their time, and a
// smooth line through them. The line never swings past the points that it is between.
type Curve []CurvePoint

// CurvePoint is a place that a Curve goes through.
type CurvePoint struct {
	// At is the time, from 0 to 1. Of two points at the same time, the line jumps from
	// the first to the second.
	At     float64
	Value  float64
	Corner bool // the line has a corner here, instead of going on smoothly
}

// At returns the value at a time from 0 to 1. Before the first point and after the last,
// it stays what it is there. An empty curve goes straight from 0 to 1.
func (c Curve) At(t float64) float64 {
	if len(c) == 0 {
		return min(max(t, 0), 1)
	}
	last := len(c) - 1
	if !(t >= c[0].At) { // also if it is not a number
		return c[0].Value
	}
	if t >= c[last].At {
		return c[last].Value
	}
	i := 0
	for i+1 < last && c[i+1].At <= t {
		i++
	}
	a, b := c[i], c[i+1]
	long := b.At - a.At
	if long <= 0 {
		return b.Value // the points are not in order
	}
	out, in := c.slopes(i)
	s := (t - a.At) / long
	s2, s3 := s*s, s*s*s
	return (2*s3-3*s2+1)*a.Value + (s3-2*s2+s)*long*out + (3*s2-2*s3)*b.Value + (s3-s2)*long*in
}

// slopes returns how steep the line is where it leaves point i and where it comes in
// at the next one.
func (c Curve) slopes(i int) (out, in float64) {
	straight, _ := c.steep(i)
	out, atStart := c.slopeIn(i)
	in, atEnd := c.slopeIn(i + 1)
	// An end without a slope of its own bends evenly towards the other.
	switch {
	case !atStart && !atEnd:
		return straight, straight
	case !atStart:
		out = (3*straight - in) / 2
	case !atEnd:
		in = (3*straight - out) / 2
	}
	if c[i].Corner {
		out = straight
	}
	if c[i+1].Corner {
		in = straight
	}
	return out, in
}

// slopeIn returns how steep the line is in a point that it goes through smoothly, or
// false for one that has nothing on one of its sides.
func (c Curve) slopeIn(i int) (float64, bool) {
	before, ok := c.steep(i - 1)
	after, also := c.steep(i)
	if !ok || !also || c[i].Corner {
		return 0, false
	}
	if before*after <= 0 {
		return 0, true // it turns around here
	}
	return 2 / (1/before + 1/after), true // at most twice either one, which keeps it from swinging past
}

// steep returns the slope of the straight line from point i to the next, or false if
// there is no such line.
func (c Curve) steep(i int) (float64, bool) {
	if i < 0 || i+1 >= len(c) || c[i+1].At <= c[i].At {
		return 0, false
	}
	return (c[i+1].Value - c[i].Value) / (c[i+1].At - c[i].At), true
}

// Clone returns a copy that shares nothing with the curve.
func (c Curve) Clone() Curve { return slices.Clone(c) }

// Problem says what is wrong with the times of the points, or nothing.
func (c Curve) Problem() string {
	before := 0.0
	for _, p := range c {
		if math.IsNaN(p.At) || p.At < before || p.At > 1 {
			return "the times of its points must go up from 0 to 1"
		}
		before = p.At
	}
	return ""
}
