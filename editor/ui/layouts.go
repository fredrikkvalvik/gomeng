package ui

import (
	"strings"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

// viewName is the name of something that a panel can show, for the settings. A file can have that
// of a view that the game no longer has.
type viewName string

// The views that windows have by themselves. A feature has the names of its own, and there are also
// some for the data and for the workbenches of the game.
const (
	noView        viewName = ""
	projectView   viewName = "project"
	inspectorView viewName = "inspector"
	filesView     viewName = "files"
	previewView   viewName = "preview"
)

// panel is what the user has made of a panel around the middle of a window.
type panel struct {
	view   viewName
	size   float64 // in percent of the window, or of the middle for the one below it
	hidden bool
}

// layout is what a window looks like. The main one has its own, and so has each workbench that the
// game has made.
type layout struct {
	left, right, bottom panel
	preview             float64 // how high it is above the fields, in percent of the inspector
}

// startLayout is that of the main window until somebody chooses another.
var startLayout = layout{
	left:    panel{view: projectView, size: 17},
	right:   panel{view: inspectorView, size: 31},
	bottom:  panel{view: filesView, size: 30},
	preview: 30,
}

// panelIn returns one of the panels of a layout, by its name.
func panelIn(l *layout, name panelName) *panel {
	switch name {
	case leftPanel:
		return &l.left
	case rightPanel:
		return &l.right
	default:
		return &l.bottom
	}
}

// layoutParts are all settings of a layout. One line here gives the main window another setting, and
// every workbench too.
var layoutParts = append(
	panelParts(),
	partOf("preview", "How high the preview in the inspector<of> is, in percent", func(l *layout) *float64 { return &l.preview }),
)

// panelParts are those of every panel.
func panelParts() (parts []layoutPart) {
	for _, name := range panelNames {
		table := settings.Name(name)
		parts = append(parts,
			partOf(table+".view", "What the "+string(name)+" panel<of> shows", func(l *layout) *viewName { return &panelIn(l, name).view }),
			partOf(table+".size", "How large it is, in percent", func(l *layout) *float64 { return &panelIn(l, name).size }),
			partOf(table+".hidden", "If it is hidden", func(l *layout) *bool { return &panelIn(l, name).hidden }),
		)
	}
	return parts
}

// layoutPart is a typedPart of any type.
type layoutPart interface {
	settings() (main, workbench settings.Declared)
	read(k layoutKeeper, into *layout)
	to(k layoutKeeper, now layout) settings.Choice
	unset(k layoutKeeper) settings.Choice
}

// typedPart is a part of a layout, with the setting for the main window and that for every
// workbench.
type typedPart[T settings.Value] struct {
	main      settings.Setting[T]
	workbench settings.Family[T]
	in        func(*layout) *T
}

// partOf declares both settings. In about, <of> is where the one for a workbench says so.
func partOf[T settings.Value](name settings.Name, about string, in func(*layout) *T) layoutPart {
	start := startLayout
	return typedPart[T]{
		main:      settings.New("panels."+name, *in(&start), strings.Replace(about, "<of>", "", 1), settings.AnyFile),
		workbench: settings.NewFamily[T]("workbenches.*."+name, strings.Replace(about, "<of>", " of a workbench", 1), settings.AnyFile),
		in:        in,
	}
}

func (p typedPart[T]) settings() (main, workbench settings.Declared) { return p.main, p.workbench }

// of returns the setting for a kind of window.
func (p typedPart[T]) of(k layoutKeeper) settings.Setting[T] {
	one := p.main
	if k.workbench != "" {
		one = p.workbench.Of(k.workbench)
	}
	return one.Starting(*p.in(&k.first))
}

func (p typedPart[T]) read(k layoutKeeper, into *layout) { *p.in(into) = p.of(k).Get(k.settings) }

func (p typedPart[T]) to(k layoutKeeper, now layout) settings.Choice { return p.of(k).To(*p.in(&now)) }

func (p typedPart[T]) unset(k layoutKeeper) settings.Choice { return p.of(k).Unset() }

// layoutSettings are those of the main window, and after them those of the workbenches.
func layoutSettings() settings.List {
	var ofMain, ofWorkbenches settings.List
	for _, part := range layoutParts {
		main, workbench := part.settings()
		ofMain, ofWorkbenches = append(ofMain, main), append(ofWorkbenches, workbench)
	}
	return append(ofMain, ofWorkbenches...)
}

// layoutKeeper reads and writes the layout of one kind of window.
type layoutKeeper struct {
	settings  settings.Settings // of the game
	workbench string            // by its name, or nothing for the main window
	first     layout            // what counts for all that nobody has chosen
}

func (k layoutKeeper) get() (l layout) {
	for _, part := range layoutParts {
		part.read(k, &l)
	}
	return l
}

func (k layoutKeeper) choices(now layout) (all []settings.Choice) {
	for _, part := range layoutParts {
		all = append(all, part.to(k, now))
	}
	return all
}

// keep remembers a layout for the game on this computer.
func (k layoutKeeper) keep(now layout) { k.settings.Keep(k.choices(now)...) }

// share makes a layout that of the project.
func (k layoutKeeper) share(now layout) error { return k.settings.Share(k.choices(now)...) }

// reset forgets the layout on this computer, and returns the one that counts now.
func (k layoutKeeper) reset() layout {
	var all []settings.Choice
	for _, part := range layoutParts {
		all = append(all, part.unset(k))
	}
	k.settings.Keep(all...)
	return k.get()
}
