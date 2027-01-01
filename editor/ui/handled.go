package ui

import (
	"slices"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file keeps which component of the selected entity has its gizmos: only one at a time,
// because two in one place would be in each other's way.

// handled is that component. For a new selection it is the transform, and for an entity in the
// 3D world that stands for its Transform3D.
type handled struct {
	entity    api.EntityID
	component int // its index, or scene.TransformIndex
	kind      componentKind
}

// componentKind is what a component is, so that it is found again after others came or went.
type componentKind struct {
	component api.ComponentName
	script    api.ScriptName
}

func componentKindOf(c protocol.ComponentState) componentKind { return componentKind{c.Type, c.Script} }

// in returns the same component in a newer state of the entity, or the transform if it is gone.
func (h handled) in(state *protocol.EntityState) handled {
	is := func(c protocol.ComponentState) bool { return componentKindOf(c) == h.kind }
	switch {
	case h.entity != state.ID || h.component == scene.TransformIndex:
	case h.component < len(state.Components) && is(state.Components[h.component]):
		return h
	default:
		if at := slices.IndexFunc(state.Components, is); at >= 0 {
			h.component = at
			return h
		}
	}
	return handled{entity: state.ID, component: scene.TransformIndex}
}

// followHandled finds the component again in a new state. Call it with the workbench's mu held.
func (p *scenePanel) followHandled() {
	state := p.m.state
	if state == nil {
		return // it can come back, as after a change to the scripts
	}
	p.handled = p.handled.in(state)
	header := p.handled.component
	if at := transform3DOf(state); at >= 0 && header == scene.TransformIndex {
		header = at
	}
	p.handledHeader.Set(headerKey(state.ID, header))
}

// headerKey is the key of the row that a component begins with, and what those of its fields
// begin with.
func headerKey(entity api.EntityID, component int) elementID {
	return elementID(entity) + "/" + elementID(strconv.Itoa(component))
}

// handle gives the gizmos to a component of the selected entity. It returns false if that had
// them already.
func (p *scenePanel) handle(component int) bool {
	p.m.mu.Lock()
	defer p.m.mu.Unlock()
	state := p.m.state
	if state == nil || component >= len(state.Components) {
		return false
	}
	now := handled{entity: state.ID, component: scene.TransformIndex}
	if component != scene.TransformIndex && component != transform3DOf(state) {
		now.component = component
		now.kind = componentKindOf(state.Components[component])
	}
	if now == p.handled {
		return false
	}
	p.handled = now
	p.followHandled()
	p.stale = true
	return true
}

// handleTransform gives the gizmos back to the transform. It returns false if that has them.
func (p *scenePanel) handleTransform() bool { return p.handle(scene.TransformIndex) }

// handleFocused gives the gizmos to the component with the field that the user has gone to.
func (p *scenePanel) handleFocused(id elementID) {
	header := row{}
	for _, r := range p.m.rows.Get() {
		switch {
		case r.kind == headerRow:
			header = r
		case header.entity.IsSet() && (id == r.key || id.isIn(r.key+"/")):
			p.handle(header.component)
			return
		}
	}
}

// tinted marks a header while it is the one of what has the gizmos: a component, or a section of
// a tool.
func tinted[K comparable](header fluidui.Element, handled fluidui.Ref[K], own K) fluidui.Element {
	return looks(header, handled, fluidui.Target[K]{
		Name: "handled", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, now K) error {
			fill := paint(fluidui.ColorSecondary)
			if now == own {
				fill = fluidui.Solid(handledFill)
			}
			fluidui.Element{Widget: w}.Background(fill)
			return nil
		},
	})
}
