package editortest

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Trajectory is a trajectory of an entry: its rows in the inspector, and its points in the
// preview.
type Trajectory struct {
	*Scope
	entry *Entry
	name  string
}

// FliesInPreviews puts two handles in all previews from now on, which the trajectories of an
// entry go between. If one is in 3D, the previews are.
func (g *Game) FliesInPreviews(from, to api.PreviewHandle) {
	g.t.Helper()
	g.now(func(r *run) { r.between = []string{from.Name, to.Name} })
	g.HasInPreviews(from, to)
}

// Trajectory is a field with a trajectory, which it selects the entry for.
func (y *Entry) Trajectory(name string, test func(*Trajectory)) {
	e := y.table.e
	e.t.Helper()
	y.Select()
	in := e.part("Inspector", isPart)
	e.scrollTo(in, "Shapes for "+name)
	e.enter(name, func() { test(&Trajectory{in, y, name}) })
}

// InGame returns it as the game has it. It is empty if the data does not set it.
func (w *Trajectory) InGame() (way api.Trajectory) {
	w.e.t.Helper()
	if v, ok := w.entry.value(w.name).(api.Value); ok {
		if err := value.Into(v, &way); err != nil {
			w.e.fail("%v", err)
		}
	}
	return way
}

// Place is a place in the preview, counted like a point of the shape.
func (w *Trajectory) Place(along, arc float64) Target {
	way := w.InGame()
	return inPreview(fmt.Sprintf("%v, %v on the trajectory", along, arc), func(r *run) (api.Vec2, bool) {
		var ends [2]api.Vec3
		for _, h := range r.previewPicture().Handles {
			for i, name := range r.between {
				if h.Name == name {
					ends[i] = h.Place
				}
			}
		}
		from, to := ends[0], ends[1]
		if r.preview.Eye != nil {
			at := from.Mix(to, along).Add(way.Across3D(from, to).Mul(arc))
			return worldFrom(r.preview.Eye.Place()).See(at)
		}
		a, b := api.Vec2{X: from.X, Y: from.Y}, api.Vec2{X: to.X, Y: to.Y}
		return a.Mix(b, along).Add(way.Across(a, b).Mul(arc)).Mul(previewUnit), true
	})
}

// Become picks one of the ready-made shapes.
func (w *Trajectory) Become(shape string) {
	w.e.t.Helper()
	w.Click("Shapes for " + w.name)
	w.e.Click(shape)
}

// Button clicks one of its buttons, by the first part of its name.
func (w *Trajectory) Button(name string) {
	w.e.t.Helper()
	w.Click(name + " " + w.name)
}

// Part is one of its other rows, such as Sideways.
func (w *Trajectory) Part(name string, test func(*Field)) {
	w.e.t.Helper()
	w.e.inspectorField(name, func() any {
		v, _ := w.entry.value(w.name).(api.Value)
		return plain(valueIn(v.Fields, name))
	}, test)
}
