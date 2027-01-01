package ui

import (
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const loadingID elementID = "loading"

// The space for an error, which scrolls if it is longer. The lines are short enough to read.
const errorWidth, errorHeight = 720, 200

// loading is what lies over the scene while there is no picture of the game yet: what the
// editor is doing and for how long, or why there is no game.
type loading struct {
	m       *model
	shown   fluidui.Ref[bool]
	since   fluidui.Ref[time.Time] // when the step that it shows began, or zero if it shows none
	seconds *fluidui.Property[int] // since then

	mu    sync.Mutex // guards the field below
	timer *time.Timer
}

func newLoading(m *model) *loading {
	l := &loading{m: m, seconds: fluidui.NewProperty(0)}
	none := fluidui.Computed2(m.running, m.panel.hasPicture, func(running, picture bool) bool { return !running && !picture })
	l.shown = fluidui.Computed2(none, m.sceneInMiddle, func(none, scene bool) bool { return none && scene })
	l.since = fluidui.Computed2(l.shown, m.since, func(shown bool, since time.Time) time.Time {
		if !shown {
			return time.Time{}
		}
		return since
	})
	l.since.Watch(func(time.Time) { l.count() })
	return l
}

// count shows the seconds and comes back for the next one, but only while there is something to
// count: an editor that waits for its user draws nothing.
func (l *loading) count() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.timer != nil {
		l.timer.Stop()
	}
	since := l.since.Get()
	if since.IsZero() {
		return
	}
	passed := time.Since(since)
	whole := passed.Truncate(time.Second)
	l.seconds.Set(int(whole / time.Second))
	l.timer = time.AfterFunc(whole+time.Second-passed, l.count)
}

func (l *loading) element() fluidui.Element {
	m, edge := l.m, fluidui.Px(0)
	step := fluidui.Computed2(m.status, l.seconds, func(status string, seconds int) string { return fmt.Sprintf("%s %d s", status, seconds) })
	return fluidui.FlexColumn(
		fluidui.FlexRow(
			fluidui.NewSpinner(),
			fluidui.Text("").ID(string(loadingID+"/step")).BindText(step),
		).Gap(2*space).Align(fluidui.AlignCenter).BindVisible(fluidui.Computed(l.since, func(since time.Time) bool { return !since.IsZero() })),
		l.failure(),
	).ID(string(loadingID)).Padding(4*space).Align(fluidui.AlignCenter).Justify(fluidui.JustifyCenter).
		Absolute(edge, edge, edge, edge).BindVisible(l.shown)
}

// failure is there when the game has stopped, also if nothing went wrong.
func (l *loading) failure() fluidui.Element {
	m := l.m
	failed := fluidui.Computed(m.failed, func(text string) bool { return text != "" })
	return fluidui.FlexColumn(
		fluidui.Text("").ID(string(loadingID+"/stopped")).BindText(m.status).BindVisible(fluidui.Computed(failed, func(failed bool) bool { return !failed })),
		fluidui.ScrollArea(
			fluidui.FlexColumn(
				fluidui.Text("").ID(string(loadingID+"/problem")).BindText(m.failed).Tone(fluidui.ToneDestructive).WithFontFamily(fluidui.MonospaceFont),
			).Width(fluidui.Percent(100)).Padding(space),
		).ID(string(loadingID+"/problems")).Width(fluidui.Percent(100)).Height(fluidui.Px(errorHeight)).BindVisible(failed),
		fluidui.FlexRow(
			fluidui.Button("Try Again").ID(string(loadingID+"/again")).OnClick(m.run),
			m.codeButton(loadingID+"/code", m.failed),
		).Gap(2*space).Align(fluidui.AlignCenter).NoShrink(),
	).Gap(3 * space).Align(fluidui.AlignCenter).Width(fluidui.Percent(100)).MaxWidth(fluidui.Px(errorWidth)).MaxHeight(fluidui.Percent(100)).
		BindVisible(m.stopped)
}
