package ui

import (
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
	"github.com/fredrikkvalvik/gomeng/engine/paths"
)

const (
	backID    elementID = "back"
	forwardID elementID = "forward"
)

// trail is where the user has been. It is for the UI thread only.
type trail struct {
	past, future []session.Place // the closest one is last
	// chosen is where the user was in each scene, template and table when they left it.
	chosen map[session.Place]session.Place

	canGoBack, canGoForward *fluidui.Property[bool]
}

func newTrail() *trail {
	return &trail{chosen: map[session.Place]session.Place{}, canGoBack: fluidui.NewProperty(false), canGoForward: fluidui.NewProperty(false)}
}

func (t *trail) update() {
	t.canGoBack.Set(len(t.past) > 0)
	t.canGoForward.Set(len(t.future) > 0)
}

func (t *trail) projectOpened(ProjectOpened) error {
	t.past, t.future = nil, nil
	clear(t.chosen)
	t.update()
	return nil
}

// documentOf returns the scene, template or table that a place is in.
func documentOf(at session.Place) session.Place {
	return session.Place{Scene: at.Scene, Table: at.Table}
}

// here is the place that the user is at: what was clicked last.
func (m *model) here() session.Place {
	if m.hasTable.Get() {
		return session.Place{Table: m.table.Get(), Key: m.entry.Get()}
	}
	return session.Place{Scene: m.sceneFile.Get(), Entity: m.selected.Get()}
}

// goAndRemember goes to a place, and remembers where the user was.
func (m *model) goAndRemember(to session.Place) {
	from := m.here()
	if m.goTo(to) {
		m.cameFrom(from)
	}
}

// cameFrom remembers a place that the user has left.
func (m *model) cameFrom(from session.Place) {
	if from == m.here() {
		return
	}
	m.trail.past, m.trail.future = append(m.trail.past, from), nil
	m.trail.update()
}

func (m *model) goBack()    { m.retrace(&m.trail.past, &m.trail.future) }
func (m *model) goForward() { m.retrace(&m.trail.future, &m.trail.past) }

// retrace goes to the last place in from that is still there.
func (m *model) retrace(from, to *[]session.Place) {
	defer m.trail.update()
	for len(*from) > 0 {
		last := len(*from) - 1
		at, here := (*from)[last], m.here()
		if m.isThere(at) && at != here {
			if m.goTo(at) {
				*from, *to = (*from)[:last], append(*to, here)
			}
			return
		}
		*from = (*from)[:last]
	}
}

func (m *model) isThere(at session.Place) bool {
	if at.Table.IsSet() {
		return m.tableNamed(at.Table).Name.IsSet()
	}
	return at.Scene == m.sceneFile.Get() || slices.Contains(m.scenes.Get(), at.Scene) || slices.Contains(m.templates.Get(), at.Scene)
}

// goTo shows a place, and the inside of a scene: what an edit was about, or what something
// refers to. It returns false if that cannot be done now, and the window says why.
func (m *model) goTo(at session.Place) bool {
	if !m.bring(at) {
		return false
	}
	if !at.Table.IsSet() {
		m.outside.Set(false)
	}
	return true
}

// bring puts a place in the middle. Without an entity or key, it is what was selected there
// the last time. It returns false as goTo does.
func (m *model) bring(at session.Place) bool {
	from := m.here()
	if at.Table.IsSet() {
		if !at.Key.IsSet() {
			at.Key = m.trail.chosen[documentOf(at)].Key
		}
		if at.Key.IsSet() {
			m.openEntry(at.DataID)
		} else {
			m.openTable(at.Table)
		}
	} else {
		if at.Scene.IsSet() && at.Scene != m.sceneFile.Get() {
			if !m.openScene(at.Scene) {
				return false
			}
			m.trail.chosen[session.Place{Scene: from.Scene}] = from
			if last := m.trail.chosen[documentOf(at)].Entity; !at.Entity.IsSet() && m.entityIndex(last) >= 0 {
				at.Entity = last
			}
			m.selected.Set(at.Entity)
		} else if at.Entity.IsSet() {
			m.selected.Set(at.Entity)
		}
		m.closeTable()
	}
	if documentOf(from) != documentOf(m.here()) {
		m.trail.chosen[documentOf(from)] = from
	}
	return true
}

// pathBar is above the middle. It says what is open there.
func pathBar(m *model) fluidui.Element {
	name := fluidui.Computed2(m.middle, m.sceneFile, func(table api.TableName, file paths.InGame) string {
		if table.IsSet() {
			return string(table)
		}
		return string(filekind.NameOf(file))
	})
	unsaved := fluidui.Computed2(fluidui.Computed2(m.middle, m.sceneFile, inMiddle), m.unsavedScenes, func(at session.Place, unsaved []paths.InGame) bool {
		return !at.Table.IsSet() && slices.Contains(unsaved, at.Scene)
	})
	above := fluidui.Computed2(fluidui.Computed2(m.middle, m.sceneFile, inMiddle), m.project, func(at session.Place, p contents) string {
		var names strings.Builder
		for _, name := range p.above(at.Scene) {
			names.WriteString(name + " / ")
		}
		return strings.TrimSpace(names.String())
	})
	icon := fluidui.NewCustom(func(r *fluidui.Renderer, bounds fluidui.Rect) {
		m.markOf(inMiddle(m.middle.Get(), m.sceneFile.Get())).paint(r, bounds)
	}).Size(markSize, markSize).NoShrink()
	parts := []fluidui.Element{
		iconButton(backID, lucide.ArrowLeft, "Back", m.goBack).BindEnabled(m.trail.canGoBack),
		iconButton(forwardID, lucide.ArrowRight, "Forward", m.goForward).BindEnabled(m.trail.canGoForward),
		fluidui.Button("").ID("path/project").BindText(m.projectName).Variant(fluidui.Ghost).Height(fluidui.Px(rowHeight)).OnClick(m.showProject),
		fluidui.Text("/").Muted(),
		fluidui.Text("").ID("path/above").BindText(above).Muted().Truncate().BindVisible(fluidui.Computed(above, func(names string) bool { return names != "" })),
		icon,
		fluidui.Text("").ID("path/name").BindText(name).Weight(600).NoShrink(),
		fluidui.Text("•").ID("path/unsaved").BindVisible(unsaved),
		fluidui.FlexRow().Grow(1),
		fluidui.FlexRow(m.data.controls(tableButtonsID)...).Gap(space).Align(fluidui.AlignCenter).BindVisible(m.tableInMiddle),
	}
	return fluidui.FlexColumn(
		fluidui.FlexRow(parts...).Gap(space).Padding(space).Align(fluidui.AlignCenter).NoShrink(),
		line(),
	).ID("path").NoShrink().Width(fluidui.Percent(100)).BindVisible(m.hasScene)
}

// inMiddle returns what is open, from the table in the middle and the scene.
func inMiddle(table api.TableName, file paths.InGame) session.Place {
	if table.IsSet() {
		return session.Place{Table: table}
	}
	return session.Place{Scene: file}
}
