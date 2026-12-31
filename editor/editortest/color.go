package editortest

import "fmt"

// ColorPicker is the open picker for a color.
type ColorPicker struct{ *Scope }

// The parts of a picker that one drags on.
const (
	ColorSquare  = "Saturation and brightness"
	HueStrip     = "Hue strip"
	OpacityStrip = "Opacity strip"
)

// PickColor opens the picker of a field or a cell, which stays open after the test function
// unless that closes it.
func (f *Field) PickColor(test func(*ColorPicker)) {
	e := f.in.e
	e.t.Helper()
	if swatch := "Pick " + f.name; f.in.Sees(swatch) {
		f.in.Click(swatch)
	} else {
		f.DoubleClick()
	}
	e.enter("the color picker", func() {
		e.t.Helper()
		p := &ColorPicker{e.part("Color picker", isPart)}
		p.nodes()
		test(p)
	})
}

// On is a place on one of the parts, from 0 to 1 to the right and down.
func (p *ColorPicker) On(part string, right, down float64) Target {
	const margin = 5
	of := named(part)
	return Target{text: fmt.Sprintf("%v, %v on %s", right, down, part), find: func(e *Editor, _ []node) (spot, string) {
		nodes, away := p.inside()
		if away != "" {
			return spot{}, away
		}
		found, problem := of.find(e, nodes)
		if problem != "" {
			return found, problem
		}
		b := found.at.Bounds
		found.x = b.X + margin + right*(b.W-2*margin)
		found.y = b.Y + margin + down*(b.H-2*margin)
		return found, ""
	}}
}

// Numbers returns the four numbers as the user sees them, by their names.
func (p *ColorPicker) Numbers(names ...string) (numbers []string) {
	p.e.t.Helper()
	for _, name := range names {
		numbers = append(numbers, p.Value(name))
	}
	return numbers
}

// IsOpen says if it still is.
func (p *ColorPicker) IsOpen() bool {
	_, away := p.inside()
	return away == ""
}
