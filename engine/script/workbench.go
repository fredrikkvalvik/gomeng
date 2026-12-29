package script

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Workbench describes a window of the editor for one entry of a type of data: a surface in
// the middle, modes for working on that, panels around it, and actions in the menu bar. See
// RegisterWorkbench.
type Workbench[T any] struct {
	surface func(p Preview, entry Ref[T])
	modes   []benchPart[T]
	panels  []benchPart[T]
	actions []benchPart[T]
	inMenu  []api.ActionType // the same actions
}

// Shortcut is what the user presses for an action, together with Command on macOS or Ctrl on
// other systems.
type Shortcut = api.Shortcut

// benchPart is a mode, a panel or an action.
type benchPart[T any] struct {
	name string
	show func(t *Tool, v *T)
}

// Surface says what is in the middle. show is like the one of RegisterPreview. Without a
// surface, that is the preview that the type has.
func (w *Workbench[T]) Surface(show func(p Preview, entry Ref[T])) { w.surface = show }

// Panel adds a panel. show is like the one of RegisterTool, and v is the same for all panels.
// The first panel starts at the left, the next ones at the right and at the bottom. Those
// after that wait in the menu of these places, where the user can choose another panel.
func (w *Workbench[T]) Panel(name string, show func(t *Tool, v *T)) {
	w.panels = append(w.panels, newPart("panels", w.panels, name, show))
}

// Mode adds something that the pointer can be for on the surface, such as moving things or
// drawing new ones. The user chooses one at a time, and the first is in use at the start. use
// is like the show of a Panel, but only the one of the mode in use runs, before the panels. Its
// handles and lines are on the surface, and its controls in a corner of that.
func (w *Workbench[T]) Mode(name string, use func(t *Tool, v *T)) {
	w.modes = append(w.modes, newPart("modes", w.modes, name, use))
}

// Action adds something that the user can do in every mode, from the menu bar or with a shortcut.
// do is like the show of a Panel, but runs only then, before the mode and the panels, and nobody
// sees the controls that it shows. An action named Delete also gets the keys Delete and Backspace
// on the surface. An empty Shortcut means none. If the editor needs the same one, the action
// goes without.
func (w *Workbench[T]) Action(name string, shortcut Shortcut, do func(t *Tool, v *T)) {
	shortcut.Key = strings.ToUpper(shortcut.Key)
	key := shortcut.Key
	if key != "" && (len(key) != 1 || !strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", key)) {
		panic(fmt.Sprintf("script: the shortcut of the action %s is %q, which is not one letter or digit", name, key))
	}
	for _, other := range w.inMenu {
		if key != "" && other.Shortcut == shortcut {
			panic(fmt.Sprintf("script: the actions %s and %s have the same shortcut", other.Name, name))
		}
	}
	w.actions = append(w.actions, newPart("actions", w.actions, name, do))
	w.inMenu = append(w.inMenu, api.ActionType{Name: name, Shortcut: shortcut})
}

func newPart[T any](kind string, others []benchPart[T], name string, show func(t *Tool, v *T)) benchPart[T] {
	for _, other := range others {
		if other.name == name {
			panic(fmt.Sprintf("script: two %s of a workbench are named %s", kind, name))
		}
	}
	return benchPart[T]{name, show}
}

// workbenchType is a workbench for one type. Its tool runs the mode and all panels in one call,
// so that they always agree.
type workbenchType struct {
	toolType
	modes   []string
	panels  []string
	actions []api.ActionType
	surface func(p Preview, key string) // nil if it has none
}

var workbenches = map[reflect.Type]workbenchType{}

// RegisterWorkbench lets the editor open the entries of a type of data in a window that is
// made for them. describe says what is in it, and is called once. Call it from init, at most
// once per type. The user can also have all fields of the entry in a panel of that window,
// the files of the game, and the log.
func RegisterWorkbench[T any](name string, describe func(w *Workbench[T])) {
	typ := typeOf[T]()
	if typ.Kind() != reflect.Struct {
		panic(fmt.Sprintf("script: the workbench %s is for %s, which is not a struct", name, typ))
	}
	if other, taken := workbenches[typ]; taken {
		panic(fmt.Sprintf("script: two workbenches are for %s: %s and %s", fullName(typ), other.Name, name))
	}
	w := &Workbench[T]{}
	describe(w)
	var b workbenchType
	b = workbenchType{toolType: toolType{
		ToolType: api.ToolType{ID: fullName(typ) + "/workbench/" + name, Name: name},
		typ:      typ,
		fresh:    func() any { return new(T) },
		run: func(t *Tool, v any) {
			for _, a := range w.actions {
				if _, now := t.did(api.ToolAction, a.name); now {
					t.showPart("", "action:"+a.name+"/", func() { t.heard = true; a.show(t, v.(*T)) })
				}
			}
			for i, m := range w.modes {
				if m.name == t.call.Mode || i == 0 && !slices.Contains(b.modes, t.call.Mode) {
					t.showPart("", "mode:"+m.name+"/", func() { m.show(t, v.(*T)) })
				}
			}
			for _, p := range w.panels {
				t.showPart(p.name, p.name+"/", func() { p.show(t, v.(*T)) })
			}
		},
	}}
	b.actions = w.inMenu
	for _, m := range w.modes {
		b.modes = append(b.modes, m.name)
	}
	for _, p := range w.panels {
		b.panels = append(b.panels, p.name)
	}
	if show := w.surface; show != nil {
		b.surface = func(p Preview, key string) { show(p, Ref[T](key)) }
	}
	workbenches[typ] = b
}

// workbenchOf describes the workbench of a type, or returns nil if it has none.
func workbenchOf(typ reflect.Type) *api.WorkbenchType {
	b, ok := workbenches[typ]
	if !ok {
		return nil
	}
	return &api.WorkbenchType{ToolType: b.ToolType, Modes: b.modes, Panels: b.panels, Actions: b.actions, Surface: b.surface != nil}
}

// showPart shows one part of a workbench, whose IDs begin with group. Its controls are for a
// panel, or for the surface if that is empty. If it fails, the others go on.
func (t *Tool) showPart(panel, group string, show func()) {
	t.panel, t.part, t.group, t.heard = panel, group, group, false
	defer func() {
		if problem := recover(); problem != nil {
			t.controls = append(t.controls, api.ToolControl{Kind: api.ToolProblem, Label: fmt.Sprint(problem), Panel: panel})
			if t.call.Act.Kind != 0 && (t.heard || strings.HasPrefix(t.call.Act.ID, group)) {
				t.failed = true
			}
		}
		t.panel, t.part, t.group = "", "", ""
	}()
	show()
}
