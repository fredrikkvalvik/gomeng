package ui

import (
	"cmp"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

var (
	snapOn     = settings.New("snapping.on", false, "If places stop at steps", settings.AnyFile)
	snapStep   = settings.New("snapping.step", 16, "The step in 2D. Until somebody chooses one, a game with units has 1.", settings.AnyFile, settings.Between(0.01, 1024))
	snapStep3D = settings.New("snapping.step_3d", 0.5, "The step in 3D", settings.AnyFile)

	// chosenStep is snapStep, but 0 if nobody has chosen: the start depends on the game.
	chosenStep = snapStep.Starting(0)

	snapSettings = settings.List{snapOn, snapStep, snapStep3D}
)

// addSnapping adds the steps to the main window, and the controls for them to the toolbar. The scene
// asks them where things stop.
func addSnapping(m *model) {
	s := newSnapping()
	m.panel.snapping = s
	m.addToBar(toolbarEnd, func() []fluidui.Element { return snapControls(s, m.panel) })
	m.listen(s.projectOpened)
}

// snapping is where things stop while the user drags them: at every step, if it is on.
type snapping struct {
	on           *fluidui.Property[bool]
	step, step3D *typedStep
	unit         *fluidui.Property[float64] // of the game, in pixels; what is fixed counts in those
	chosen       bool                       // the step in 2D is what the user wants
	settings     settings.Settings          // of the game, where the choices are kept
	mu           sync.Mutex                 // held while using chosen
}

// typedStep is one of the steps, with the text that the user types it as.
type typedStep struct {
	of   settings.Setting[float64]
	size *fluidui.Property[float64]
	text *fluidui.Property[string]
}

func newSnapping() *snapping {
	step := func(of settings.Setting[float64]) *typedStep {
		return &typedStep{of: of, size: fluidui.NewProperty(1.), text: fluidui.NewProperty("1")}
	}
	return &snapping{on: fluidui.NewProperty(false), step: step(snapStep), step3D: step(snapStep3D), unit: fluidui.NewProperty(1.), chosen: true}
}

func (s *typedStep) set(size float64) {
	s.size.Set(size)
	s.text.Set(formatFloat(size))
}

// typed takes over what the user has typed, if that can be a step.
func (s *typedStep) typed() {
	size, err := strconv.ParseFloat(strings.TrimSpace(strings.ReplaceAll(s.text.Get(), ",", ".")), 64)
	if err != nil || !s.of.Fits(size) {
		size = s.size.Get()
	}
	s.set(size)
}

func (s *snapping) projectOpened(e ProjectOpened) error {
	s.load(e.Settings)
	return nil
}

// load takes over what the user has chosen for a game before. Without a choice, the step in 2D
// is the unit of the game, see measure, or if it counts in pixels, the start value.
func (s *snapping) load(from settings.Settings) {
	step := chosenStep.Get(from)
	s.settings = from
	s.on.Set(snapOn.Get(from))
	s.step.set(cmp.Or(step, snapStep.Start()))
	s.step3D.set(snapStep3D.Get(from))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chosen = step != 0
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
	s.settings.Keep(snapOn.To(s.on.Get()), chosenStep.To(s.step.size.Get()), snapStep3D.To(s.step3D.size.Get()))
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

const snapID elementID = "snap"

// snapControls are in the toolbar. The step is that of what the user sees in the scene: 2D or 3D.
func snapControls(s *snapping, p *scenePanel) []fluidui.Element {
	in3D := fluidui.Computed2(p.has3D, p.ownEye, func(some, own bool) bool { return some && own })
	field := func(id elementID, name string, step *typedStep, shown fluidui.Ref[bool]) fluidui.Element {
		input := fluidui.Input().ID(string(id)).AccessibleName(name).WithTooltip(name).WithTooltipOptions(tips).BindValue(step.text).Width(fluidui.Px(52)).Height(fluidui.Px(rowHeight))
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
		fluidui.Text("Snap").Muted(),
		fluidui.Switch().ID(string(snapID)).AccessibleName("Snap to steps").WithTooltip("Places stop at every step").WithTooltipOptions(tips).BindChecked(s.on).OnChange(func(bool) { s.save() }),
		field(snapID+"-step", "Step", s.step, fluidui.Computed(in3D, func(in3D bool) bool { return !in3D })),
		field(snapID+"-step-3d", "Step in metres", s.step3D, in3D),
	}
}
