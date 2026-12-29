package api

// ToolType is a tool that a game has for a type, see script.RegisterTool.
type ToolType struct {
	ID   string // different for every tool
	Name string // for the user
}

// ToolCall asks a tool what it looks like, or lets it act first.
type ToolCall struct {
	Tool   string  // an ID
	Fields []Field // of the value that it is for; a missing one is what it starts with
	Kept   []Field // what the user has set its own controls to, by their ID
	Button string  // the ID of the button that was clicked, or empty
}

// ToolAnswer is what a tool has done, and what it looks like after that.
type ToolAnswer struct {
	Changed  []Field // of the value, only those that are different
	Data     []ToolEntry
	Controls []ToolControl
}

// ToolEntry is an entry of data that a tool has made or changed.
type ToolEntry struct {
	Table string
	DataEntry
}

// ToolControl is one row of a tool.
type ToolControl struct {
	ID    string // different for every control of a tool, with those of its groups and a slash before it
	Kind  ToolControlKind
	Label string
	// Path leads to the field of a ToolField: the names of fields and the indexes in lists.
	Path      []string
	Value     Value    // of a slider, a switch or a choice
	Low, High float64  // of a slider
	Choices   []string // of a choice
}

// ToolControlKind says what a ToolControl is.
type ToolControlKind int

// The kinds of controls.
const (
	ToolField ToolControlKind = iota + 1
	ToolSlider
	ToolSwitch
	ToolChoice
	ToolButton
	ToolText
	ToolGroup // the controls after it are in it if their ID begins with its own and a slash
)
