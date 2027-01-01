package ui

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

const (
	logView viewName = "log"

	logID       elementID = "log-lines"
	clearLogID  elementID = "log-clear"
	problemsID  elementID = "log-problems"
	logButtonID elementID = "log-button"
)

// addLog adds the log to the main window: a panel, and a button for that in the status bar.
func addLog(m *model) {
	addLogPanel(m.workbench, m)
	m.addToBar(statusBarEnd, func() []fluidui.Element {
		return []fluidui.Element{fluidui.Button("").ID(string(logButtonID)).BindText(m.log.title).Variant(fluidui.Ghost).Height(fluidui.Px(rowHeight)).
			OnClick(func() { m.panels.toggleView(logView) }).BindVisible(m.hasProject)}
	})
}

// addLogPanel is all that the workbenches of a game have of the log. main has the entities that
// its lines are about.
func addLogPanel(w *workbench, main *model) {
	w.addPanel(panelView{
		name: logView, title: "Log", home: bottomPanel,
		controls: func() []fluidui.Element { return logControls(w.log) },
		content:  func(*fluidui.UI) fluidui.Element { return logList(main) },
	})
}

// shownLog is what the windows show of the log: all of them the same.
type shownLog struct {
	lines        *fluidui.Property[[]session.LogLine]
	title        fluidui.Ref[string]
	onlyProblems *fluidui.Property[bool]
	shown        fluidui.Ref[[]session.LogLine] // what is left of the lines then
	clear        func()
}

func newShownLog() *shownLog {
	l := &shownLog{lines: fluidui.NewProperty([]session.LogLine(nil)), onlyProblems: fluidui.NewProperty(false)}
	l.title = fluidui.Computed(l.lines, logTitle)
	l.shown = fluidui.Computed2(l.lines, l.onlyProblems, filterLog)
	return l
}

func isProblem(line session.LogLine) bool { return line.Level >= slog.LevelWarn }

// filterLog leaves out what is not a problem, if only problems should show.
func filterLog(lines []session.LogLine, onlyProblems bool) []session.LogLine {
	if !onlyProblems {
		return lines
	}
	var problems []session.LogLine
	for _, line := range lines {
		if isProblem(line) {
			problems = append(problems, line)
		}
	}
	return problems
}

// logTitle is the text of the button that opens the log. It counts errors only,
// because a crash is one of those and hundreds of other lines.
func logTitle(lines []session.LogLine) string {
	errors := 0
	for _, line := range lines {
		if line.Level >= slog.LevelError {
			errors++
		}
	}
	switch errors {
	case 0:
		return "Log"
	case 1:
		return "Log: 1 error"
	default:
		return fmt.Sprintf("Log: %d errors", errors)
	}
}

func logControls(l *shownLog) []fluidui.Element {
	return []fluidui.Element{
		fluidui.Text("Only problems").Muted().Truncate(),
		fluidui.Switch().ID(string(problemsID)).AccessibleName("Only problems").BindChecked(l.onlyProblems),
		iconButton(clearLogID, lucide.Trash, "Clear the log", l.clear),
	}
}

func logList(m *model) fluidui.Element {
	// The list shows its own copy, so that followEnd can look where it is
	// scrolled to before new lines come in.
	rows := fluidui.NewProperty([]session.LogLine(nil))
	list := fluidui.List(rows, logRow).
		Key(func(line session.LogLine) string { return strconv.Itoa(line.Number) }).
		OnRow(func(line session.LogLine) error {
			if line.Entity.IsSet() {
				m.selected.Set(line.Entity)
				m.toFront() // the log can be in the workbench of an entry
			}
			m.openNamed(line.Text)
			return nil
		}).ID(string(logID)).Grow(1)
	return followEnd(list, m.log.shown, rows)
}

// followEnd gives a list the lines, in rows. If it shows the end, it keeps
// doing so.
func followEnd(list fluidui.Element, lines fluidui.Ref[[]session.LogLine], rows *fluidui.Property[[]session.LogLine]) fluidui.Element {
	atEnd := func(w *fluidui.Widget) bool { return w.ScrollY+w.Bounds.H >= w.ContentHeight-rowHeight }
	goToEnd := false
	list = bind(list, lines, fluidui.Target[[]session.LogLine]{
		Name: "log", OneWay: true,
		Apply: func(_ *fluidui.UI, w *fluidui.Widget, lines []session.LogLine) error {
			goToEnd = goToEnd || atEnd(w)
			rows.Set(lines)
			return nil
		},
	})
	return list.WithBeforeLayout(func(ui *fluidui.UI, w *fluidui.Widget) {
		if !goToEnd {
			return
		}
		ui.Post(func() { // after this layout, which measures the new rows
			_ = ui.ScrollTo(w.ID, 0, w.ContentHeight) // it stops at the end
			goToEnd = w.ContentHeight == 0 && len(rows.Get()) > 0
		})
	})
}

func logRow(line session.LogLine) fluidui.Element {
	text := fluidui.Text(line.Text).FontSize(11).Truncate().Grow(1)
	switch {
	case line.Level >= slog.LevelError:
		text = text.Tone(fluidui.ToneDestructive)
	case isProblem(line):
		text = text.Tone(fluidui.ToneWarning)
	}
	return fluidui.FlexRow(
		fluidui.Text(line.Time.Format("15:04:05")).FontSize(11).Muted().NoShrink(),
		text,
		fluidui.Text(string(line.Script)).FontSize(11).Muted().NoShrink(),
	).Gap(2 * space).Align(fluidui.AlignCenter)
}
