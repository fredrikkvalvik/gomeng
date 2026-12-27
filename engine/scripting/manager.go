package scripting

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/fredrikkvalvik/gomeng/engine/api"
)

// Manager runs the scripts attached to entities and swaps in new versions
// when they change. Use it from the game loop's goroutine only.
type Manager struct {
	source   source
	host     Host
	attached []*attachment
}

// attachment is one script on one entity.
type attachment struct {
	id      int
	ctx     api.Context
	started bool
	failed  bool         // skipped until the next reload
	last    api.Snapshot // what to restore from if the script is not running
}

// source provides the scripts. Release builds have one that never changes.
type source interface {
	// load returns the first host.
	load() (Host, error)
	// poll reports a newer host, or why it could not be loaded. It returns
	// nil, nil when nothing changed, and never blocks.
	poll() (Host, error)
}

// NewManager starts the scripts of the game in dir. Release builds use
// compiled; dev builds ignore it and interpret the scripts directory in dir.
func NewManager(dir string, compiled Host) (*Manager, error) {
	src := newSource(dir, compiled)
	host, err := src.load()
	if err != nil {
		return nil, fmt.Errorf("load scripts: %w", err)
	}
	return &Manager{source: src, host: host}, nil
}

// Attach creates the named script for the entity behind ctx and sets its
// fields. The script starts at the next Update. The ID it returns is for Fields
// and SetField.
func (m *Manager) Attach(name string, fields []api.Field, ctx api.Context) (id int, err error) {
	a := &attachment{id: len(m.attached) + 1, ctx: ctx, last: api.Snapshot{Script: name, Fields: fields}}
	if err := m.host.Create(a.id, name); err != nil {
		return 0, err
	}
	for _, f := range fields {
		if err := m.host.SetField(a.id, f.Name, f.Value); err != nil {
			slog.Warn("script field not set", "script", name, "error", err)
		}
	}
	m.attached = append(m.attached, a)
	return a.id, nil
}

// Fields returns the exported fields of an attached script as they are now.
func (m *Manager) Fields(id int) ([]api.Field, error) { return m.host.Fields(id) }

// SetField changes one exported field of an attached script.
func (m *Manager) SetField(id int, name string, v api.Value) error {
	return m.host.SetField(id, name, v)
}

// Update runs every script once. A script that fails is reported and skipped
// until the next reload.
func (m *Manager) Update(dt float64) {
	for _, a := range m.attached {
		if !a.failed && !a.started {
			a.started = true
			if err := m.host.Start(a.id, a.ctx); err != nil {
				m.fail(a, "start", err)
			}
		}
		if a.failed {
			continue
		}
		if err := m.host.Update(a.id, a.ctx, dt); err != nil {
			m.fail(a, "update", err)
		}
	}
}

// Reload picks up changed scripts, if there are any. Call it every tick, also
// when the scripts are paused.
func (m *Manager) Reload() {
	switch next, err := m.source.poll(); {
	case err != nil:
		slog.Error("scripts not reloaded, keeping the old ones", "error", err)
	case next != nil:
		m.swap(next)
	}
}

// swap moves every script to the next host, with its fields and state.
func (m *Manager) swap(next Host) {
	for _, a := range m.attached {
		if snap, err := m.host.Save(a.id); err == nil {
			a.last = snap
		} else {
			slog.Warn("script not saved, using its last known state", "script", a.last.Script, "error", err)
		}
		warnings, err := next.Restore(a.id, a.last)
		for _, w := range warnings {
			slog.Warn("script changed", "detail", w)
		}
		a.failed = false
		if err != nil {
			m.fail(a, "restore", err)
		}
	}
	if old, ok := m.host.(io.Closer); ok {
		old.Close()
	}
	m.host = next
	slog.Info("scripts reloaded")
}

func (m *Manager) fail(a *attachment, during string, err error) {
	a.failed = true
	slog.Error("script failed", "script", a.last.Script, "during", during, "error", err)
}
