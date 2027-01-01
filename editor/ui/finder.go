package ui

import (
	"cmp"
	"errors"
	"math"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// finder is the list that goes to anything: the user types a part of a name, and picks one
// of the best matches. Tab lists what can be done to a match instead. For a command that needs a
// name, the search field takes that.
type finder struct {
	m     *model
	open  *fluidui.Property[bool]
	all   []found // everything there is, or the commands for one of them
	query string  // what the list shows the matches of
	shown []found // those
	uses  []found // the places that use something, which are all there is then, or nil

	about  *found   // what the commands in the list are for, or nil
	naming *command // the one that the user types a name for, or nil
	before struct{ query, chosen string }
}

// found is something the finder can go to, or a command.
type found struct {
	id, name, detail string
	mark             mark
	at               session.Place // empty for what is not a place
	do               func()        // instead of going there
	disabled         bool
}

const (
	finderID  elementID = "finder"
	findingID           = finderID + "/list"

	mostFound = 50 // more than one looks through; more letters find the rest

	finderWidth   = 560
	foundHeight   = 336 // FluidUI's list does not get higher
	refusalHeight = 64
	legendHeight  = 30
	legendSide    = 12 // as much as FluidUI leaves beside the search
)

func newFinder(m *model) *finder {
	return &finder{m: m, open: fluidui.NewProperty(false)}
}

// start opens the list, with what the user had open last at the top.
func (f *finder) start() {
	ui := f.m.ui.Load()
	if !f.m.hasScene.Get() || ui == nil || !f.m.finishTyping() {
		return
	}
	f.about, f.naming, f.uses = nil, nil, nil
	f.m.report(f.fill(f.everything(), "", ""))
	f.open.Set(true)
}

// usesCommand lists the places that refer to a thing, to go to one of them.
func (m *model) usesCommand() command {
	return command{id: usesCommand, label: "Used by…", apart: true, can: m.isOpen, do: func(of thing) { m.finder.showUses(of.target()) }}
}

func (f *finder) showUses(of data.Target) {
	if !f.m.finishTyping() {
		return
	}
	uses, err := f.m.session().Uses()
	if err != nil {
		f.m.report(err)
		return
	}
	f.about, f.naming, f.uses = nil, nil, []found{}
	for i, u := range uses {
		if u.To.IsIn(of) {
			f.uses = append(f.uses, found{id: "use:" + strconv.Itoa(i), name: u.String(), mark: f.m.markOf(u.At), at: u.At})
		}
	}
	f.m.report(f.fill(f.uses, "", ""))
	f.open.Set(true)
}

// fill lists other things, with a search and one of them chosen.
func (f *finder) fill(all []found, query, chosen string) error {
	ui := f.m.ui.Load()
	name, empty := "Name", "Nothing has that name."
	switch {
	case f.about != nil:
		name = f.about.name
	case f.uses != nil && len(f.uses) == 0:
		empty = "Nothing uses it."
	}
	if list, ok := ui.Lookup(string(findingID)); ok {
		list.Command.Placeholder, list.Command.EmptyText = name, empty
	}
	f.all, f.query = all, query
	return errors.Join(ui.SetCommandQuery(string(findingID), query), f.show(chosen))
}

// show lists the best matches. If the chosen one is not there, the one that is in its place now
// is chosen, or the first.
func (f *finder) show(chosen string) error {
	ui := f.m.ui.Load()
	at := max(indexOfFound(f.shown, chosen), 0)
	if f.shown = f.all; f.naming == nil {
		f.shown = bestMatches(f.all, f.query, f.m.trail.past)
	}
	items := make([]fluidui.CommandItem, len(f.shown))
	for i, one := range f.shown {
		items[i] = fluidui.CommandItem{ID: one.id, Text: one.name, Shortcut: one.detail, Disabled: one.disabled}
		if one.mark.icon != 0 {
			items[i].PaintIcon = one.mark.paint
		}
	}
	if err := ui.SetCommandItems(string(findingID), items); err != nil {
		return err
	}
	if now := indexOfFound(f.shown, chosen); now >= 0 {
		at = now
	}
	if at = min(at, len(items)-1); at < 0 || items[at].Disabled {
		return nil // the list has chosen the first that it can
	}
	return ui.SetCommandSelected(string(findingID), items[at].ID)
}

func indexOfFound(all []found, id string) int {
	return slices.IndexFunc(all, func(one found) bool { return one.id == id })
}

// chosen returns the ID of the highlighted row.
func (f *finder) chosen() string {
	state, _ := f.m.ui.Load().CommandState(string(findingID))
	return state.Selected
}

// refresh is for when the project has changed while the list is open.
func (f *finder) refresh() {
	all := f.everything()
	if !f.open.Get() || f.about != nil || slices.EqualFunc(all, f.all, func(a, b found) bool {
		return a.id == b.id && a.name == b.name && a.detail == b.detail && a.mark == b.mark
	}) {
		return
	}
	f.all = all
	if err := f.show(f.chosen()); err != nil {
		f.m.report(err)
	}
}

// inQuestion returns what commands are about while the list is open.
func (f *finder) inQuestion() thing {
	one := f.about
	if one == nil {
		i := indexOfFound(f.shown, f.chosen())
		if i < 0 {
			return thing{kind: inert}
		}
		one = &f.shown[i]
	}
	if one.at == (session.Place{}) {
		return thing{kind: inert}
	}
	return f.m.thingAt(one.at)
}

// key does the commands of the highlighted row, and lists them for Tab.
func (f *finder) key(key fluidui.Key, modifiers fluidui.Modifiers) bool {
	if key == fluidui.KeyTab {
		f.listCommands()
		return true
	}
	keys, ok := f.m.shortcutOf(key, modifiers)
	return ok && f.perform(func(c command) bool { return c.keys.overText() == keys })
}

// perform does a command to the highlighted row. It returns false if it has none like that.
func (f *finder) perform(is func(command) bool) bool {
	of := f.inQuestion()
	all := f.m.commands.about(of.kind)
	i := slices.IndexFunc(all, is)
	if i < 0 || f.naming != nil {
		return false
	}
	f.m.report(nil)
	if c := all[i]; c.named != nil && c.check(of) == nil {
		f.askName(c)
		return true
	}
	if f.about != nil {
		f.goBack()
	}
	f.m.perform(all[i], of)
	return true
}

// lookInto lets the list be about the highlighted row only, until goBack.
func (f *finder) lookInto() {
	if f.about != nil {
		return
	}
	about := f.shown[indexOfFound(f.shown, f.chosen())]
	f.about = &about
	f.before.query, f.before.chosen = f.query, about.id
}

// askName puts the name of the row in the search field, to type another one.
func (f *finder) askName(c command) {
	f.lookInto()
	f.naming = &c
	f.m.report(f.fill([]found{{id: string(c.id), name: c.label}}, f.about.name, ""))
	selectAll(f.m.ui.Load(), findingID+"::input")
}

// finishName does the command with the name that the user has typed. If that cannot be done, the
// name stays, to change it.
func (f *finder) finishName() {
	of, name := f.inQuestion(), strings.TrimSpace(f.query)
	if name != "" && name != f.about.name {
		if err := f.naming.named(of, name); err != nil {
			f.m.report(err)
			return
		}
	}
	f.goBack()
}

// listCommands shows what can be done to the highlighted row.
func (f *finder) listCommands() {
	of := f.inQuestion()
	if f.about != nil || len(f.m.commands.about(of.kind)) == 0 {
		return
	}
	f.lookInto()
	var all []found
	for _, c := range f.m.commands.about(of.kind) {
		all = append(all, found{id: string(c.id), name: c.labelFor(of), detail: f.m.nameOf(c.keys.overText()), disabled: c.check(of) != nil})
	}
	f.m.report(f.fill(all, "", ""))
}

// goBack lists everything again, as it was before lookInto.
func (f *finder) goBack() {
	f.about, f.naming = nil, nil
	f.m.report(f.fill(f.everything(), f.before.query, f.before.chosen))
}

// closed is for when the user has closed the list. After lookInto, that only goes back.
func (f *finder) closed() {
	if f.about == nil {
		return
	}
	f.m.ui.Load().Post(func() {
		f.goBack()
		f.open.Set(true)
	})
}

// stepAside closes the list for a question, because nothing can be asked on top of it. It comes
// back after the answer.
func (f *finder) stepAside(question *fluidui.Property[bool]) {
	f.open.Set(false)
	var cancel func()
	cancel = question.Watch(func(asking bool) {
		if asking {
			return
		}
		cancel()
		f.m.ui.Load().Post(func() {
			f.open.Set(true)
			f.refresh()
		})
	})
	f.m.ui.Load().Post(func() { question.Set(true) })
}

// everything lists all there is to go to. Of equal matches, the first ones here come first.
func (f *finder) everything() []found {
	if f.uses != nil {
		return f.uses
	}
	m := f.m
	var all []found
	for _, file := range slices.Concat(m.scenes.Get(), m.templates.Get()) {
		at := session.Place{Scene: file}
		all = append(all, found{id: nodeOf(at), name: string(filekind.NameOf(file)), detail: string(filekind.Of(file)), mark: m.markOf(at), at: at})
	}
	tables := m.tables.Get()
	if at := slices.IndexFunc(tables, func(t session.Table) bool { return t.Name == api.SettingsTable }); at >= 0 {
		all = append(all, found{id: "settings", name: settingsTitle, detail: "game", mark: settingsMark, at: gameSettings})
		tables = slices.Delete(slices.Clone(tables), at, at+1)
	}
	for _, t := range tables {
		name := string(t.Name)
		all = append(all, found{id: "table:" + name, name: name, detail: "data", mark: dataMark, at: session.Place{Table: t.Name}})
	}
	for _, e := range m.entities.Get() {
		all = append(all, found{id: "entity:" + string(e.ID), name: e.Name, detail: e.Main, at: session.Place{Scene: m.sceneFile.Get(), Entity: e.ID}})
	}
	for _, t := range tables {
		for _, e := range t.Entries {
			table, key := string(t.Name), string(e.Key)
			all = append(all, found{id: "entry:" + table + "/" + key, name: key, detail: table, mark: dataMark, at: session.Place{Table: t.Name, Key: e.Key}})
		}
	}
	for _, name := range m.scripts.Get() {
		all = append(all, found{id: "script:" + string(name), name: string(name), detail: "script", mark: scriptMark, do: func() { m.openScript(name) }})
	}
	for _, file := range m.files.Get() {
		name := string(file.Path.Base())
		all = append(all, found{id: "file:" + string(file.Path), name: name, detail: string(file.Path.Folder()), mark: kindMark(api.RefKind{What: file.Kind}), do: func() {
			m.browser.start(anyKind, filekind.NameOf(file.Path))
			m.browser.search.Set(strings.TrimSuffix(name, path.Ext(name))) // or it could be far down in its folder
			m.panels.reveal(session.FilesView)
		}})
	}
	for _, a := range m.menuItems() {
		if a.id != goToAnythingCommand {
			detail := "command"
			if a.is != nil {
				detail = map[bool]string{true: "on", false: "off"}[a.is()]
			}
			all = append(all, found{id: "command:" + string(a.id), name: strings.TrimSuffix(a.label, "…"), detail: detail, do: func() { m.performItem(a, m.inQuestion()) }})
		}
	}
	return all
}

// pick goes to what the user has chosen, or does it.
func (f *finder) pick(id string) {
	i := indexOfFound(f.shown, id)
	if i < 0 {
		return
	}
	if f.naming != nil {
		f.finishName()
		return
	}
	if f.about != nil {
		f.perform(func(c command) bool { return string(c.id) == id })
		return
	}
	one := f.shown[i]
	f.open.Set(false)
	// The list gives the focus back when it closes, and that has to be done first: commands
	// are for what has the focus.
	f.m.ui.Load().Post(func() {
		if one.do != nil {
			one.do()
		} else {
			f.m.visit(one.at)
		}
	})
}

func finderDialog(m *model) fluidui.Element {
	f := m.finder
	list := fluidui.NewCommand(fluidui.CommandProps{
		Options: fluidui.CommandOptions{
			EmptyText: "Nothing has that name.", DisableFiltering: true,
			DisableVimBindings: true, // Ctrl+N is a shortcut on most systems, so only the arrows move
		},
		OnChange: func(state fluidui.CommandState) {
			if state.Query != f.query {
				f.query = state.Query
				m.report(f.show(""))
			}
		},
		OnSelect: func(chosen fluidui.CommandSelection) { f.pick(chosen.ID) },
	}).ID(string(findingID)).Height(fluidui.Px(foundHeight))
	list.Widget.OnKey = f.key
	refusal := fluidui.ScrollArea(
		fluidui.FlexColumn(fluidui.Text("").ID(string(finderID+"/refusal")).BindText(m.mistake).Tone(fluidui.ToneDestructive)).Padding(space, legendSide).Width(fluidui.Percent(100)),
	).Width(fluidui.Percent(100)).Height(fluidui.Px(refusalHeight)).BindVisible(fluidui.Computed(m.mistake, func(text string) bool { return text != "" }))
	legend := fluidui.NewCustom(f.paintLegend).ID(string(finderID + "/legend")).Width(fluidui.Percent(100)).Height(fluidui.Px(legendHeight)).NoShrink().
		WithBeforeLayout(func(_ *fluidui.UI, w *fluidui.Widget) {
			text := f.legendText()
			w.Accessibility = &fluidui.AccessibilityOptions{Label: &text, Role: fluidui.AccessibilityText}
		})
	const border = 1
	content := fluidui.FlexColumn(list.Width(fluidui.Percent(100)).NoShrink(), refusal, line(), legend).Width(fluidui.Px(finderWidth - 2*border)).Height(fluidui.Percent(100))
	// A dialog with a place of its own has no margins around what is in it.
	return fluidui.Dialog(content).ID(string(finderID)).AccessibleName("Go to Anything").Manual().BindOpen(f.open).HideClose().Width(fluidui.Px(finderWidth)).
		Absolute(fluidui.Px(0), fluidui.Length{}, fluidui.Length{}, fluidui.Px(0)).
		WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
			height := float64(foundHeight + legendHeight + 3*border) // around it, and above the legend
			if m.mistake.Get() != "" {
				height += refusalHeight
			}
			w.Flex.Height = fluidui.Px(height)
			w.Flex.Top = fluidui.Px(max(0, math.Round((ui.Viewport.H-height)/3)))
			w.Flex.Left = fluidui.Px(max(0, math.Round((ui.Viewport.W-finderWidth)/2)))
		}).
		OnOpenChange(func(open bool) {
			if !open && f.open.Get() { // or else the editor has closed it
				f.closed()
			}
		})
}

// hint is a key and what it does now.
type hint struct{ keys, does string }

// legend returns what the keys do to the highlighted row. The last one leads on from there. What
// adds something is not about the row, so only Tab lists it.
func (f *finder) legend() (hints []hint) {
	named := func(key fluidui.Key, does string) hint { return hint{f.m.nameOf(plainKey(key)), does} }
	switch {
	case f.naming != nil:
		return []hint{named(fluidui.KeyEnter, f.naming.label), named(fluidui.KeyEscape, "Back")}
	case f.about != nil:
		return []hint{named(fluidui.KeyEnter, "Do It"), named(fluidui.KeyEscape, "Back")}
	case len(f.shown) == 0:
		return nil
	}
	of := f.inQuestion()
	hints = append(hints, named(fluidui.KeyEnter, "Open"))
	all := f.m.commands.about(of.kind)
	for _, c := range all {
		if c.keys.key != "" && c.id != addVerb.id && c.id != addChildCommand && c.check(of) == nil {
			hints = append(hints, hint{f.m.nameOf(c.keys.overText()), c.labelFor(of)})
		}
	}
	if len(all) > 0 {
		hints = append(hints, named(fluidui.KeyTab, "All"))
	}
	return hints
}

// legendText is the legend for who cannot see it.
func (f *finder) legendText() string {
	var parts []string
	for _, h := range f.legend() {
		parts = append(parts, h.keys+" "+h.does)
	}
	return strings.Join(parts, ", ")
}

// paintLegend draws the hints that there is room for. The last one is always there, at the right.
func (f *finder) paintLegend(r *fluidui.Renderer, bounds fluidui.Rect) {
	hints := f.legend()
	if len(hints) == 0 {
		return
	}
	const size, height, inside, between = 11, 16, 5, 14
	widthOf := func(text string) float64 { w, _ := r.Measure(text, size, 400); return math.Ceil(w) }
	width := func(h hint) float64 { return widthOf(h.keys) + inside + widthOf(h.does) }
	draw := func(h hint, x float64) {
		at := fluidui.Rect{X: x, Y: bounds.Y + (bounds.H-height)/2, W: widthOf(h.keys), H: height}
		r.Text(at, h.keys, size, 400, r.Theme.Foreground, false)
		at.X, at.W = at.X+at.W+inside, widthOf(h.does)
		r.Text(at, h.does, size, 400, r.Theme.MutedForeground, false)
	}
	x, end := bounds.X+legendSide, bounds.X+bounds.W-legendSide
	if last := len(hints) - 1; last > 0 {
		end -= width(hints[last])
		draw(hints[last], end)
		end -= between
		hints = hints[:last]
	}
	for _, h := range hints {
		if x+width(h) > end {
			return
		}
		draw(h, x)
		x += width(h) + between
	}
}

// bestMatches returns what matches a search, the best first. Of equal matches, those that
// the user was at last come first. past has the last place at the end.
func bestMatches(all []found, search string, past []session.Place) []found {
	last := map[session.Place]int{}
	for i, at := range past {
		last[at], last[documentOf(at)] = i+1, i+1
	}
	type match struct {
		found
		score, last int
	}
	words := strings.Fields(strings.ToLower(search))
	var matches []match
	for _, one := range all {
		if score := scoreOf(one, words); score > 0 {
			matches = append(matches, match{one, score, last[one.at]})
		}
	}
	slices.SortStableFunc(matches, func(a, b match) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(b.last, a.last))
	})
	best := make([]found, 0, mostFound)
	for _, m := range matches[:min(len(matches), mostFound)] {
		best = append(best, m.found)
	}
	return best
}

// scoreOf says how well something matches the words of a search. It is 0 if one of them
// does not match at all. A word can also be about the detail, such as the name of a table.
func scoreOf(one found, words []string) int {
	score := 1
	name, detail := strings.ToLower(one.name), strings.ToLower(one.detail)
	for _, word := range words {
		at := strings.Index(name, word)
		switch {
		case name == word:
			score += 6
		case at == 0:
			score += 5
		case startsWord(one.name, word):
			score += 4
		case at > 0:
			score += 3
		case strings.HasPrefix(detail, word):
			score += 2
		case hasLetters(name, word):
			score++
		default:
			return 0
		}
	}
	return score
}

// startsWord says if one of the words in a name begins with this. A capital begins a word
// too, as in DayNight.
func startsWord(name, word string) bool {
	letters := []rune(name)
	for i := 1; i < len(letters); i++ {
		begins := !isLetter(letters[i-1]) && isLetter(letters[i]) || unicode.IsUpper(letters[i]) && !unicode.IsUpper(letters[i-1])
		if begins && strings.HasPrefix(strings.ToLower(string(letters[i:])), word) {
			return true
		}
	}
	return false
}

func isLetter(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// hasLetters says if a name has all the letters of a word, in that order.
func hasLetters(name, word string) bool {
	for _, letter := range word {
		_, after, ok := strings.Cut(name, string(letter))
		if !ok {
			return false
		}
		name = after
	}
	return true
}
