package ui

import (
	"errors"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

const (
	overlaySwitchID elementID = "overlays"

	overlayIcon = lucide.SquareDashed
)

// overlays are which of them the game draws.
type overlays struct {
	now  *fluidui.Property[settings.Overlays]
	some fluidui.Ref[bool] // at least one shows
}

func newOverlays() overlays {
	now := fluidui.NewProperty(settings.Overlays{})
	return overlays{now: now, some: fluidui.Computed(now, func(o settings.Overlays) bool { return o.On && o.Any() })}
}

var errNoOverlay = errors.New("choose an overlay in the menu View > Overlays first")

// overlayCommands are for what the game draws over its pictures that players do not see: for all
// together, and for each kind that the game has.
func (m *model) overlayCommands(types []api.OverlayType) []command {
	change := func(change func(settings.Overlays) settings.Overlays) func(thing) {
		return just(func() { m.session().ShowOverlays(change(m.overlays.now.Get())) })
	}
	all := []command{{
		id: showOverlaysCommand, label: "Show Overlays",
		is: func() bool { return m.overlays.some.Get() },
		can: func(thing) error {
			if !m.overlays.now.Get().Any() {
				return errNoOverlay
			}
			return nil
		},
		do: change(func(o settings.Overlays) settings.Overlays { o.On = !o.On; return o }),
	}}
	for i, t := range types {
		all = append(all, command{
			id: overlayCommands + commandID(t.Name), label: t.Name, apart: i == 0,
			is: func() bool { return m.overlays.now.Get().Chosen[t.Name] },
			do: change(func(o settings.Overlays) settings.Overlays { return o.With(t.Name, !o.Chosen[t.Name]) }),
		})
	}
	return append(all, command{
		id: hidePicturesCommand, label: "Hide Pictures", apart: true,
		is: func() bool { return m.overlays.now.Get().HidePictures },
		do: change(func(o settings.Overlays) settings.Overlays {
			o.HidePictures = !o.HidePictures
			o.On = o.On || o.HidePictures
			return o
		}),
	})
}

// followOverlays takes over which overlays there are and which of them are chosen.
func (m *model) followOverlays(v session.View) {
	commands := m.overlayCommands(v.Types.Overlays)
	same := slices.EqualFunc(m.menuItemsIn(overlayMenu), commands, func(c, d command) bool { return c.id == d.id })
	if !same {
		m.commands.replace(overlayMenu, commands)
	}
	before := m.overlays.now.Get()
	m.overlays.now.Set(v.Overlays)
	if !same || !before.Equal(v.Overlays) {
		m.showMenu()
	}
}

// overlaysFor returns the names of the overlays for a component. Call it with mu held.
func (m *model) overlaysFor(component api.ComponentName, script api.ScriptName) (names []string) {
	for _, t := range m.types.Overlays {
		if script.IsSet() && t.Script && t.Name == string(script) || slices.Contains(t.Components, component) {
			names = append(names, t.Name)
		}
	}
	return names
}

// overlaySwitch is the main one, next to the buttons that play the game.
func overlaySwitch(m *model) fluidui.Element {
	return toggleButton(overlaySwitchID, overlayIcon, "Overlays", m.overlays.some, func() { m.act(showOverlaysCommand, thing{}) }).
		BindEnabled(fluidui.Computed(m.overlays.now, settings.Overlays.Any))
}

// overlayButtons are in the header of a component, for its overlays.
func overlayButtons(m *model, r row) (buttons []fluidui.Element) {
	for _, name := range r.overlays {
		chosen := fluidui.Computed(m.overlays.now, func(o settings.Overlays) bool { return o.Chosen[name] })
		buttons = append(buttons, toggleButton(r.key+"/overlay/"+elementID(name), overlayIcon, "Show "+name, chosen, func() { m.act(overlayCommands+commandID(name), thing{}) }).
			WithTabStop(func() bool { return false }))
	}
	return buttons
}

// toggleButton is an iconButton that stays down while something is on.
func toggleButton(id elementID, icon lucide.Icon, name string, on fluidui.Ref[bool], onClick func()) fluidui.Element {
	return fluidui.Toggle("").ID(string(id)).Icon(icon.Name()).AccessibleName(name).WithTooltip(name).WithTooltipOptions(tips).
		Tone(fluidui.ToneInfo).Size(26, rowHeight).BindChecked(on).OnChange(func(bool) { onClick() })
}
