// Package scripting runs a game's scripts: interpreted in dev builds (build
// tag "dev"), compiled in release builds.
package scripting

import "github.com/fredrikkvalvik/gomeng/engine/api"

// Host is what the engine needs from script.Host. Release builds use
// *script.Host itself; dev builds use one that lives inside the interpreter.
type Host interface {
	Systems() ([]api.Loader, error)
	Names() ([]api.ScriptName, error)
	Create(id int, name api.ScriptName, ctx api.Context) error
	CreatePreview(id int, name api.ScriptName, ctx api.Context) error
	Remove(id int) error
	Stop(id int) error
	Start(id int) error
	Update(id int, dt float64) error
	Overlay(id int, lines api.Lines) error
	Settle(id int) error
	Post(entity api.EntityID, message any) error
	Handles(entity api.EntityID, message any) (bool, error)
	Assign() error
	Waiting() (int, error)
	Deliver() (warnings []string, err error)
	Receiving() (int, error)
	Drop() error
	Fields(id int) ([]api.Field, error)
	SetField(id int, name api.FieldName, v api.Value) error
	Types() (api.Types, error)
	LoadData(data []api.DataTable) error
	UseData() error
	RunTool(call api.ToolCall) (api.ToolAnswer, error)
	Save(id int) (api.Snapshot, error)
	Restore(id int, snap api.Snapshot, ctx api.Context) (warnings []string, err error)
}
