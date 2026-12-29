package ui

import (
	"cmp"
	"path"
	"slices"
	"strings"
	"unicode"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// finder is the list that goes to anything: the user types a part of a name, and picks one
// of the best matches.
type finder struct {
	m        *model
	commands []action
	open     *fluidui.Property[bool]
	all      []found // everything there was when it opened
	query    string  // what the list shows the matches of
}

// found is something the finder can go to.
type found struct {
	id, name, detail string
	mark             mark
	at               session.Place // empty for what is not a place
	do               func()        // instead of going there
}

const (
	finderID  = "finder"
	findingID = "finder/list"
	mostFound = 50 // more than one looks through; more letters find the rest
)

func newFinder(m *model) *finder {
	return &finder{
		m: m, open: fluidui.NewProperty(false),
		commands: slices.Concat(fileActions, editActions, viewActions, panelActions, entityActions, entryActions),
	}
}

// start opens the list, with what the user had open last at the top.
func (f *finder) start() {
	ui := f.m.ui.Load()
	if !f.m.hasScene.Get() || ui == nil || !f.m.finishTyping() {
		return
	}
	f.all, f.query = f.everything(), ""
	f.m.report(ui.SetCommandQuery(findingID, ""))
	f.show(ui)
	f.open.Set(true)
}

func (f *finder) show(ui *fluidui.UI) {
	matches := bestMatches(f.all, f.query, f.m.trail.past)
	items := make([]fluidui.CommandItem, len(matches))
	for i, one := range matches {
		items[i] = fluidui.CommandItem{ID: one.id, Text: one.name, Shortcut: one.detail}
		if one.mark.icon != 0 {
			items[i].PaintIcon = one.mark.paint
		}
	}
	f.m.report(ui.SetCommandItems(findingID, items))
	if len(items) > 0 {
		f.m.report(ui.SetCommandSelected(findingID, items[0].ID))
	}
}

// everything lists all there is to go to. Of equal matches, the first ones here come first.
func (f *finder) everything() []found {
	m := f.m
	var all []found
	for _, files := range []struct {
		names  []string
		detail string
	}{{m.scenes.Get(), "scene"}, {m.templates.Get(), "template"}} {
		for _, name := range files.names {
			at := session.Place{Scene: name}
			all = append(all, found{id: files.detail + ":" + name, name: plainTitle(name), detail: files.detail, mark: m.markOf(at), at: at})
		}
	}
	for _, t := range m.tables.Get() {
		all = append(all, found{id: "table:" + t.Name, name: t.Name, detail: "data", mark: dataMark, at: session.Place{Table: t.Name}})
	}
	for _, e := range m.entities.Get() {
		all = append(all, found{id: "entity:" + e.ID, name: e.Name, detail: e.Main, at: session.Place{Scene: m.sceneFile.Get(), Entity: e.ID}})
	}
	for _, t := range m.tables.Get() {
		for _, e := range t.Entries {
			all = append(all, found{id: "entry:" + t.Name + "/" + e.Key, name: e.Key, detail: t.Name, mark: dataMark, at: session.Place{Table: t.Name, Key: e.Key}})
		}
	}
	for _, name := range m.scripts.Get() {
		all = append(all, found{id: "script:" + name, name: name, detail: "script", mark: scriptMark, do: func() { m.openScript(name) }})
	}
	for _, file := range m.files.Get() {
		all = append(all, found{id: "file:" + file.Path, name: path.Base(file.Path), detail: path.Dir(file.Path), mark: mark{iconOf(file.Kind), fileInk}, do: func() {
			m.browser.start(anyKind, file.Path)
			m.browser.search.Set(strings.TrimSuffix(path.Base(file.Path), path.Ext(file.Path))) // or it could be far down in its folder
			m.panels.reveal(filesView)
		}})
	}
	for _, a := range f.commands {
		if a.id != "go-to" {
			all = append(all, found{id: "command:" + a.id, name: strings.TrimSuffix(a.label, "…"), detail: "command", do: func() { m.perform(a) }})
		}
	}
	return all
}

// pick goes to what the user has chosen.
func (f *finder) pick(id string) {
	i := slices.IndexFunc(f.all, func(one found) bool { return one.id == id })
	if i < 0 {
		return
	}
	one := f.all[i]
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
		Options: fluidui.CommandOptions{Placeholder: "Name", EmptyText: "Nothing has that name.", DisableFiltering: true},
		OnChange: func(state fluidui.CommandState) {
			if state.Query != f.query {
				f.query = state.Query
				f.show(m.ui.Load())
			}
		},
		OnSelect: func(chosen fluidui.CommandSelection) { f.pick(chosen.ID) },
	}).ID(findingID).Height(fluidui.Px(340))
	return fluidui.Dialog(list).ID(finderID).Title("Go to Anything").BindOpen(f.open).HideClose().Width(fluidui.Px(560))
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
