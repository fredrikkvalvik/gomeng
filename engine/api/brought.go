package api

import "reflect"

// Brought is what compiled packages have registered besides systems and components. The
// scripts of a dev build have a package script of their own, which takes it over before any
// script registers something. So there is nothing to take over in a release build.
type Brought struct {
	Data   []BroughtData
	Blocks []BroughtBlock

	Tools       []BroughtTool
	Workbenches []BroughtWorkbench
	Previews    []BroughtPreview

	// Scripts has the names of scripts. Such a package cannot have any, so the game does not
	// start.
	Scripts []string
}

// BroughtData is a type of data.
type BroughtData struct {
	Name string
	Type reflect.Type
	// Fresh returns what an entry begins with, and Entry makes one of what a file says.
	Fresh func() ([]Field, error)
	Entry func(fields []Field) (any, error)
}

// BroughtBlock is a kind of block.
type BroughtBlock struct {
	Name  string
	Type  reflect.Type
	Fresh func() any // returns a pointer
}

// BroughtTool is a tool for a type.
type BroughtTool struct {
	ToolType
	Of  reflect.Type
	Run func(ToolCall) (ToolAnswer, error)
}

// BroughtWorkbench is the workbench of a type of data.
type BroughtWorkbench struct {
	WorkbenchType
	Of  reflect.Type
	Run func(ToolCall) (ToolAnswer, error)
}

// BroughtPreview is the preview of a type of data. Start is called for each one that is shown,
// with the entity of its script.
type BroughtPreview struct {
	Of    reflect.Type
	Start func(Context) PreviewRun
}

// PreviewRun lets a preview begin, the first time, and then go on by dt seconds. It gets the
// fields of the PreviewScript, and returns what they are after that.
type PreviewRun func(dt float64, fields []Field) []Field

// FromPackages returns what there is to take over: nothing, except for interpreted code, which
// gets another function.
func FromPackages() Brought { return Brought{} }

// GameData has the data of one game as values of their Go types.
type GameData struct {
	Tables map[string]Entries // by the name of the type; nil until the data is loaded
}

// Entries is all data of one type.
type Entries struct {
	ByKey map[string]any
	Keys  []string // in the order of the file
}

var dataInUse = &GameData{}

// DataInUse returns the data that references find now, in scripts and in compiled packages.
func DataInUse() *GameData { return dataInUse }

// UseData makes references find other data. Only scripting.Manager decides that.
func UseData(d *GameData) { dataInUse = d }
