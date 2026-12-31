package ui

import (
	"maps"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file keeps which section of a tool has its gizmos. A section is a group of the tool, and
// what is drawn in it has an ID that begins with that of the group. It works like the component
// that is handled, see handled.go, but at first no section is selected, and then all of them have
// their gizmos.

func newToolbox(name string, stays bool) *toolbox {
	return &toolbox{name: name, stays: stays, section: fluidui.NewProperty("")}
}

// isIn says if a control or a mark is in a group.
func isIn(id, group string) bool { return strings.HasPrefix(id, group+"/") }

// faints returns a function that says which marks only show where they are: those in a section that
// is not the selected one. Call it with the mu of the workbench held.
func (b *toolbox) faints() func(id string) bool {
	now := b.section.Get()
	var others []string
	there := false
	for _, c := range b.look.Controls {
		switch {
		case c.Kind != api.ToolGroup:
		case c.ID == now:
			there = true
		case !isIn(now, c.ID): // or else the selected one is inside of it
			others = append(others, c.ID)
		}
	}
	return func(id string) bool {
		return there && !isIn(id, now) && slices.ContainsFunc(others, func(group string) bool { return isIn(id, group) })
	}
}

// selectSection gives the gizmos to a section of an open tool, or to all of them if it is empty.
// It returns false if that was so already.
func (m *workbench) selectSection(tool, id string) bool {
	m.mu.Lock()
	box := m.tools.named(tool)
	if box == nil || box.section.Get() == id {
		m.mu.Unlock()
		return false
	}
	box.section.Set(id)
	// What cannot be seen well is not selected either, or a key could delete it.
	faint := box.faints()
	box.selected = slices.DeleteFunc(slices.Clone(box.selected), func(name string) bool {
		return slices.ContainsFunc(box.look.Marks, func(m api.ToolMark) bool { return m.Name == name && faint(m.ID) })
	})
	m.tools.looks++
	m.mu.Unlock()
	m.shownEntry.stale = true
	m.refresh()
	return true
}

// leaveSections gives all sections their gizmos back. It returns false if they had them.
func (m *workbench) leaveSections() (left bool) {
	m.mu.Lock()
	open := slices.Clone(m.tools.open)
	m.mu.Unlock()
	for _, box := range open {
		left = m.selectSection(box.name, "") || left
	}
	return left
}

// sectionRows returns the headers of the sections that show now.
func (m *workbench) sectionRows() (headers []row) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, rows := range append(slices.Collect(maps.Values(m.own)), m.rows) {
		for _, r := range rows.Get() {
			if r.kind == sectionRow {
				headers = append(headers, r)
			}
		}
	}
	return headers
}

// sectionOfFocus selects the section with the control that the user has gone to.
func (m *workbench) sectionOfFocus(id string) {
	in := row{}
	for _, r := range m.sectionRows() {
		if isIn(id, r.key) {
			in = r // the last one is the innermost
		}
	}
	if in.kind == sectionRow {
		m.selectSection(in.tool, in.control)
	}
}

// canLeaveSections says if Escape is for the sections: with the focus nowhere, or on one of their
// headers. On a surface, what the user does there ends first.
func (m *workbench) canLeaveSections(focused string) bool {
	return focused == "" || slices.ContainsFunc(m.sectionRows(), func(r row) bool { return r.key == focused })
}

// foldName is what the header of a row is called in workbench.folded.
func (r row) foldName() string {
	if r.kind == sectionRow {
		return r.tool + "/" + r.control
	}
	return r.label
}

// sectionElement is the header of a section.
func sectionElement(m *workbench, r row) fluidui.Element {
	header := headerElement(m, r)
	if r.inside {
		header = header.Padding(0, space, 0, space+insideBlock)
	}
	m.mu.Lock()
	box := m.tools.named(r.tool)
	m.mu.Unlock()
	if box == nil {
		return header
	}
	return tinted(header, box.section, r.control)
}
