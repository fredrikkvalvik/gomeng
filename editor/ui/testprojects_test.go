package ui_test

import (
	"github.com/fredrikkvalvik/gomeng/editor/editortest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// The projects that tests open, and the scripts and data of all of them. A test that needs
// something more adds a file with With.

// yard has things to move in its scene, which are 32 pixels wide and do not touch:
//
//   - Square, at 100, 100, with a Walker that sees 60 far
//   - Other, at 300, 200, and Child on it, 100 to the right
//
// Its other scene is boss, and its data are towers that refer to each other.
var yard = editortest.Project{
	"assets/box.png":        editortest.Image(32, 32),
	"assets/rocks/grey.png": editortest.Image(16, 16),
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

[[entity]]
id = "child"
name = "Child"
parent = "other"
position = [100.0, 0.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
	"scenes/boss.toml": `format = 1

[[entity]]
id = "boss"
name = "Boss"
`,
	"data/towers.toml": `format = 1

[[entry]]
key = "archer"
cost = 50
range = 2.5
next = "cannon"

[[entry]]
key = "cannon"
cost = 120

[[entry]]
key = "wall"
cost = 10
range = 0.5
`,
}

// deck is yard with cards, which have a field of each kind. The card wall says nothing.
var deck = yard.With("data/cards.toml", `format = 1

[[entry]]
key = "shot"
title = "Shot"
copies = 2
reach = 2.5
rare = true
does = "shoots"
next = "wall"
tags = ["fast", "wood"]
size = [1.0, 2.0]
levels = [{ damage = 1 }, { damage = 2 }]
parts = ["archer", "cannon"]
effects = [{ kind = "burn" }, { kind = "push", far = 4 }]
grow = [{ at = 0, value = 1 }, { at = 0.5, value = 3 }, { at = 1, value = -1 }]

[[entry]]
key = "wall"
`)

// painted is a scene with only a map of 4 by 3 cells of 32 pixels, from the corner.
var painted = editortest.Project{
	"assets/tiles.png": editortest.Image(64, 32),
	"data/sheets.toml": `format = 1

[[entry]]
key = "ground"
image = "assets/tiles.png"
frameSize = [32.0, 32.0]
`,
	"scenes/main.toml": `format = 1

[[entity]]
id = "map"
name = "Map"

[[entity.component]]
type = "Tilemap"
sheet = "ground"
cellSize = [32.0, 32.0]
rows = [
  [1, 1, 1, 1],
  [1, 1, 1, 1],
  [1, 1, 1, 1],
]
`,
}

// animated has a sheet, hero, with 4 by 2 frames of 40 pixels and two animations. foe can walk
// too, and box has no animations. Its scene has a hero that walks.
var animated = editortest.Project{
	"assets/hero.png": editortest.Image(160, 80),
	"data/sheets.toml": `format = 1

[[entry]]
key = "hero"
image = "assets/hero.png"
frameSize = [40.0, 40.0]
animations = [{ name = "stand", frames = 1 }, { name = "walk", first = 4, frames = 4, rate = 8.0 }]

[[entry]]
key = "foe"
image = "assets/hero.png"
animations = [{ name = "walk", frames = 1 }]

[[entry]]
key = "box"
image = "assets/hero.png"
`,
	"scenes/main.toml": `format = 1

[[entity]]
id = "hero"
name = "Hero"
position = [100.0, 100.0]

[[entity.component]]
type = "Sprite"
sheet = "hero"
animation = "walk"
`,
}

// valley is a scene in the 3D world, with a ball at 2, 0, 1.
var valley = editortest.Project{
	"scenes/main.toml": `format = 1

[[entity]]
id = "ball"
name = "Ball"

[[entity.component]]
type = "Transform3D"
position = [2.0, 0.0, 1.0]
`,
}

// quarry has a template, rock, that its scene has three of.
var quarry = editortest.Project{
	"templates/rock.toml": `format = 1

[[entity]]
id = "top"
name = "Rock"

[[entity.component]]
type = "Script"
name = "Walker"
fields = { Speed = 2.0, Steps = 1 }
`,
	"scenes/main.toml": `format = 1

[[entity]]
id = "rock1"
template = "rock"
position = [100.0, 100.0]

[[entity]]
id = "rock2"
template = "rock"
position = [200.0, 100.0]

[[entity]]
id = "rock3"
template = "rock"
position = [300.0, 100.0]
`,
}

// Walker is a script with a field of each simple kind, a gizmo and a reference.
type Walker struct {
	Speed  float64
	Steps  int
	Loud   bool
	Says   string
	Sight  float64 `gizmo:"radius"`
	Builds script.Ref[Tower]
	Fade   script.Curve
}

func (w *Walker) ScriptName() string             { return "Walker" }
func (w *Walker) Update(script.Context, float64) {}

// Tower is an entry of the table towers.
type Tower struct {
	Cost  int
	Range float64 `gizmo:"radius"`
	Next  script.Ref[Tower]
	Hit   Effect
}

// Card is an entry of the table cards.
type Card struct {
	Title   string
	Copies  int
	Reach   float64
	Rare    bool
	Does    Deed
	Next    script.Ref[Card]
	Tags    []string
	Size    script.Vec2
	Levels  []Level
	Parts   []script.Ref[Tower]
	Effects []Effect
	Grow    script.Curve
	Flies   string `file:"template"`
}

type Level struct{ Damage int }

type Deed string

func (Deed) Choices() []string { return []string{"shoots", "blocks"} }

// Effect is a block with two kinds.
type Effect interface{ Apply() }

type Burn struct{ Seconds float64 }

type Push struct {
	Far  int
	Into script.Ref[Tower]
}

func (Burn) Apply() {}
func (Push) Apply() {}

func init() {
	script.Register(func() script.Script {
		return &Walker{Speed: 1, Says: "hello", Sight: 60, Fade: script.Curve{{Value: 1}, {At: 1}}}
	})
	script.RegisterData("towers", func() Tower { return Tower{Range: 3} })
	script.RegisterData("cards", func() Card { return Card{Copies: 1, Reach: 3, Does: "blocks", Size: script.Vec2{X: 1, Y: 1}} })
	script.RegisterPreview(func(script.Context, script.Ref[Tower]) {}) // the fake game shows nothing in it
	script.RegisterBlock("burn", func() Burn { return Burn{Seconds: 2} })
	script.RegisterBlock("push", func() Push { return Push{Far: 1} })
}
