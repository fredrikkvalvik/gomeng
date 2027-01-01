package ui

import (
	"fmt"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/editor/settings"
	"github.com/fredrikkvalvik/gomeng/engine/api"
)

var updateUnfocused = settings.New("update_unfocused", false, "If the scene and the previews go on while another program has the focus", settings.UserOnly)

// codeOpener opens code in the user's own editor, and has the dialog that asks for the
// command to do that with.
type codeOpener struct {
	open    *fluidui.Property[bool]
	text    *fluidui.Property[string]
	problem *fluidui.Property[string]
	waiting func() (session.CodeLine, error) // to open once there is a command, or nil
}

func newCodeOpener() *codeOpener {
	return &codeOpener{open: fluidui.NewProperty(false), text: fluidui.NewProperty(""), problem: fluidui.NewProperty("")}
}

func (m *workbench) openScript(name api.ScriptName) {
	m.openCode(func() (session.CodeLine, error) { return m.shared.session().ScriptCode(name) })
}

// openNamed opens the code that a text names, and says if there is some.
func (m *workbench) openNamed(text string) bool {
	at, ok := session.CodeIn(text)
	if ok {
		m.openCode(func() (session.CodeLine, error) { return at, nil })
	}
	return ok
}

// openCode opens what find returns, or asks how to do that first.
func (m *workbench) openCode(find func() (session.CodeLine, error)) {
	command := session.CodeCommand.Get(m.ownSettings())
	if command == "" {
		m.askForEditor(find)
		return
	}
	m.runEditor(command, find, m.report)
}

// runEditor does not wait for the editor. failed gets what is wrong, or nil at first.
func (m *workbench) runEditor(command string, find func() (session.CodeLine, error), failed func(error)) {
	failed(nil)
	s := m.shared.session()
	m.inBackground(func() error {
		at, err := find()
		if err != nil {
			return err
		}
		return s.OpenCode(command, at)
	}, func(err error) {
		if err != nil {
			failed(err)
		}
	})
}

func (m *model) showSettings() { m.askForEditor(nil) }

// askForEditor opens the dialog. After that, it opens what find returns, unless it is nil.
func (m *shared) askForEditor(find func() (session.CodeLine, error)) {
	c := m.code
	c.text.Set(session.CodeCommand.Get(m.ownSettings()))
	m.chosenUpdates.Set(updateUnfocused.Get(m.ownSettings()))
	c.problem.Set("")
	c.waiting = find
	c.open.Set(true)
	m.toFront() // which has the dialog
}

// tryEditor opens a script with the command in the dialog.
func (m *model) tryEditor() {
	find := m.code.waiting
	if find == nil {
		scripts := m.scripts.Get()
		if len(scripts) == 0 {
			m.code.problem.Set("Open a game with a script first.")
			return
		}
		find = func() (session.CodeLine, error) { return m.session().ScriptCode(scripts[0]) }
	}
	m.runEditor(m.code.text.Get(), find, func(err error) {
		m.code.problem.Set("")
		if err != nil {
			m.code.problem.Set(err.Error())
		}
	})
}

// keepSettings keeps what is in the dialog, which counts at once.
func (m *model) keepSettings() error {
	err := m.ownSettings().KeepInEveryGame(session.CodeCommand.To(m.code.text.Get()), updateUnfocused.To(m.chosenUpdates.Get()))
	m.followFocus()
	return err
}

func (m *model) saveSettings() {
	c := m.code
	if err := m.keepSettings(); err != nil {
		c.problem.Set(err.Error())
		return
	}
	c.open.Set(false)
	if c.waiting != nil && c.text.Get() != "" {
		m.openCode(c.waiting)
	}
}

// askToClearCache says how much that frees. The question closes the settings, so what was
// typed there is saved first.
func (m *model) askToClearCache() {
	m.report(m.keepSettings())
	size, err := m.cache.Size()
	if m.report(err); err != nil {
		return
	}
	m.questions.text.Set("This removes " + megabytes(size) + " of games that the editor has built. Those of an open editor stay.")
	m.ask(m.questions.clearing, m.clearCache)
}

func (m *model) clearCache() {
	freed, err := m.cache.Clear()
	m.report(err)
	m.note("Cleared " + megabytes(freed) + " from the build cache")
}

func megabytes(bytes int64) string { return fmt.Sprintf("%.1f MB", float64(bytes)/1e6) }

// clickHeader folds what is below a header, unless the click has only chosen the component or the section. A
// double click on the header of a script opens that, and leaves it folded or not as it was.
func (m *workbench) clickHeader(r row) {
	if double := m.clicks.isDouble(string(r.key)); double && r.script.IsSet() {
		if m.toggled {
			m.toggle(r.foldName())
		}
		m.openScript(r.script)
		return
	}
	chosen := m.onHeader != nil && m.onHeader(r)
	if r.kind == sectionRow {
		chosen = m.selectSection(r.tool, r.control)
	}
	if m.toggled = r.folded || !chosen; m.toggled {
		m.toggle(r.foldName())
	}
}

func settingsDialog(m *model) fluidui.Element {
	const id = "settings"
	c := m.code
	return fluidui.Dialog(
		fluidui.Text("Open scripts with this command").Weight(600),
		fluidui.Input().ID(id+"-command").AccessibleName("Command that opens scripts").Placeholder("code -g {file}:{line}").BindValue(c.text).Fluid(),
		fluidui.Text("{file}, {line}, {project} and {name}, the name of the game's folder, are filled in. An editor for the terminal needs the command that starts a terminal with it.").Muted(),
		fluidui.FlexRow(
			fluidui.Text("Update while not focused").Weight(600),
			fluidui.FlexRow().Grow(1),
			fluidui.Switch().ID(id+"-updates").AccessibleName("Update while not focused").BindChecked(m.chosenUpdates),
		).Align(fluidui.AlignCenter),
		fluidui.Button("Clear Build Cache…").ID(id+"-clear").Variant(fluidui.Outline).OnClick(m.askToClearCache).CloseTarget(id),
		fluidui.Text("").ID(id+"-problem").BindText(c.problem).Tone(fluidui.ToneDestructive),
		fluidui.FlexRow(
			fluidui.Button("Try It").ID(id+"-try").Variant(fluidui.Outline).OnClick(m.tryEditor),
			fluidui.FlexRow().Grow(1),
			fluidui.Button("Cancel").ID(id+"-cancel").Variant(fluidui.Outline).CloseTarget(id),
			fluidui.Button("Save").ID(id+"-save").OnClick(m.saveSettings),
		).Gap(2*space),
	).ID(id).Title("Settings").Description("For all games, on this computer.").BindOpen(c.open)
}
