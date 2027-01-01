// Package model reads 3D models from glTF files, and says what they look like while one of
// their animations plays. It needs no window, so a game knows the size of its models
// without one too.
package model

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/graphics"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
)

// Model is what a glTF file has.
type Model struct {
	Animations []Animation
	// Box is the smallest box around the model while it stands still.
	Box scene.Box
	// Files are those that it was read from: its own, and others that this one names.
	Files []paths.InGame

	nodes []node // a parent always comes before its children
	skins []skin
	parts []part
	still []Part
}

// Animation is one of the movements of a Model.
type Animation struct {
	Name     string
	Length   float64 // in seconds
	channels []channel
}

// Animation returns the one with a name, or false if there is none.
func (m *Model) Animation(name string) (Animation, bool) {
	for _, a := range m.Animations {
		if a.Name == name {
			return a, true
		}
	}
	return Animation{}, false
}

// node is a place that moves with another one.
type node struct {
	parent int // or -1
	stance stance
	fixed  *scene.Matrix3D // instead of a stance; then it is never animated
}

// skin says which nodes pull at the points of a mesh, as bones do.
type skin struct {
	joints   []int
	inverses []scene.Matrix3D // from the mesh to the space of each joint
}

// part is something of one material.
type part struct {
	node, skin int // or -1
	mesh       *graphics.Mesh
	pulls      [][4]pull // for each point of the mesh, if it has a skin
	look       Look
}

// pull says how much a point follows a joint.
type pull struct {
	joint  int
	weight float64
}

// Look is what the material of a part says.
type Look struct {
	Tint    graphics.Tint
	Texture *graphics.Texture // nil for only colors
	Cutoff  float64           // as in graphics.Solid
	Both    bool              // it is seen from behind too
	Through bool              // it can be seen through
	Unlit   bool              // it takes no light
}

// Part is something of one material, as it is at a moment.
type Part struct {
	Look
	Mesh  *graphics.Mesh
	Place scene.Matrix3D // from the mesh to the model
	Box   scene.Box      // around the mesh, before it is placed
}

// Pose returns the parts of the model some seconds after an animation began. Without one
// it stands still.
func (m *Model) Pose(a Animation, seconds float64) []Part {
	if len(a.channels) == 0 && m.still != nil {
		return m.still
	}
	places := m.places(a, seconds)
	parts := make([]Part, len(m.parts))
	for i, p := range m.parts {
		parts[i] = Part{Look: p.look, Mesh: p.mesh, Place: scene.Unmoved()}
		if p.skin >= 0 {
			parts[i].Mesh = m.pulled(p, places)
		} else {
			parts[i].Place = places[p.node]
		}
		parts[i].Box = parts[i].Mesh.Box()
	}
	return parts
}

// places returns where the nodes are in the model.
func (m *Model) places(a Animation, seconds float64) []scene.Matrix3D {
	stances := make([]stance, len(m.nodes))
	for i, n := range m.nodes {
		stances[i] = n.stance
	}
	for _, c := range a.channels {
		c.move(&stances[c.node], seconds)
	}
	places := make([]scene.Matrix3D, len(m.nodes))
	for i, n := range m.nodes {
		places[i] = stances[i].matrix()
		if n.fixed != nil {
			places[i] = *n.fixed
		}
		if n.parent >= 0 {
			places[i] = places[n.parent].Mul(places[i])
		}
	}
	return places
}

// pulled returns the mesh of a part with a skin, with every point where its joints pull it.
func (m *Model) pulled(p part, places []scene.Matrix3D) *graphics.Mesh {
	s := m.skins[p.skin]
	moves := make([]scene.Matrix3D, len(s.joints))
	for i, joint := range s.joints {
		moves[i] = places[joint].Mul(s.inverses[i])
	}
	points := make([]graphics.Point, len(p.mesh.Points))
	for i, point := range p.mesh.Points {
		var move scene.Matrix3D
		for _, pull := range p.pulls[i] {
			if pull.weight == 0 {
				continue
			}
			from := &moves[pull.joint]
			for r := range 3 {
				for c := range 4 {
					move[r][c] += pull.weight * from[r][c]
				}
			}
		}
		point.At = move.Apply(point.At)
		point.Normal = move.Direct(point.Normal)
		points[i] = point
	}
	return &graphics.Mesh{Points: points, Corners: p.mesh.Corners, Once: true}
}

// boxOf returns the smallest box around all parts.
func boxOf(parts []Part) (box scene.Box) {
	for i, p := range parts {
		around := p.Place.Around(p.Box)
		if i == 0 {
			box = around
		}
		box = box.With(around)
	}
	return box
}

// stance is where a node is, relative to its parent.
type stance struct {
	at, scale [4]float64 // the fourth number does not count
	turn      [4]float64 // a quaternion
}

func (s stance) matrix() scene.Matrix3D {
	x, y, z, w := s.turn[0], s.turn[1], s.turn[2], s.turn[3]
	turn := [3][3]float64{
		{1 - 2*(y*y+z*z), 2 * (x*y - z*w), 2 * (x*z + y*w)},
		{2 * (x*y + z*w), 1 - 2*(x*x+z*z), 2 * (y*z - x*w)},
		{2 * (x*z - y*w), 2 * (y*z + x*w), 1 - 2*(x*x+y*y)},
	}
	m := scene.Unmoved()
	for r := range 3 {
		for c := range 3 {
			m[r][c] = turn[r][c] * s.scale[c]
		}
		m[r][3] = s.at[r]
	}
	return m
}

// channel moves one property of a node.
type channel struct {
	node  int
	of    property
	how   between
	times []float64
	// values has one for each time, or three for a curve: how it arrives, what it is and
	// how it leaves.
	values [][4]float64
}

type property int

const (
	position property = iota
	turn
	scale
)

// between says what happens between two times.
type between int

const (
	straight between = iota
	step
	curve
)

func (c *channel) move(s *stance, seconds float64) {
	switch v := c.at(seconds); c.of {
	case position:
		s.at = v
	case scale:
		s.scale = v
	case turn:
		s.turn = unit(v)
	}
}

// at returns the value some seconds after the start.
func (c *channel) at(seconds float64) [4]float64 {
	value := func(i int) [4]float64 {
		if c.how == curve {
			return c.values[3*i+1]
		}
		return c.values[i]
	}
	last := len(c.times) - 1
	if seconds <= c.times[0] {
		return value(0)
	}
	if seconds >= c.times[last] {
		return value(last)
	}
	i := 0
	for c.times[i+1] <= seconds {
		i++
	}
	length := c.times[i+1] - c.times[i]
	t := (seconds - c.times[i]) / length
	a, b := value(i), value(i+1)
	switch {
	case c.how == step:
		return a
	case c.how == curve:
		leaves, arrives := c.values[3*i+2], c.values[3*(i+1)]
		var v [4]float64
		for n := range v {
			v[n] = (2*t*t*t-3*t*t+1)*a[n] + length*(t*t*t-2*t*t+t)*leaves[n] + (3*t*t-2*t*t*t)*b[n] + length*(t*t*t-t*t)*arrives[n]
		}
		return v
	case c.of == turn:
		return turned(a, b, t)
	}
	return mixed(a, b, 1-t, t)
}

func mixed(a, b [4]float64, partA, partB float64) (v [4]float64) {
	for n := range v {
		v[n] = a[n]*partA + b[n]*partB
	}
	return v
}

// turned returns the turn between two others, going the shorter way at a constant speed.
func turned(a, b [4]float64, t float64) [4]float64 {
	var dot float64
	for n := range a {
		dot += a[n] * b[n]
	}
	if dot < 0 {
		b, dot = mixed(b, b, -1, 0), -dot
	}
	if dot > 0.9995 {
		return mixed(a, b, 1-t, t) // they are too close to divide by the angle
	}
	angle := math.Acos(dot)
	return mixed(a, b, math.Sin((1-t)*angle)/math.Sin(angle), math.Sin(t*angle)/math.Sin(angle))
}

func unit(q [4]float64) [4]float64 {
	length := math.Sqrt(q[0]*q[0] + q[1]*q[1] + q[2]*q[2] + q[3]*q[3])
	if length == 0 {
		return [4]float64{3: 1}
	}
	return mixed(q, q, 1/length, 0)
}
