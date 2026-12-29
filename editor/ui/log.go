package ui

import (
	"fmt"
	"log/slog"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/fluidui"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

const (
	logID     = "log"
	logHeight = 170
)

// showLog takes over the lines of the log.
func (m *model) showLog(lines []session.LogLine) { m.logged.Set(lines) }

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

func (m *model) toggleLog() { m.logOpen.Set(!m.logOpen.Get()) }

func (m *model) toggleProblems() { m.onlyProblems.Set(!m.onlyProblems.Get()) }

func (m *model) clearLog() { m.emptyLog() }

func logPanel(m *model) fluidui.Element {
	// The list shows its own copy, so that followEnd can look where it is
	// scrolled to before new lines come in.
	rows := fluidui.NewProperty([]session.LogLine(nil))
	list := fluidui.List(rows, logRow).
		Key(func(line session.LogLine) string { return strconv.Itoa(line.Number) }).
		OnRow(func(line session.LogLine) error {
			if line.Entity != "" {
				m.selected.Set(line.Entity)
			}
			m.openNamed(line.Text)
			return nil
		}).ID(logID).Grow(1)
	return fluidui.FlexColumn(
		line(),
		fluidui.FlexRow(
			fluidui.Text("Log").Weight(600).Grow(1),
			fluidui.Text("Only problems").Muted(),
			fluidui.Switch().ID("log-problems").AccessibleName("Only problems").BindChecked(m.onlyProblems),
			iconButton("log-clear", "trash", "Clear the log", m.clearLog),
			iconButton("log-close", "x", "Close the log", m.toggleLog),
		).Gap(space).Padding(0, space, 0, 2*space).Align(fluidui.AlignCenter).NoShrink(),
		followEnd(list, m.shownLog, rows),
	).ID("log-panel").Height(fluidui.Px(logHeight)).NoShrink().BindVisible(m.logOpen)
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
		fluidui.Text(line.Script).FontSize(11).Muted().NoShrink(),
	).Gap(2 * space).Align(fluidui.AlignCenter)
}
