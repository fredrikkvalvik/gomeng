package ui_test

import (
	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The projects that tests open, and the scripts and data of all of them. A test that needs
// something more adds a file with With.

// yard has two sprites that do not touch, 32 pixels wide, and a table of towers.
var yard = editortest.Project{
	"assets/box.png": editortest.Image(32, 32),
	"scenes/main.toml": `format = 1

[[entity]]
id = "square"
name = "Square"
position = [100.0, 100.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"

[[entity.component]]
type = "Script"
name = "Walker"
fields = { Speed = 2.0 }

[[entity]]
id = "other"
name = "Other"
position = [300.0, 200.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
	"data/towers.toml": `format = 1

[[entry]]
key = "archer"
cost = 50
range = 2.5

[[entry]]
key = "cannon"
cost = 120
range = 1.5
`,
}

// Walker is a script with a field of each simple kind.
type Walker struct {
	Speed float64
	Steps int
	Loud  bool
	Says  string
}

func (w *Walker) ScriptName() string             { return "Walker" }
func (w *Walker) Update(script.Context, float64) {}

// Tower is an entry of the table towers.
type Tower struct {
	Cost  int
	Range float64
}

func init() {
	script.Register(func() script.Script { return &Walker{Speed: 1, Says: "hello"} })
	script.RegisterData("towers", func() Tower { return Tower{} })
}
