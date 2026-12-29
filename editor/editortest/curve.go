package editortest

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/value"
)

// Curve is the large picture of a curve, and what is below it.
type Curve struct {
	*Scope
	field *Field
}

// Curve opens the curve of a field, if it is not open.
func (f *Field) Curve(test func(*Curve)) {
	e := f.in.e
	e.t.Helper()
	c := &Curve{f.in, f}
	if !f.in.Sees(c.picture()) {
		f.Click()
	}
	e.scrollTo(f.in, c.picture())
	e.enter("curve", func() { test(c) })
}

func (c *Curve) picture() string { return "Curve of " + c.field.name }

// InGame returns the points as the game has them, or none if it goes straight from 0 to 1.
func (c *Curve) InGame() (curve api.Curve) {
	c.e.t.Helper()
	if v, ok := c.field.InGame().(api.Value); ok {
		if err := value.Into(v, &curve); err != nil {
			c.e.fail("%v", err)
		}
	}
	return curve
}

// Place is where a time and a value are in the picture. All points fit in that, 16 from its
// edges.
func (c *Curve) Place(at, value float64) Target {
	const margin = 16
	picture := named(c.picture())
	return Target{text: fmt.Sprintf("%v, %v on the curve", at, value), find: func(e *Editor, nodes []node) (spot, string) {
		found, problem := picture.find(e, nodes)
		if problem != "" {
			return found, problem
		}
		curve := c.InGame()
		if len(curve) == 0 {
			curve = api.Curve{{}, {At: 1, Value: 1}}
		}
		low, high := curve[0].Value, curve[0].Value
		for _, p := range curve {
			low, high = min(low, p.Value), max(high, p.Value)
		}
		if low == high {
			low, high = low-1, high+1
		}
		b := found.at.Bounds
		found.x = b.X + margin + at*(b.W-2*margin)
		found.y = b.Y + margin + (high-value)/(high-low)*(b.H-2*margin)
		return found, ""
	}}
}

// Button clicks one of the buttons, by the first part of its name.
func (c *Curve) Button(name string) {
	c.e.t.Helper()
	c.Click(name + " " + c.field.name)
}
