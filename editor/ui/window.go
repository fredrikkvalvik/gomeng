// Package ui is the editor's window. It is the only package that knows
// FluidUI, and it holds no more than what is on screen: the state is in
// session.
package ui

import (
	"sync"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/window"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// Run opens the editor on the game in dir. On macOS it does not return.
func Run(dir string) error {
	m := newModel()
	s := session.Start(dir, m.show)
	m.connect(s)
	app := application.New(application.Options{
		Name:       "Gomeng",
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		OnShutdown: s.Close,
	})
	app.Window.NewFluidUIWindow(application.FluidUIWindowOptions{
		Title: "Gomeng", Width: 760, Height: 520, MinWidth: 480, MinHeight: 320,
		Content: window.Content(func() fluidui.Element { return content(m) }),
	})
	return app.Run()
}

func content(m *model) fluidui.Element {
	toolbar := fluidui.FlexRow(
		fluidui.Button("Play").ID("play").BindText(m.playLabel).BindEnabled(m.running).OnClick(m.togglePlaying),
		fluidui.Button("Stop").ID("stop").Variant(fluidui.Outline).BindEnabled(m.running).OnClick(m.stop),
		fluidui.Button("Run").ID("run").BindVisible(m.stopped).OnClick(m.run),
		fluidui.Text("").ID("status").BindText(m.status).Muted(),
	).Gap(12).NoShrink()
	problem := fluidui.Text("").ID("problem").BindText(m.problem).BindVisible(m.hasProblem).Tone(fluidui.ToneDestructive).NoShrink()
	panes := fluidui.NewResizable(fluidui.ResizableProps{Options: fluidui.ResizableOptions{
		WithHandle: true,
		Panels:     map[string]fluidui.ResizablePanelOptions{"entities": {Size: 35, MinSize: 20, MaxSize: 60}},
	}},
		fluidui.FlexColumn(tree(m)).ID("entities").Padding(8),
		fluidui.FlexColumn(inspector(m)).ID("details").Padding(8),
	).ID("panes").Grow(1)
	return fluidui.FlexColumn(toolbar, problem, panes).Gap(8).Padding(12).Fill()
}

func tree(m *model) fluidui.Element {
	var view *fluidui.TreeView
	element := fluidui.NewTreeView(fluidui.TreeViewOptions{}).ID("tree").Into(&view).BindValue(m.selected).Grow(1)
	return bind(element, m.entities, fluidui.Target[[]session.Entity]{
		Name: "entities", OneWay: true,
		Apply: func(_ *fluidui.UI, _ *fluidui.Widget, entities []session.Entity) error {
			nodes := make([]fluidui.TreeNode, 0, len(entities))
			var parents []string
			for _, e := range entities {
				nodes = append(nodes, fluidui.TreeNode{ID: e.ID, Parent: e.Parent, Text: e.Name})
				if e.Parent != "" {
					parents = append(parents, e.Parent)
				}
			}
			return view.SetTree(nodes, parents)
		},
	})
}

func inspector(m *model) fluidui.Element {
	return fluidui.List(m.rows, func(r row) fluidui.Element {
		if r.kind == headerRow {
			return fluidui.Text(r.label).Weight(600)
		}
		f := m.field(r.key)
		line := []fluidui.Element{fluidui.Text(r.label).Muted().Width(fluidui.Px(110)).NoShrink()}
		switch r.kind {
		case boolRow:
			line = append(line, fluidui.Switch().ID("on").BindChecked(f.on).OnChange(f.commitBool))
		case readOnlyRow:
			line = append(line, fluidui.Text("").ID("value").BindText(f.inputs[0].text).Truncate().Grow(1))
		default:
			for i, id := range []string{"first", "second"}[:len(f.inputs)] {
				line = append(line, textField(id, f, i))
			}
		}
		return fluidui.FlexRow(line...).Gap(8)
	}).Key(func(r row) string { return r.key }).ID("inspector").Grow(1)
}

// textField edits input i of a field. An edit counts when the user presses
// Enter or leaves the field.
func textField(id string, f *field, i int) fluidui.Element {
	in := f.inputs[i]
	element := fluidui.Input().ID(id).BindValue(in.text).Grow(1)
	return bind(element, in.text, fluidui.Target[string]{
		Name:  "commit",
		Apply: func(*fluidui.UI, *fluidui.Widget, string) error { return nil }, // BindValue shows it
		Read: func(ui *fluidui.UI, _ *fluidui.Widget, event fluidui.Event) (string, bool) {
			switch event.Type {
			case fluidui.Focus:
				f.begin(i)
			case fluidui.Commit:
				ui.Blur() // so that the field shows what became of the edit
			case fluidui.Blur:
				f.end(i)
			}
			return "", false
		},
	})
}

// bind connects an element to a value in a way FluidUI has no method for. The
// element must be on screen first, so it happens before the first layout.
func bind[T any](e fluidui.Element, r fluidui.Ref[T], target fluidui.Target[T]) fluidui.Element {
	var once sync.Once
	return e.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		once.Do(func() {
			id := w.ID
			ui.Post(func() {
				// It fails only if the element is gone already.
				_, _ = fluidui.Bind(ui, id, r, target)
			})
		})
	})
}
