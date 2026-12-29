package trajectory

import (
	"fmt"
	"math"
	"slices"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() { script.RegisterTool("Way", edit) }

// The names of the handles in a preview that a trajectory is drawn between.
const start, end = "From", "To"

// Ends puts two handles in the preview of a type that has a Trajectory. The tool draws the way
// between them, and the user can drag its points.
func Ends(p script.Preview, from, to script.Vec2) (a, b script.Handle) {
	return p.Handle(start, from), p.Handle(end, to)
}

// Ends3D is Ends in a 3D scene.
func Ends3D(p script.Preview, from, to script.Vec3) (a, b script.Handle3D) {
	return p.Handle3D(start, from), p.Handle3D(end, to)
}

// Target is Ends for something that is in the middle of the preview and stays there. Only the
// place it aims at can be dragged.
func Target(p script.Preview, to script.Vec2) script.Handle { return p.Handle(end, to) }

var readyMade = []struct {
	name  string
	shape []Point
}{
	{"Straight", nil},
	{"Arc", []Point{{Along: 0.5, Arc: 0.3}}},
	{"Bounce", []Point{{Along: 0.3, Arc: 0.3}, {Along: 0.6, Corner: true}, {Along: 0.8, Arc: 0.12}}},
	{"Swerve", []Point{{Along: 0.25, Arc: 0.15}, {Along: 0.75, Arc: -0.15}}},
}

// edit is the tool for a Trajectory.
func edit(t *script.Tool, w *Trajectory) {
	var names []string
	for _, r := range readyMade {
		names = append(names, r.name)
	}
	if name, picked := t.Menu("Shape", names...); picked {
		for _, r := range readyMade {
			if r.name == name {
				w.Shape = slices.Clone(r.shape)
			}
		}
	}
	from, _ := t.PreviewPlace(start) // or the middle, see Target
	if to, ok := t.PreviewPlace(end); ok {
		if at := draw(t, w, from, to); at >= 0 {
			t.Field(&w.Shape[at].Along)
			t.Field(&w.Shape[at].Arc)
			t.Field(&w.Shape[at].Corner)
			if t.Button("Delete the point") {
				w.Shape = slices.Delete(slices.Clone(w.Shape), at, at+1)
			}
		}
	}
	t.Field(&w.Sideways)
	t.Field(&w.Fixed)
	t.Field(&w.Speed)
	t.Field(&w.Pace)
	if last := len(w.Pace) - 1; last >= 0 && (w.Pace[0].Value != 0 || w.Pace[last].Value != 1) {
		t.Text("Pace: must begin with 0 and end with 1")
	}
}

func nameOf(point int) string { return fmt.Sprint("Point ", point+1) }

// draw shows the way in the preview, with a handle for each point. It returns which one is
// selected, or -1.
func draw(t *script.Tool, w *Trajectory, from, to script.Vec3) (selected int) {
	arc := w.acrossIn(t.In3D(), from, to)
	on := script.Plane{Middle: from, X: to.Sub(from), Y: arc}
	add(t, w, on)

	selected = -1
	var left []Point
	for i, p := range w.Shape {
		g := t.HandleOn(nameOf(i), on, script.Vec2{X: p.Along, Y: p.Arc}, p.Corner)
		if g.Deleted {
			continue
		}
		p.Along, p.Arc = g.At.X, g.At.Y
		left = append(left, p)
		if g.Selected {
			selected = i
		}
	}
	if len(left) < len(w.Shape) {
		selected = -1
	}
	w.Shape = left

	// Dots at equal times are far apart where it is fast.
	const beats = 20
	var dots []script.Vec3
	for i := 0; i <= beats; i++ {
		at, _ := w.follow(float64(i)/beats, from, to, arc)
		dots = append(dots, at)
	}
	t.Dots3D(dots)
	return selected
}

// add draws the line of the way, and adds a point where it is clicked twice.
func add(t *script.Tool, w *Trajectory, on script.Plane) {
	const steps = 24 // in each piece
	all := w.pieces(rulerFor(on.X, on.Y))
	var line []script.Vec3
	for i, p := range all {
		for step := 0; step < steps; step++ {
			at, _ := p.at(float64(step) / steps)
			line = append(line, on.At(at.Along, at.Arc))
		}
		if i == len(all)-1 {
			line = append(line, on.At(1, 0))
		}
	}
	place, clicked := t.Line3D("Way", line)
	if !clicked {
		return
	}
	closest := 0
	for i, at := range line {
		if at.Distance(place) < line[closest].Distance(place) {
			closest = i
		}
	}
	i := min(closest/steps, len(all)-1)
	p, _ := all[i].at(float64(closest-i*steps) / steps)
	// The place in steps of the plane, if that is no line.
	way := place.Sub(on.Middle)
	xx, xy, yy := on.X.Dot(on.X), on.X.Dot(on.Y), on.Y.Dot(on.Y)
	if flat := xx*yy - xy*xy; flat > 1e-9*xx*yy {
		x, y := way.Dot(on.X), way.Dot(on.Y)
		p = Point{Along: (x*yy - y*xy) / flat, Arc: (y*xx - x*xy) / flat}
	}
	w.Shape = slices.Insert(slices.Clone(w.Shape), i, Point{Along: rounded(p.Along), Arc: rounded(p.Arc)})
	t.Select(nameOf(i))
}

func rounded(v float64) float64 { return math.Round(v*100) / 100 }
