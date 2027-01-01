package ui

import (
	"fmt"
	"log/slog"
	"reflect"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/fredrikkvalvik/gomeng/editor/settings"
)

// Event is something that has happened in a window. It never says what to do: each listener
// decides what it means. What is a certain way is a property instead, and what somebody wants is
// a command.
type Event interface{ happened() }

// ProjectOpened is for when another game is in the editor. Its session is the one that counts
// already, and the windows that were about the last game are closed.
type ProjectOpened struct{ Settings settings.Settings }

func (ProjectOpened) happened() {}

// listener is a function that hears of events.
type listener struct {
	name funcName
	hear func(Event) error // does nothing for an event that is not for it
}

// funcName is what Go calls a function, for the log.
//
//gomeng:text
type funcName string

func nameOf(function any) funcName {
	name := runtime.FuncForPC(reflect.ValueOf(function).Pointer()).Name()
	return funcName(strings.TrimSuffix(name[strings.LastIndex(name, "/")+1:], "-fm")) // Go ends the name of a method with that
}

// quick is how long a listener may take: longer, and the window misses a frame.
const quick = 16 * time.Millisecond

// listen lets a function hear of one type of event, or of every event that has an interface. It is
// called on the thread of the window and must be quick: inBackground is for slow work. An error
// goes to the log.
func (m *workbench) listen[E Event](hear func(E) error) {
	m.listeners = append(m.listeners, listener{nameOf(hear), func(e Event) error {
		if e, ok := e.(E); ok {
			return hear(e)
		}
		return nil
	}})
}

// send tells the listeners of this window what has happened, one after another in the order in
// which they were added, and returns when all have heard it. Call it on the thread of the window.
func (m *workbench) send(e Event) {
	for _, l := range m.listeners {
		began := time.Now()
		if err := l.tell(e); err != nil {
			for line := range strings.Lines(err.Error()) { // errors.Join has one for each
				m.fault(fmt.Sprintf("%s (%s, %T)", strings.TrimSpace(line), l.name, e))
			}
		}
		if took := time.Since(began); took > quick {
			slog.Warn("slow listener", "name", l.name, "event", fmt.Sprintf("%T", e), "took", took)
		}
	}
}

// tell makes an error of a panic, so that the others still hear of the event.
func (l listener) tell(e Event) (err error) {
	defer func() {
		if p := recover(); p != nil {
			slog.Error("panic in a listener", "name", l.name, "stack", string(debug.Stack()))
			err = fmt.Errorf("panic: %v", p)
		}
	}()
	return l.hear(e)
}

// onThread does something on the thread of the window, or at once if that has not been shown yet.
// It does nothing if the window has closed.
func (m *workbench) onThread(do func()) {
	if ui := m.ui.Load(); ui != nil {
		ui.Post(do)
		return
	}
	do()
}

// inBackground does slow work in a goroutine, and then something with its result on the thread of
// the window. If the window has closed by then, or another project has opened, nobody wants to know
// the result any more.
func (m *workbench) inBackground[T any](work func() T, done func(T)) {
	project := m.current.Load()
	go func() {
		result := work()
		m.onThread(func() {
			if m.current.Load() == project {
				done(result)
			}
		})
	}()
}
