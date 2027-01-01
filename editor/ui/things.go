package ui

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/fredrikkvalvik/gomeng/editor/session"
	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/data"
	"github.com/fredrikkvalvik/gomeng/engine/filekind"
)

// kind says what something is that commands are about. It decides which commands there are.
type kind int

const (
	wholeWindow kind = iota // nothing in particular
	anEntity
	anEntry
	aRow       // of a list
	aReference // a row that refers to an entry
	aField     // of an entry, in the inspector
	aTable
	aScene
	aTemplate
	someScenes    // the heading of the scenes in the project, or a group of them
	someTemplates // the same for templates
	aFile         // that a field can refer to
	theProject    // below everything in it
	inert         // a script or something else that has no commands
)

// thing is something that a command is about. Without its last part, it is the empty space
// where one can be added: the scene for an entity, the table for an entry, the list for a row.
type thing struct {
	kind  kind
	at    session.Place // where it is; for a reference, what that refers to
	list  rowList       // of a row
	row   api.EntryKey  // the one of the list
	node  string        // the ID of a heading or group in the project
	field *field        // that it is
	file  asset         // that it is
}

// target returns what fields have for a thing. It has no name for what no field refers to.
func (of thing) target() data.Target {
	switch of.kind {
	case aFile:
		return data.Target{Kind: of.file.kind, Name: of.file.name}
	case anEntity, anEntry, aReference, aScene, aTemplate:
		return session.TargetAt(of.at)
	default:
	}
	return data.Target{}
}

// rowList is a list whose rows the user can change: one in the inspector, or the animations of
// a sheet. Its methods get the key of a row.
type rowList interface {
	whyReadOnly() string // or nothing
	add()
	duplicate(key api.EntryKey)
	remove(key api.EntryKey)
	move(key api.EntryKey, by int)
}

func canAddRow(of thing) error {
	if why := of.list.whyReadOnly(); why != "" {
		return errors.New("the list is read-only: " + why)
	}
	return nil
}

func isRow(of thing) error {
	if !of.row.IsSet() {
		return errors.New("select something in the list first")
	}
	return nil
}

func canEditRow(of thing) error { return cmp.Or(canAddRow(of), isRow(of)) }

func hasValue(of thing) error {
	if of.field.missing.Get() {
		return fmt.Errorf("%s has what it starts with already", of.field.name)
	}
	return nil
}

// thingAt returns what is at a place.
func (m *model) thingAt(at session.Place) thing {
	switch {
	case at.Key.IsSet() || at.Table == api.SettingsTable:
		return m.entryOf(at.DataID)
	case at.Table.IsSet():
		return thing{kind: aTable, at: at}
	case at.Entity.IsSet():
		return m.entity(at.Entity)
	case isTemplate(at.Scene):
		return thing{kind: aTemplate, at: at}
	}
	return thing{kind: aScene, at: at}
}

// entity returns the thing for an entity of the open scene.
func (m *model) entity(id api.EntityID) thing {
	of := thing{kind: anEntity, at: session.Place{Scene: m.sceneFile.Get()}}
	if m.entityIndex(id) >= 0 {
		of.at.Entity = id
	}
	return of
}

func (m *model) entityIndex(id api.EntityID) int {
	return slices.IndexFunc(m.entities.Get(), func(e session.Entity) bool { return e.ID == id })
}

// isOpen is for what only needs a project.
func (m *model) isOpen(thing) error {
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
func (m *model) entryOf(id api.DataID) thing {
	if id.Table == api.SettingsTable {
		return thing{kind: inert, at: gameSettings} // a game has them once, so there is nothing to add or delete
	}
	of := thing{kind: anEntry, at: session.Place{Table: id.Table}}
	if entryIndex(m.tableNamed(id.Table), id.Key) >= 0 {
		of.at.Key = id.Key
	}
	return of
}

// gameSettings is where the settings of the game are.
var gameSettings = session.Place{Table: api.SettingsTable, Key: api.SettingsKey}

// canHaveRole says if a scene can become the start scene or the global one.
func (m *model) canHaveRole(of thing) error {
	switch p := m.project.Get(); of.at.Scene {
	case p.start:
		return fmt.Errorf("the game starts with %s", filekind.NameOf(of.at.Scene))
	case p.global:
		return fmt.Errorf("%s is the global scene", filekind.NameOf(of.at.Scene))
	default:
		return nil
	}
}

// giveRole puts a scene in a field of the settings.
func (m *model) giveRole(field api.FieldName) func(of thing) {
	return func(of thing) {
		_ = m.setEntryField(gameSettings, field, api.Value{Kind: api.KindString, String: filekind.NameOf(of.at.Scene)}) // it shows the error
	}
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
	return m.isEntry(of)
}

func (m *model) isEntry(of thing) error {
	if !of.at.Key.IsSet() {
		return errors.New("select an entry first")
	}
	return nil
}
