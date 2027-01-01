package ui

import (
	"maps"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// This file keeps which section of a tool has its gizmos. A section is a group of the tool, and
// what is drawn in it has an ID that begins with that of the group. It works like the component
// that is handled, see handled.go, but at first no section is selected, and then all of them have
// their gizmos.

func newToolbox(name toolName, stays bool) *toolbox {
	return &toolbox{name: name, stays: stays, section: fluidui.NewProperty(api.NoControl)}
}

// sections are those of a tool.
type sections struct {
	selected api.ControlID
	others   []api.ControlID // without those that the selected one is inside of; none if that is gone
}

// sections returns those that there are now. Call it with the mu of the workbench held.
func (b *toolbox) sections() sections {
	s, there := sections{selected: b.section.Get()}, false
	for _, c := range b.look.Controls {
		switch {
		case c.Kind != api.ToolGroup:
		case c.ID == s.selected:
			there = true
		case !s.selected.IsIn(c.ID):
			s.others = append(s.others, c.ID)
		}
	}
	if !there {
		s.others = nil
	}
	return s
}

// isFaint says if a mark only shows where it is: one in another section than the selected one.
func (s sections) isFaint(id api.ControlID) bool {
	return !id.IsIn(s.selected) && slices.ContainsFunc(s.others, id.IsIn)
}

// selectSection gives the gizmos to a section of an open tool, or to all of them for
// NoControl. It returns false if that was so already.
func (m *workbench) selectSection(tool toolName, id api.ControlID) bool {
	m.mu.Lock()
	box := m.tools.named(tool)
	if box == nil || box.section.Get() == id {
		m.mu.Unlock()
		return false
	}
	box.section.Set(id)
	// What cannot be seen well is not selected either, or a key could delete it.
	now := box.sections()
	box.selected = slices.DeleteFunc(slices.Clone(box.selected), func(name api.MarkName) bool {
		return slices.ContainsFunc(box.look.Marks, func(m api.ToolMark) bool { return m.Name == name && now.isFaint(m.ID) })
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
		left = m.selectSection(box.name, api.NoControl) || left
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
func (m *workbench) sectionOfFocus(id elementID) {
	in := row{}
	for _, r := range m.sectionRows() {
		if id.isIn(r.key + "/") {
			in = r // the last one is the innermost
		}
	}
	if in.kind == sectionRow {
		m.selectSection(in.tool, in.control)
	}
}

// foldName says which headers fold together: those of one section of a tool, or else those with
// the same label, such as of one component in all entities.
type foldName struct {
	tool    toolName
	section api.ControlID
	label   string
}

// folds says if a row is a header, which folds what is below it.
func (r row) folds() bool { return r.kind == headerRow || r.kind == sectionRow }

// foldName is for a row that is a header.
func (r row) foldName() foldName {
	if r.kind == sectionRow {
		return foldName{tool: r.tool, section: r.control}
	}
	return foldName{label: r.label}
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
