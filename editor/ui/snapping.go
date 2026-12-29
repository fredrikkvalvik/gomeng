package ui

import (
	"cmp"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// Where things stop until the user has chosen something: at every unit of the game, or
	// if it counts in pixels, at the size of many tiles.
	firstStep, firstStep3D = 16, 0.5
)

// snapping is where things stop while the user drags them: at every step, if it is on.
type snapping struct {
	on           *fluidui.Property[bool]
	step, step3D *snapStep
	unit         *fluidui.Property[float64] // of the game, in pixels; what is fixed counts in those
	chosen       bool                       // the step in 2D is what the user wants
	keep         func(dir string, s session.Snapping)
	dir          string     // of the game that it is for
	mu           sync.Mutex // held while using chosen
}

// snapStep is one of the steps, with the text that the user types it as.
type snapStep struct {
	size *fluidui.Property[float64]
	text *fluidui.Property[string]
}

func newSnapping() *snapping {
	step := func() *snapStep { return &snapStep{size: fluidui.NewProperty(1.), text: fluidui.NewProperty("1")} }
	return &snapping{on: fluidui.NewProperty(false), step: step(), step3D: step(), unit: fluidui.NewProperty(1.), chosen: true, keep: func(string, session.Snapping) {}}
}

func (s *snapStep) set(size float64) {
	s.size.Set(size)
	s.text.Set(formatFloat(size))
}

// typed takes over what the user has typed, if that can be a step.
func (s *snapStep) typed() {
	size, err := strconv.ParseFloat(strings.TrimSpace(strings.ReplaceAll(s.text.Get(), ",", ".")), 64)
	if err != nil || !(size > 0) || math.IsInf(size, 0) {
		size = s.size.Get()
	}
	s.set(size)
}

// load takes over what the user has chosen for a game before.
func (s *snapping) load(dir string, chosen session.Snapping) {
	s.dir = dir
	s.on.Set(chosen.On)
	s.step.set(cmp.Or(chosen.Step, firstStep))
	s.step3D.set(cmp.Or(chosen.Step3D, firstStep3D))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chosen = chosen.Step != 0
}

// measure takes over the unit of the game, which comes with its first picture.
func (s *snapping) measure(unit float64) {
	if unit <= 0 {
		return
	}
	s.unit.Set(unit)
	s.mu.Lock()
	first := !s.chosen
	s.chosen = true
	s.mu.Unlock()
	if first && unit != 1 {
		s.step.set(1)
	}
}

func (s *snapping) save() {
	s.keep(s.dir, session.Snapping{On: s.on.Get(), Step: s.step.size.Get(), Step3D: s.step3D.size.Get()})
}

// in returns the step that counts, or 0 if nothing snaps.
func (s *snapping) in(in3D bool) float64 {
	switch {
	case !s.on.Get():
		return 0
	case in3D:
		return s.step3D.size.Get()
	}
	return s.step.size.Get()
}

// pictured shows what the scene looks like, on any goroutine.
func (m *model) pictured(p protocol.Picture) {
	m.snapping.measure(p.Unit)
	m.panel.take(p)
}

// of returns the step for the position of something that is there already: the one of the view
// that it is seen in, and in pixels if it is fixed to the screen.
func (s *snapping) of(at *protocol.Placement) float64 {
	step := s.in(at.Outline != nil)
	if at.Fixed {
		step *= s.unit.Get()
	}
	return step
}

// snapped returns where something goes that the user drags from one place to another. Only the
// numbers that change snap.
func snapped(now, was api.Vec2, step float64) api.Vec2 {
	if step == 0 {
		return now
	}
	return api.Vec2{X: onStep(now.X, was.X, step), Y: onStep(now.Y, was.Y, step)}
}

// onStep rounds a number that has changed.
func onStep(now, was, step float64) float64 {
	if math.Abs(now-was) < 1e-9 {
		return was
	}
	return roundTo(now, step)
}

// snapControls are in the toolbar. The step is that of what the user sees: 2D or 3D.
func snapControls(m *model) []fluidui.Element {
	s := m.snapping
	in3D := fluidui.Computed2(m.has3D, m.ownEye, func(some, own bool) bool { return some && own })
	field := func(id, name string, step *snapStep, shown fluidui.Ref[bool]) fluidui.Element {
		input := fluidui.Input().ID(id).AccessibleName(name).WithTooltip(name).BindValue(step.text).Width(fluidui.Px(52)).Height(fluidui.Px(rowHeight))
		return bind(input, step.text, fluidui.Target[string]{
			Name:  "commit",
			Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
			Read: func(ui *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (string, bool) {
				switch event.Type {
				case fluidui.Commit:
					ui.Blur() // so that the field shows what became of it
				case fluidui.Blur:
					step.typed()
					s.save()
				}
				return "", false
			},
		}).BindVisible(shown)
	}
	return []fluidui.Element{
		fluidui.FlexRow().Grow(1),
		fluidui.Text("Snap").Muted(),
		fluidui.Switch().ID("snap").AccessibleName("Snap to steps").WithTooltip("Places stop at every step").BindChecked(s.on).OnChange(func(bool) { s.save() }),
		field("snap-step", "Step", s.step, fluidui.Computed(in3D, func(in3D bool) bool { return !in3D })),
		field("snap-step-3d", "Step in metres", s.step3D, in3D),
	}
}
