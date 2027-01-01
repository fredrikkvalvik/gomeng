package ui

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

// This file has the dialog that chooses a component for an entity. What there is to choose comes
// from the session, so it also changes while the dialog is open.

// addable is something that an entity can get: a component, a script, or a script that is to be
// made.
type addable struct {
	component api.ComponentName // api.ScriptComponent for the last two
	script    api.ScriptName    // if there is one
	group     string            // see scene.Catalogue.Groups
	comment   string            // what the code says about it
	mark      mark
}

// title is what the user calls it.
func (a addable) title() string {
	switch {
	case a.script.IsSet():
		return string(a.script)
	case a.component == api.ScriptComponent:
		return "New Script…"
	}
	return string(a.component)
}

// purpose returns the first sentence of its comment, which says what it is for.
func (a addable) purpose() string {
	first, _, more := strings.Cut(a.comment, ". ")
	if more {
		first += "."
	}
	return first
}

// addablesOf returns all that an entity can get in a game, group by group.
func addablesOf(v session.View) (all []addable) {
	for _, group := range v.Components.Groups() {
		for _, name := range group.Types {
			if name != api.ScriptComponent {
				all = append(all, addable{component: name, group: group.Name, comment: componentComment(v.Comments, v.Components, nil, name, api.NoScript), mark: componentMark(v.Components, name)})
				continue
			}
			for _, script := range v.Scripts {
				all = append(all, addable{component: name, script: script, group: group.Name, comment: componentComment(v.Comments, v.Components, v.Types.Scripts, name, script), mark: scriptMark})
			}
			all = append(all, addable{component: name, group: group.Name, mark: newScriptMark})
		}
	}
	return all
}

// allGroups is the choice of the filter that leaves nothing out.
const allGroups = "All components"

// inGroup returns what is in a group.
func inGroup(all []addable, group string) []addable {
	return slices.DeleteFunc(slices.Clone(all), func(a addable) bool { return group != allGroups && a.group != group })
}

// groupOptions returns the choices of the filter.
func groupOptions(all []addable) []fluidui.SelectOption {
	options := []fluidui.SelectOption{{Value: allGroups, Label: allGroups}}
	for _, a := range all {
		if options[len(options)-1].Value != a.group {
			options = append(options, fluidui.SelectOption{Value: a.group, Label: a.group})
		}
	}
	return options
}

// addableCard is an addable as the dialog shows it. What a search has found is not below the name
// of its group.
type addableCard struct {
	addable
	found bool
}

func (c addableCard) id() elementID {
	return componentPickerID + "/" + elementID(c.component) + "/" + elementID(c.script)
}

// addableCards returns what has all words of a search in its name, its group or its comment. A
// name with all of them comes first, and then what says so in its first sentence, because that is
// what it is for. Without a search, it returns all.
func addableCards(all []addable, search string) []addableCard {
	words := strings.Fields(strings.ToLower(search))
	var byName, byPurpose, others []addableCard
	for _, a := range all {
		card, named := addableCard{a, len(words) > 0}, a.title()+" "+a.group
		switch {
		case hasWords(a.title(), words):
			byName = append(byName, card)
		case hasWords(named+" "+a.purpose(), words):
			byPurpose = append(byPurpose, card)
		case hasWords(named+" "+a.comment, words):
			others = append(others, card)
		}
	}
	return slices.Concat(byName, byPurpose, others)
}

// highlighted returns the card that the keys have gone to. If they have not, or if it is gone,
// that is the first one that a search has found, or an empty one.
func highlighted(cards []addableCard, id elementID) addableCard {
	if at := indexOfCard(cards, id); at >= 0 {
		return cards[at]
	}
	if len(cards) > 0 && cards[0].found {
		return cards[0]
	}
	return addableCard{}
}

func indexOfCard(cards []addableCard, id elementID) int {
	return slices.IndexFunc(cards, func(c addableCard) bool { return c.id() == id })
}

// componentPicker is the dialog that chooses a component.
type componentPicker struct {
	m      *model
	open   *fluidui.Property[bool]
	opener *fluidui.Property[elementID] // the key of the addRow that has opened it
	search *fluidui.Property[string]
	filter *fluidui.Property[string]    // the group that the user has chosen
	chosen *fluidui.Property[elementID] // the card that the keys have gone to

	group   fluidui.Ref[string]        // the filter, or allGroups if there is no such group now
	shown   fluidui.Ref[[]addableCard] // what there is to choose from
	current fluidui.Ref[addableCard]   // see highlighted
}

const (
	componentPickerID elementID = "component-picker"
	componentSearchID           = componentPickerID + "/search"
)

func newComponentPicker(m *model) *componentPicker {
	p := &componentPicker{
		m: m, open: fluidui.NewProperty(false), opener: fluidui.NewProperty(noElement),
		search: fluidui.NewProperty(""), filter: fluidui.NewProperty(allGroups), chosen: fluidui.NewProperty(noElement),
	}
	p.group = fluidui.Computed2(m.addable, p.filter, func(all []addable, group string) string {
		if len(inGroup(all, group)) == 0 {
			return allGroups
		}
		return group
	})
	p.shown = fluidui.Computed2(fluidui.Computed2(m.addable, p.group, inGroup), p.search, addableCards)
	p.current = fluidui.Computed2(p.shown, p.chosen, highlighted)
	p.search.Watch(func(string) { p.toTop() })
	p.group.Watch(func(string) { p.toTop() })
	m.rows.Watch(func(rows []row) {
		// Without its row, the entity is gone or can no longer get a component.
		if p.open.Get() && !slices.ContainsFunc(rows, func(r row) bool { return r.kind == addRow && r.key == p.opener.Get() }) {
			p.open.Set(false)
		}
	})
	return p
}

// start opens the dialog for the entity with an addRow.
func (p *componentPicker) start(r row) {
	p.opener.Set(r.key)
	p.search.Set("")
	p.filter.Set(allGroups)
	p.toTop()
	p.open.Set(true)
}

// toTop is for when there are other cards: the keys begin again, and the first ones show.
func (p *componentPicker) toTop() {
	p.chosen.Set(noElement)
	if ui := p.m.ui.Load(); ui != nil {
		ui.Post(func() { _ = ui.ScrollTo(string(componentPickerID+areaPart), 0, 0) }) // it fails only before the dialog was open
	}
}

// take ends the dialog with a card.
func (p *componentPicker) take(c addableCard) {
	p.open.Set(false)
	p.m.ui.Load().Post(func() { p.m.addComponent(c.addable) }) // the dialog gives the focus back first
}

// key does what the arrows and Enter mean while the user types in the search.
func (p *componentPicker) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if modifiers != (fluidui.Modifiers{}) {
		return false
	}
	switch key {
	case fluidui.KeyEnter:
		if now := p.current.Get(); now.component.IsSet() {
			p.take(now)
		}
	case fluidui.KeyLeft, fluidui.KeyRight, fluidui.KeyUp, fluidui.KeyDown:
		p.move(key)
	default:
		return false
	}
	return true
}

// move highlights the next card in a direction. If none is highlighted, it begins at the first.
func (p *componentPicker) move(key fluidui.Key) {
	cards := p.shown.Get()
	if len(cards) == 0 {
		return
	}
	to, at := 0, indexOfCard(cards, p.current.Get().id())
	if at >= 0 {
		switch key {
		case fluidui.KeyLeft:
			to = max(at-1, 0)
		case fluidui.KeyRight:
			to = min(at+1, len(cards)-1)
		case fluidui.KeyUp:
			to = p.inNextLine(cards, at, -1)
		case fluidui.KeyDown:
			to = p.inNextLine(cards, at, 1)
		}
	}
	id := cards[to].id()
	p.chosen.Set(id)
	p.m.ui.Load().Reveal(string(id))
}

// inNextLine returns the card that is closest to another in the line below it, or above it if way
// is -1. In the last line, that is the same one.
func (p *componentPicker) inNextLine(cards []addableCard, at int, way float64) int {
	ui := p.m.ui.Load()
	from, _ := ui.Bounds(string(cards[at].id()))
	best, down, aside := at, math.Inf(1), math.Inf(1)
	for i, c := range cards {
		b, _ := ui.Bounds(string(c.id()))
		d, a := way*(b.Y-from.Y), math.Abs(b.X-from.X)
		if d >= 1 && (d < down-1 || d < down+1 && a < aside) {
			best, down, aside = i, d, a
		}
	}
	return best
}

func componentPickerDialog(m *model) fluidui.Element {
	p := m.adding
	search := fluidui.Input().ID(string(componentSearchID)).AccessibleName("Search for a component").Placeholder("Search").BindValue(p.search).
		Grow(1).Basis(fluidui.Px(0))
	search.Widget.OnKey = p.key
	filter := fluidui.NewNativeSelect(fluidui.NativeSelectProps{OnChange: func(group string) {
		p.filter.Set(group)
		m.focusLater(componentSearchID) // for the arrows
	}}).ID(string(componentPickerID + "/group")).AccessibleName("Group of components").
		BindOptions(fluidui.Computed(m.addable, groupOptions)).BindValue(p.group).Height(fluidui.Px(rowHeight)).Width(fluidui.Px(150))
	return fluidui.Dialog(
		fluidui.FlexColumn(
			fluidui.FlexRow(search, filter).Gap(space).Align(fluidui.AlignCenter).Height(fluidui.Px(rowHeight)).NoShrink(),
			cardArea(componentPickerID, p.shown, p.cards),
			fluidui.Text("").ID(string(componentPickerID+"/comment")).BindText(fluidui.Computed(p.current, func(c addableCard) string { return c.purpose() })).
				Muted().Width(fluidui.Percent(100)).Height(fluidui.Px(2*rowHeight)).NoShrink(),
		).Gap(space).Width(fluidui.Percent(100)).Height(fluidui.Px(420)),
		fluidui.FlexRow(
			fluidui.Button("Cancel").ID(string(componentPickerID+"-cancel")).Variant(fluidui.Outline).CloseTarget(string(componentPickerID)),
		).Justify(fluidui.JustifyEnd),
	).ID(string(componentPickerID)).Title("Add component").BindOpen(p.open).Width(fluidui.Px(640))
}

// cards shows each group below its name, or what a search has found.
func (p *componentPicker) cards(cards []addableCard) fluidui.Element {
	if len(cards) == 0 {
		return noCards()
	}
	var parts []fluidui.Element
	for len(cards) > 0 {
		count := len(cards)
		if group := cards[0].group; !cards[0].found {
			if other := slices.IndexFunc(cards, func(c addableCard) bool { return c.group != group }); other >= 0 {
				count = other
			}
			parts = append(parts, fluidui.Text(group).Weight(600).NoShrink())
		}
		line := make([]fluidui.Element, count)
		for i, c := range cards[:count] {
			line[i] = p.card(c)
		}
		parts = append(parts, fluidui.FlexRow(line...).Wrap().Gap(space).Width(fluidui.Percent(100)).NoShrink())
		cards = cards[count:]
	}
	return fluidui.FlexColumn(parts...).AccessibleName("Cards").Gap(space).Width(fluidui.Percent(100))
}

func (p *componentPicker) card(c addableCard) fluidui.Element {
	const icon, picture = 26, 40
	button := describedAs(wideButton(c.id(), c.title(), func() { p.take(c) }), c.comment).
		WithTooltip(cmp.Or(c.comment, c.title())).WithTooltipOptions(commentTips).
		WithTabStop(func() bool { return false }) // the arrows go through them
	var more []fluidui.Element
	if c.found {
		more = append(more, cardText(c.group).Muted())
	}
	image := fluidui.NewIcon(c.mark.icon, fluidui.IconOptions{Color: c.mark.ink}).Size(icon, icon)
	card := cardElement(button, image, picture, strings.TrimPrefix(c.title(), c.group+"."), more...)
	return bind(card, p.current, fluidui.Target[addableCard]{
		Name: "highlighted", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, now addableCard) error {
			fill := fluidui.Solid(color.Transparent)
			if now.id() == c.id() {
				fill = paint(fluidui.ColorSecondary)
			}
			fluidui.Element{Widget: w}.Background(fill)
			return nil
		},
	})
}

// addComponentElement opens the dialog, or is the name of a new script.
func addComponentElement(m *model, r row) fluidui.Element {
	button := fluidui.Button(r.label).ID("add-component").Variant(fluidui.Outline).OnClick(func() { m.adding.start(r) }).
		BindVisible(fluidui.Computed(m.newScript.entity, func(entity api.EntityID) bool { return !entity.IsSet() }))
	return fluidui.FlexRow(button, m.newScript.nameField()).Justify(fluidui.JustifyCenter).Padding(2 * space).NoShrink()
}

// addComponent puts a new component after the others of the selected entity.
func (m *model) addComponent(a addable) {
	m.mu.Lock()
	state := m.state
	m.mu.Unlock()
	if state == nil {
		return
	}
	entity, component := state.ID, scene.ComponentData{Type: a.component}
	if a.component == api.ScriptComponent {
		if !a.script.IsSet() {
			m.newScript.begin(state.ID)
			return
		}
		component = session.ScriptComponent(a.script)
	}
	at := len(state.Components)
	in3D := slices.ContainsFunc(state.Components, func(c protocol.ComponentState) bool { return c.Type == api.Transform3DComponent })
	if scene.NeedsSpace(a.component) && !in3D {
		if m.edit(scene.AddComponent{Entity: entity, Index: at, Component: scene.ComponentData{Type: api.Transform3DComponent}}) != nil {
			return
		}
		at++
	}
	_ = m.edit(scene.AddComponent{Entity: entity, Index: at, Component: component}) // edit shows the error
}
