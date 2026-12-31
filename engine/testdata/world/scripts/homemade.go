package scripts

import (
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/input"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

// Switch is a button made without a Button or an Area: it asks what is under the
// mouse.
type Switch struct {
	Presses int
	Held    bool
}

func (s *Switch) ScriptName() string { return "Switch" }

func (s *Switch) Handlers() []script.Handler { return []script.Handler{script.On(s.Hold)} }

func (s *Switch) Hold(ctx script.Context, pressed script.KeyPressed) {
	s.Held = pressed.Key == script.MouseLeft && isOnTop(ctx)
}

func (s *Switch) Update(ctx script.Context, dt float64) {
	over := isOnTop(ctx)
	if s.Held && !input.KeyHeld(ctx, script.MouseLeft) {
		s.Held = false
		if over {
			s.Presses++
		}
	}
	panel, _ := script.Get[script.Panel](ctx)
	panel.Color = "#000000"
	if over {
		panel.Color = "#ffffff"
	}
	script.Set(ctx, panel)
}

func isOnTop(ctx script.Context) bool {
	mouse := input.Pointer(ctx)
	there := view.At(ctx, mouse.Position)
	return mouse.Inside && len(there) > 0 && there[0].Ref() == ctx.Ref()
}

// Line places its children beside each other, without a Stack.
type Line struct{ Gap float64 }

func (l *Line) ScriptName() string { return "Line" }

func (l *Line) Update(ctx script.Context, dt float64) {
	x := 0.
	for _, child := range ctx.Children() {
		first, last := child.Covers()
		at := child.Position()
		child.SetPosition(script.Vec2{X: at.X + x - first.X, Y: at.Y - first.Y})
		x += last.X - first.X + l.Gap
	}
}

// Looker writes down what it can know about the mouse, and changes components.
type Looker struct {
	Mouse    script.Vec2
	Inside   bool
	Over     script.EntityRef `optional:"true"`
	There    []script.EntityRef
	Scrolled float64
	Keys     []string
	Above    script.EntityRef `optional:"true"` // the parent

	Zoom  float64         // for the Camera on the same entity; 0 to leave it
	Color script.HexColor // for the Text; empty to leave it
	Side  script.Side     // for the Anchor; empty to leave it
}

func (l *Looker) ScriptName() string { return "Looker" }

func (l *Looker) Handlers() []script.Handler {
	return []script.Handler{script.On(l.Scroll), script.On(l.Type)}
}

func (l *Looker) Scroll(ctx script.Context, scrolled script.Scrolled) { l.Scrolled += scrolled.Move.Y }

func (l *Looker) Type(ctx script.Context, pressed script.KeyPressed) {
	l.Keys = append(l.Keys, string(pressed.Key))
}

func (l *Looker) Update(ctx script.Context, dt float64) {
	mouse := input.Pointer(ctx)
	l.Mouse, l.Inside, l.Over = mouse.Position, mouse.Inside, mouse.Over
	l.There = nil
	for _, e := range view.At(ctx, mouse.Position) {
		l.There = append(l.There, e.Ref())
	}
	if parent, ok := ctx.Parent(); ok {
		l.Above = parent.Ref()
	}
	if camera, ok := script.Get[script.Camera](ctx); ok && l.Zoom != 0 {
		camera.Zoom = l.Zoom
		script.Set(ctx, camera)
	}
	if text, ok := script.Get[script.Text](ctx); ok && l.Color != "" {
		text.Color = l.Color
		script.Set(ctx, text)
	}
	if anchor, ok := script.Get[script.Anchor](ctx); ok && l.Side != "" {
		anchor.Side = l.Side
		script.Set(ctx, anchor)
	}
}
