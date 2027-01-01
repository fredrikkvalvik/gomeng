package ui

import (
	"errors"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const (
	overlaySwitchID elementID = "overlays"

	overlayIcon = lucide.SquareDashed
)

var errNoOverlay = errors.New("choose an overlay in the menu View > Overlays first")

// addOverlays adds the switches for the overlays to the main window: a menu, and a button in the
// toolbar. The headers of components have some too, see overlayButtons.
func addOverlays(m *model) {
	m.addCommands(overlaySection, overlayCommands(m, m.overlayTypes.Get())...)
	m.overlayTypes.Watch(func(types []api.OverlayType) {
		m.commands.replace(overlaySection, overlayCommands(m, types))
		m.showMenu()
	})
	m.overlays.Watch(func(session.Overlays) { m.showMenu() }) // which has check marks
	m.addToBar(toolbarPlay, func() []fluidui.Element { return []fluidui.Element{overlaySwitch(m)} })
}

// someShow says if there is at least one overlay over the game.
func someShow(o session.Overlays) bool { return o.On && o.Any() }

// overlayCommands are for what the game draws over its pictures that players do not see: for all
// together, and for each kind that the game has.
func overlayCommands(m *model, types []api.OverlayType) []command {
	change := func(change func(session.Overlays) session.Overlays) func(thing) {
		return just(func() { m.session().ShowOverlays(change(m.overlays.Get())) })
	}
	all := []command{{
		id: showOverlaysCommand, label: "Show Overlays",
		is: func() bool { return someShow(m.overlays.Get()) },
		can: func(thing) error {
			if !m.overlays.Get().Any() {
				return errNoOverlay
			}
			return nil
		},
		do: change(func(o session.Overlays) session.Overlays { o.On = !o.On; return o }),
	}}
	for i, t := range types {
		all = append(all, command{
			id: oneOverlayCommand + commandID(t.Name), label: t.Name, apart: i == 0,
			is: func() bool { return m.overlays.Get().Chosen[t.Name] },
			do: change(func(o session.Overlays) session.Overlays { return o.With(t.Name, !o.Chosen[t.Name]) }),
		})
	}
	return append(all, command{
		id: hidePicturesCommand, label: "Hide Pictures", apart: true,
		is: func() bool { return m.overlays.Get().HidePictures },
		do: change(func(o session.Overlays) session.Overlays {
			o.HidePictures = !o.HidePictures
			o.On = o.On || o.HidePictures
			return o
		}),
	})
}

// overlaysFor returns the names of those that are for a component.
func overlaysFor(types []api.OverlayType, component api.ComponentName, script api.ScriptName) (names []string) {
	for _, t := range types {
		if script.IsSet() && t.Script && t.Name == string(script) || slices.Contains(t.Components, component) {
			names = append(names, t.Name)
		}
	}
	return names
}

// overlaySwitch is the main one, next to the buttons that play the game.
func overlaySwitch(m *model) fluidui.Element {
	return toggleButton(overlaySwitchID, overlayIcon, "Overlays", fluidui.Computed(m.overlays, someShow), func() { m.act(showOverlaysCommand, thing{}) }).
		BindEnabled(fluidui.Computed(m.overlays, session.Overlays.Any))
}

// overlayButtons are in the header of a component, for its overlays.
func overlayButtons(m *model, r row) (buttons []fluidui.Element) {
	for _, name := range r.overlays {
		chosen := fluidui.Computed(m.overlays, func(o session.Overlays) bool { return o.Chosen[name] })
		buttons = append(buttons, toggleButton(r.key+"/overlay/"+elementID(name), overlayIcon, "Show "+name, chosen, func() { m.act(oneOverlayCommand+commandID(name), thing{}) }).
			WithTabStop(func() bool { return false }))
	}
	return buttons
}

// toggleButton is an iconButton that stays down while something is on.
func toggleButton(id elementID, icon lucide.Icon, name string, on fluidui.Ref[bool], onClick func()) fluidui.Element {
	return fluidui.Toggle("").ID(string(id)).Icon(icon.Name()).AccessibleName(name).WithTooltip(name).WithTooltipOptions(tips).
		Tone(fluidui.ToneInfo).Size(26, rowHeight).BindChecked(on).OnChange(func(bool) { onClick() })
}
