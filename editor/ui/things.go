package ui

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/session"
)

// kind says what something is that commands are about. It decides which commands there are.
type kind int

const (
	wholeWindow kind = iota // nothing in particular
	anEntity
	anEntry
	aRow       // of a list
	aReference // a row that refers to an entry
)

// thing is something that a command is about. Without its last part, it is the empty space
// where one can be added: the scene for an entity, the table for an entry, the list for a row.
type thing struct {
	kind kind
	at   session.Place // where it is; for a reference, what that refers to
	list rowList       // of a row
	key  string        // of a row
}

// rowList is a list whose rows the user can change: one in the inspector, or the animations of
// a sheet. Its methods get the key of a row.
type rowList interface {
	whyReadOnly() string // or nothing
	add()
	duplicate(key string)
	remove(key string)
	move(key string, by int)
}

func canAddRow(of thing) error {
	if why := of.list.whyReadOnly(); why != "" {
		return errors.New("the list is read-only: " + why)
	}
	return nil
}

func isRow(of thing) error {
	if of.key == "" {
		return errors.New("select something in the list first")
	}
	return nil
}

func canEditRow(of thing) error { return cmp.Or(canAddRow(of), isRow(of)) }

// entity returns the thing for an entity of the open scene, by its ID.
func (m *model) entity(id string) thing {
	of := thing{kind: anEntity, at: session.Place{Scene: m.sceneFile.Get()}}
	if m.entityIndex(id) >= 0 {
		of.at.Entity = id
	}
	return of
}

func (m *model) entityIndex(id string) int {
	return slices.IndexFunc(m.entities.Get(), func(e session.Entity) bool { return e.ID == id })
}

func (m *model) canAddEntity(thing) error {
	if !m.hasScene.Get() {
		return errors.New("open a project first")
	}
	return nil
}

func (m *model) canEditEntity(of thing) error {
	i := m.entityIndex(of.at.Entity)
	if i < 0 {
		return errors.New("select an entity first")
	}
	if e := m.entities.Get()[i]; e.Running {
		return fmt.Errorf("%s is only in the running game", e.Name)
	}
	return nil
}

// entryOf returns the thing for an entry of a table.
func (m *model) entryOf(table, key string) thing {
	of := thing{kind: anEntry, at: session.Place{Table: table}}
	if entryIndex(m.tableNamed(table), key) >= 0 {
		of.at.Key = key
	}
	return of
}

func (m *model) canAddEntry(of thing) error {
	if t := m.tableNamed(of.at.Table); t.ReadOnly != "" {
		return fmt.Errorf("%s is read-only: %s", t.Name, t.ReadOnly)
	}
	return nil
}

func (m *model) canEditEntry(of thing) error {
	if by := m.tableNamed(of.at.Table).Locked[of.at.Key]; by != "" {
		return fmt.Errorf("%s belongs to %s", of.at.Key, by)
	}
	if err := m.canAddEntry(of); err != nil {
		return err
	}
	if of.at.Key == "" {
		return errors.New("select an entry first")
	}
	return nil
}
