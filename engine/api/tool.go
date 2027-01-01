package api

// ToolType is a tool that a game has for a type, see script.RegisterTool.
type ToolType struct {
	ID   string // different for every tool
	Name string // for the user
}

// WorkbenchType is a window that a game has for the entries of a type of data, see
// script.RegisterWorkbench. All its modes and panels are one tool.
type WorkbenchType struct {
	ToolType
	Modes    []string // what the pointer can be for on the surface; one is in use
	Panels   []string
	Commands []CommandType
}

// DeleteCommand is the name of the command that the key Delete runs.
const DeleteCommand = "Delete"

// CommandType is something that the user can do in a workbench from the menu bar.
type CommandType struct {
	Name     string
	Shortcut Shortcut
}

// Shortcut is what the user presses for a command, together with the main key of the system for
// shortcuts: Command on macOS, and Ctrl on Linux and Windows.
type Shortcut struct {
	Key   string // a letter from A to Z or a digit, as it is on the keyboard; empty for no shortcut
	Shift bool
}

// ToolCall asks a tool what it looks like, or lets it act first.
type ToolCall struct {
	Tool   string  // an ID
	Key    string  // of the entry that it is used on, or empty
	Fields []Field // of the value that it is for; a missing one is what it starts with
	Kept   []Field // what the user has set its own controls to, by their ID
	// Remembered is what the editor has for script.Remember, by name.
	Remembered []Field
	Act        ToolAct // what the user has done with it, if anything
	Mode       string  // the one of a workbench that is in use; another name means the first

	Selected []string        // the names of the handles and spots that are, also of some that are gone
	In3D     bool            // the places below are in 3D
	Handles  []PreviewHandle // those of the preview that it works in
	Children []ToolChild     // what is right under the entity that it works on
}

// ToolAct is something that the user does with a tool.
type ToolAct struct {
	Kind ToolActKind
	ID   string // of the control or the mark, or the name of the command; empty for a stroke, and when all that is selected goes
	// Places is where a mark was dragged to, where a line was clicked, or the way of a stroke.
	Places []Vec3
	By     Vec3 // how far a handle was dragged. All that are selected move with it.
	// Right and Up are where those are for the user during a drag, each with a length of 1.
	Right, Up Vec3
	// Of a stroke: the names of what is under its start and its end, or empty, and if it goes
	// on. While it does, the answer is only shown.
	From, To string
	GoesOn   bool
}

// ToolActKind says what a ToolAct is.
type ToolActKind int

// The kinds of acts.
const (
	ToolClick   ToolActKind = iota + 1 // on a button, or twice on a line
	ToolDrag                           // of a handle
	ToolDelete                         // of the selected handles
	ToolStroke                         // a drag that is not on a handle
	ToolCommand                        // of a workbench
)

// ToolChild is an entity under the one that a tool works on.
type ToolChild struct {
	ID       EntityID
	Name     string
	Template TemplateRef // empty if it was not placed with one
	Place    Vec3        // relative to that entity; without a Z in 2D
}

// ToolAnswer is what a tool has done, and what it looks like after that.
type ToolAnswer struct {
	Changed    []Field // of the value, only those that are different
	Data       []ToolEntry
	Remembered []Field // only what is different
	Controls   []ToolControl

	Spawn  []ToolChild // with a Template and a Place; they get their IDs later
	Move   []ToolChild // with an ID and a Place
	Remove []EntityID
	Marks  []ToolMark
	// Selected is what is selected now, if the tool Selects something else than before.
	Selected []string
	Selects  bool
	Stroke   bool    // it uses what the pointer draws
	Brush    float64 // how large a circle to show around the pointer for that, or 0
}

// ToolMark is something that a tool shows in the scene or the preview.
type ToolMark struct {
	ID     string // begins with those of its groups, as that of a control; of dots it is only that
	Name   string // of a handle and a spot: the same without the mode or the panel that it is in
	Kind   ToolMarkKind
	Label  string
	Points []Vec3 // one for a handle; if there is a Plane, their X and Y on that
	Plane  *Plane // what a handle moves on, or nil if it can go anywhere, and what a line is on
	Square bool   // how a handle looks
	Turns  bool   // a handle is for its direction from the Middle of the Plane, see TurnStep
	Along  bool   // a handle goes only along the X of the Plane, which then needs no Y
}

// ToolMarkKind says what a ToolMark is.
type ToolMarkKind int

// The kinds of marks.
const (
	ToolHandle ToolMarkKind = iota + 1
	ToolLine
	ToolDots
	ToolSpot // something that a stroke can begin or end at
)

// TurnStep returns the steps in degrees at which something stops that the user turns: the closer
// the pointer is to the middle, the larger they are. away is that distance, compared with the one
// of what the user drags. Outside of the TurnZones it is 1.
func TurnStep(away float64) float64 {
	for _, zone := range TurnZones {
		if away <= zone.Until {
			return zone.Step
		}
	}
	return 1
}

// TurnZones are the steps of TurnStep, from the middle.
var TurnZones = []struct{ Until, Step float64 }{{0.35, 90}, {0.8, 15}, {1.2, 5}}

// Plane is a flat surface with its own coordinates. In 2D, everything has a Z of 0.
type Plane struct {
	Middle Vec3 // where X and Y are 0
	X, Y   Vec3 // where a step of 1 goes, from the Middle
	// Facing means that the plane always faces the user. X and Y are then not in the world: their
	// own X goes to the right for the user, and their Y up. Only the editor knows where that is, so
	// At and Steps are of no use before Seen.
	Facing bool
}

// Seen returns the plane in the world, given where right and up are for the user.
func (p Plane) Seen(right, up Vec3) Plane {
	if !p.Facing {
		return p
	}
	in := func(way Vec3) Vec3 { return right.Mul(way.X).Add(up.Mul(way.Y)) }
	return Plane{Middle: p.Middle, X: in(p.X), Y: in(p.Y)}
}

// At returns the place that is x steps along X and y steps along Y.
func (p Plane) At(x, y float64) Vec3 { return p.Middle.Add(p.X.Mul(x)).Add(p.Y.Mul(y)) }

// Steps returns how many steps along X and Y come closest to a way, or false if X and Y are on
// one line.
func (p Plane) Steps(way Vec3) (x, y float64, ok bool) {
	xx, xy, yy := p.X.Dot(p.X), p.X.Dot(p.Y), p.Y.Dot(p.Y)
	size := xx*yy - xy*xy
	if !(size > 1e-9*xx*yy) {
		return 0, 0, false
	}
	alongX, alongY := way.Dot(p.X), way.Dot(p.Y)
	return (alongX*yy - alongY*xy) / size, (alongY*xx - alongX*xy) / size, true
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
	// Panel is the one of a workbench that it is in; its ID begins with that and a slash. That of
	// a mode is empty.
	Panel string
	// Path leads to the field of a ToolField: the names of fields and the indexes in lists.
	Path []string
	// Remembered is a name in ToolCall.Remembered if the ToolField is in that and not in the
	// value of the tool. Then Value is all of it, and Shape and In are those of the field: see
	// FieldShape.
	Remembered string
	Shape      Shape
	In         string
	Name       string   // what a ToolRow selects: the same as in a ToolMark
	Value      Value    // of a slider, a switch or a choice; for a ToolRow, if it is selected
	Low, High  float64  // of a slider
	Choices    []string // of a choice
	Folded     bool     // of a ToolGroup: at first only its title shows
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
	ToolMenu    // does something when one of its Choices is picked: a ToolClick on its ID, a slash and that
	ToolGroup   // the controls after it are in it if their ID begins with its own and a slash
	ToolProblem // what is wrong with a panel, which may have some of its controls before that
	ToolRow     // selects its Name, which only the editor knows of: it is no ToolAct
)
