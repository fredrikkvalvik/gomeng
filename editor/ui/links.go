package ui

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// fieldLink says how a field is tied to the template of its entity.
type fieldLink struct {
	template string // empty for a field that has none to follow
	own      bool   // it does not follow it now
	follow   func() // makes it do so
}

// linkRow returns the link of a field of the selected entity. Call it with mu held.
func (m *model) linkRow(state *protocol.EntityState, of scene.OwnField) fieldLink {
	if m.link == nil {
		return fieldLink{}
	}
	var typ scene.ComponentName
	if of.Component != scene.TransformIndex {
		typ = scene.ComponentName(state.Components[of.Component].Type)
	}
	if m.link.Top == state.ID && scene.IsPlace(typ, of.Field) || typ == "Tilemap" && of.Field == "Size" {
		return fieldLink{}
	}
	entity := state.ID
	return fieldLink{
		template: m.link.Template,
		own:      m.link.IsOwn(of.Component, of.Field),
		follow:   func() { m.report(m.session().Follow(entity, of.Component, of.Field)) },
	}
}

// followButton marks a field that has a value of its own, and gives that up.
func followButton(r row, f *field) fluidui.Element {
	return iconButton(r.key+"/follow", "undo-2", "Set here. Click to follow the template "+r.template+" again", func() { f.follow() }).
		AccessibleName("Follow the template for " + r.label).
		BindVisible(f.own).WithTabStop(func() bool { return false })
}

// templateRows says which template the selected entity comes from, and what is wrong with
// that. Call it with mu held.
func (m *model) templateRows(entity api.EntityID) []row {
	if m.link == nil {
		return nil
	}
	key := string(entity) + "/template"
	rows := []row{{kind: templateRow, key: key, label: "Template", template: m.link.Template, entity: m.link.Top}}
	note := func(text string) {
		rows = append(rows, row{kind: noteRow, key: key + "/note", label: text})
	}
	switch {
	case m.link.Problem != "":
		note(m.link.Problem)
	case m.link.Kept > 0:
		note(countOf("Values", m.link.Kept) + " set here no longer fit. See the log")
	}
	return rows
}

func templateElement(m *model, r row) fluidui.Element {
	button := func(id, icon, name string, onClick func()) fluidui.Element {
		return iconButton(r.key+"/"+id, icon, name, onClick).WithTabStop(func() bool { return false })
	}
	return lineOf(r,
		fluidui.Text(r.label).Muted().Width(fluidui.Px(labelWidth)).NoShrink(),
		fluidui.Text(r.template).Truncate().Grow(1),
		button("follow-all", "undo-2", "Reset all: follow the template in everything but the place", func() { m.report(m.session().FollowAll(r.entity)) }),
		button("unlink", "unlink", "Unlink: make ordinary entities of it", func() { m.report(m.session().Unlink(r.entity)) }),
		button("open", "arrow-right", "Open the template", func() { m.visit(session.Place{Scene: templateFile(r.template)}) }),
	)
}

// templateFile returns the name of a template's file, as the session has it.
func templateFile(name string) string { return filepath.Join(scene.TemplateDir, name+".toml") }

// templateName is the reverse of templateFile.
func templateName(file string) string {
	inside, err := filepath.Rel(scene.TemplateDir, file)
	if err != nil {
		inside = file
	}
	return strings.TrimSuffix(filepath.ToSlash(inside), ".toml")
}

// clickTemplate places a template in the middle of the view if it is clicked twice.
func (m *model) clickTemplate(template asset) {
	if !m.clicks.isDouble(templateFile(template.name)) || m.panel.shown.scale == 0 {
		return
	}
	bounds := m.panel.shown.bounds
	m.panel.drop(fileCard{asset: template}, m.panel.shown.toScreen(bounds.X+bounds.W/2, bounds.Y+bounds.H/2))
}

// clicks finds out if something was clicked twice, which a button does not tell. It is for
// the UI thread only.
type clicks struct {
	last string // what was clicked
	at   time.Time
}

func (c *clicks) isDouble(what string) bool {
	const longest = 400 * time.Millisecond
	double := c.last == what && time.Since(c.at) < longest
	c.last, c.at = what, time.Now()
	if double {
		c.last = "" // a third click begins again
	}
	return double
}
