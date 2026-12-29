package script

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Workbench describes a window of the editor for one entry of a type of data: a surface in
// the middle, and panels around it. See RegisterWorkbench.
type Workbench[T any] struct {
	surface func(p Preview, entry Ref[T])
	panels  []benchPanel[T]
}

type benchPanel[T any] struct {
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
	for _, other := range w.panels {
		if other.name == name {
			panic(fmt.Sprintf("script: two panels of a workbench are named %s", name))
		}
	}
	w.panels = append(w.panels, benchPanel[T]{name, show})
}

// workbenchType is a workbench for one type. Its tool runs all panels in one call, so that
// they always agree.
type workbenchType struct {
	toolType
	panels  []string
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
	b := workbenchType{toolType: toolType{
		ToolType: api.ToolType{ID: fullName(typ) + "/workbench/" + name, Name: name},
		typ:      typ,
		fresh:    func() any { return new(T) },
		run: func(t *Tool, v any) {
			for _, p := range w.panels {
				t.showPanel(p.name, func() { p.show(t, v.(*T)) })
			}
		},
	}}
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
	return &api.WorkbenchType{ToolType: b.ToolType, Panels: b.panels, Surface: b.surface != nil}
}

// showPanel shows one panel of a workbench. If that fails, the others go on.
func (t *Tool) showPanel(name string, show func()) {
	t.panel, t.group = name, name+"/"
	defer func() {
		if problem := recover(); problem != nil {
			t.controls = append(t.controls, api.ToolControl{Kind: api.ToolProblem, Label: fmt.Sprint(problem), Panel: name})
			if t.call.Act.Kind != 0 && strings.HasPrefix(t.call.Act.ID, t.panel+"/") {
				t.failed = true
			}
		}
		t.panel, t.group = "", ""
	}()
	show()
}
