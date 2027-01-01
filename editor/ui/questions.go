package ui

import (
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// questions are the dialogs that the user has to answer before something goes on. Each is open or
// not. What is for the UI thread only says so.
type questions struct {
	leaving  *fluidui.Property[bool]   // about unsaved edits; next has what comes after
	conflict *fluidui.Property[bool]   // about files that something else has changed
	goesOn   bool                      // keeping the edits in a conflict ends what leaving has asked about; for the UI thread only
	renaming *fluidui.Property[bool]   // what else changes; next does it
	copying  *fluidui.Property[bool]   // whether to copy the parts too
	clearing *fluidui.Property[bool]   // whether to clear the build cache
	text     *fluidui.Property[string] // what those three say
	share    func()                    // the other answer to copying, for the UI thread only
	next     func()                    // what to do after the answer; the mu of the workbench guards it
}

func newQuestions() questions {
	return questions{
		leaving: fluidui.NewProperty(false), conflict: fluidui.NewProperty(false), renaming: fluidui.NewProperty(false),
		copying: fluidui.NewProperty(false), clearing: fluidui.NewProperty(false), text: fluidui.NewProperty(""),
	}
}

// open returns what says of each question if it is open.
func (q *questions) open() []fluidui.Ref[bool] {
	return []fluidui.Ref[bool]{q.leaving, q.conflict, q.renaming, q.copying, q.clearing}
}

// save writes everything that has changed, and first counts what the user is
// typing. It reports false if that failed or needs a decision.
func (m *model) save() bool {
	if !m.finishAllTyping() {
		return false
	}
	m.questions.goesOn = false
	err := m.session().Save(false)
	if err != nil {
		m.toFront() // which asks or says what is wrong
	}
	if errors.Is(err, session.ErrChangedOnDisk) {
		m.questions.conflict.Set(true)
		return false
	}
	m.report(err)
	return err == nil
}

// enumerate puts names in a sentence. A dialog has no room for very many, and it has
// no lines of its own for them.
func enumerate(names []string) string {
	const most = 8
	if more := len(names) - most; more > 1 {
		names = append(slices.Clone(names[:most]), strconv.Itoa(more)+" more")
	}
	last := len(names) - 1
	if last == 0 {
		return names[0]
	}
	return strings.Join(names[:last], "; ") + " and " + names[last]
}

// mayLeave says if the editor can close now, and closes the other windows. If not, it asks the
// user, and the answer closes it.
func (m *model) mayLeave() bool {
	typing := slices.ContainsFunc(m.workbenches(), func(w *workbench) bool { return w.inField.Load() || w.typingInCell() })
	if m.left.Load() || !m.unsaved.Get() && !typing && !m.tree.renaming.Get().IsSet() {
		m.closeWindows()
		return true
	}
	// What is being typed only counts on the UI thread, and may be the only edit.
	m.ui.Load().Post(func() {
		m.toFront()
		m.afterSaving(m.leave)
	})
	return false
}

// afterSaving does something that would lose unsaved edits. If there are any, the user
// decides about them first.
func (m *model) afterSaving(next func()) {
	if !m.finishAllTyping() {
		return
	}
	if m.unsaved.Get() {
		m.askToSave(next)
		return
	}
	next()
}

func (m *model) askToSave(next func()) { m.ask(m.questions.leaving, next) }

// ask opens a question. The answer can be to do what is next. An open finder is back after it.
func (m *model) ask(question *fluidui.Property[bool], next func()) {
	m.mu.Lock()
	m.questions.next = next
	m.mu.Unlock()
	if m.finder.open.Get() {
		m.finder.stepAside(question)
		return
	}
	question.Set(true)
}

// goOn does what ask was waiting to do.
func (m *model) goOn() {
	m.mu.Lock()
	next := m.questions.next
	m.mu.Unlock()
	next()
}

func (m *model) leave() {
	m.left.Store(true)
	m.quit()
}

// addDialog adds a dialog of a feature to the main window. While it is open, nothing else there gets
// keys or commands.
func (m *model) addDialog(open fluidui.Ref[bool], element func() fluidui.Element) {
	m.dialogs = append(m.dialogs, open)
	m.addedDialogs = append(m.addedDialogs, element)
}

// dialogs are those of the main window: those of features, the questions, and what other files have.
func dialogs(m *model) (all []fluidui.Element) {
	const (
		leavingID  elementID = "leaving"
		conflictID elementID = "conflict"
		renamingID elementID = "renaming"
		copyingID  elementID = "copying"
		clearingID elementID = "clearing"
	)
	question := func(id elementID, title, text string, open *fluidui.Property[bool], answers ...fluidui.Element) fluidui.Element {
		dialogID, cancelID := string(id), string(id+"-cancel")
		cancel := fluidui.Button("Cancel").ID(cancelID).Variant(fluidui.Outline).CloseTarget(dialogID)
		row := []fluidui.Element{cancel}
		for _, answer := range answers {
			row = append(row, answer.CloseTarget(dialogID))
		}
		return fluidui.AlertDialog(fluidui.FlexRow(row...).Gap(2 * space).Justify(fluidui.JustifyEnd)).
			ID(dialogID).Title(title).Description(text).CancelID(cancelID).BindOpen(open)
	}
	for _, element := range m.addedDialogs {
		all = append(all, element())
	}
	q := &m.questions
	return append(all,
		newProjectDialog(m),
		settingsDialog(m),
		finderDialog(m),
		componentPickerDialog(m),
		question(leavingID, "Save your edits?", "Some of them are not saved yet, and would be lost.", q.leaving,
			fluidui.Button("Don't save").ID(string(leavingID+"-discard")).Variant(fluidui.Destructive).OnClick(m.goOn),
			fluidui.Button("Save").ID(string(leavingID+"-save")).OnClick(func() {
				if m.save() {
					m.goOn()
				} else {
					q.goesOn = q.conflict.Get()
				}
			})),
		question(conflictID, "Files have changed on disk", "Something else has changed what you have edited too. Loading a file ends your edits to it. Edits to other files stay.", q.conflict,
			fluidui.Button("Load from disk").ID(string(conflictID+"-load")).Variant(fluidui.Destructive).OnClick(func() { m.report(m.session().Revert()) }),
			fluidui.Button("Keep my edits").ID(string(conflictID+"-replace")).OnClick(func() {
				err := m.session().Save(true)
				if m.report(err); err == nil && q.goesOn {
					m.goOn()
				}
			})),
		question(renamingID, "Rename everywhere?", "", q.renaming,
			fluidui.Button("Rename").ID(string(renamingID+"-go")).OnClick(m.goOn)).BindDescription(q.text),
		question(copyingID, "Copy what belongs to it too?", "", q.copying,
			fluidui.Button("Share").ID(string(copyingID+"-share")).Variant(fluidui.Outline).OnClick(func() { q.share() }),
			fluidui.Button("Copy too").ID(string(copyingID+"-go")).OnClick(m.goOn)).BindDescription(q.text),
		question(clearingID, "Clear the build cache?", "", q.clearing,
			fluidui.Button("Clear").ID(string(clearingID+"-go")).Variant(fluidui.Destructive).OnClick(m.goOn)).BindDescription(q.text),
	)
}
