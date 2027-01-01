package session

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/protocol"
)

const (
	// logLimit is how many lines a Log keeps.
	logLimit = 1000
	// logInterval is how long new lines wait for others, so that a script that
	// logs in every update does not keep the window busy.
	logInterval = 50 * time.Millisecond
)

// LogLine is a line in the log.
type LogLine struct {
	Number int // counts up, also when old lines are gone
	Time   time.Time
	Level  slog.Level
	Text   string
	Script api.ScriptName // the one it is from, if it is from one
	Entity api.EntityID   // the one it is about, if it is about one
}

// Log has the latest lines that games have logged or printed. It lives longer
// than a game. The methods can be used from any goroutine.
type Log struct {
	changed   func([]LogLine)
	notifying sync.Mutex // held while calling changed, so calls arrive in order

	mu     sync.Mutex // guards the fields below
	lines  []LogLine
	last   int
	coming bool // changed will be called
}

// NewLog returns an empty log. It calls changed, one call at a time, with all
// lines when there are new ones.
func NewLog(changed func([]LogLine)) *Log { return &Log{changed: changed} }

// Clear removes all lines.
func (l *Log) Clear() {
	l.mu.Lock()
	l.lines = nil
	l.mu.Unlock()
	l.show()
}

// Note adds a line about something that the editor has done.
func (l *Log) Note(text string) { l.add(LogLine{Time: time.Now(), Level: slog.LevelInfo, Text: text}) }

// warn is Note for something that does not work.
func (l *Log) warn(text string) { l.add(LogLine{Time: time.Now(), Level: slog.LevelWarn, Text: text}) }

// Fault adds a line about something that is wrong in the editor itself, and passes it on to the
// terminal.
func (l *Log) Fault(text string) {
	l.add(LogLine{Time: time.Now(), Level: slog.LevelError, Text: text})
	slog.Error(text)
}

// add puts a line at the end, or several if its text has more than one.
func (l *Log) add(line LogLine) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for text := range strings.Lines(line.Text) {
		l.last++
		line.Number, line.Text = l.last, strings.TrimRight(text, "\r\n")
		l.lines = append(l.lines, line)
	}
	if extra := len(l.lines) - logLimit; extra > 0 {
		l.lines = slices.Delete(l.lines, 0, extra)
	}
	if !l.coming {
		l.coming = true
		time.AfterFunc(logInterval, l.show)
	}
}

func (l *Log) show() {
	l.notifying.Lock()
	defer l.notifying.Unlock()
	l.mu.Lock()
	l.coming = false
	lines := slices.Clone(l.lines)
	l.mu.Unlock()
	l.changed(lines)
}

// take adds what a game has logged, and passes it on to the terminal.
func (l *Log) take(m protocol.Log) {
	l.add(LogLine{Time: m.Time, Level: m.Level, Text: m.Text, Script: m.Script, Entity: m.Entity})
	var from []any
	if m.Script.IsSet() {
		from = append(from, "script", m.Script)
	}
	if m.Entity.IsSet() {
		from = append(from, "entity", m.Entity)
	}
	slog.Log(context.Background(), m.Level, m.Text, from...)
}

// output returns a writer for what a game prints. Every line goes to the log
// with this level, and everything goes to the terminal too.
func (l *Log) output(level slog.Level, terminal io.Writer) *logWriter {
	return &logWriter{log: l, level: level, terminal: terminal}
}

type logWriter struct {
	log      *Log
	level    slog.Level
	terminal io.Writer
	rest     []byte // a line that has not ended yet
}

func (w *logWriter) Write(p []byte) (int, error) {
	w.rest = append(w.rest, p...)
	if end := bytes.LastIndexByte(w.rest, '\n') + 1; end > 0 {
		w.add(w.rest[:end])
		w.rest = slices.Clone(w.rest[end:])
	}
	return w.terminal.Write(p)
}

// flush adds a last line that did not end.
func (w *logWriter) flush() {
	w.add(w.rest)
	w.rest = nil
}

func (w *logWriter) add(text []byte) {
	w.log.add(LogLine{Time: time.Now(), Level: w.level, Text: string(text)})
}
