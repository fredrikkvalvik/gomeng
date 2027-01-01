package ui_test

import (
	"fmt"
	"strings"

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

// heralded is yard with a Herald, which has a Rock from a template.
var heralded = yard.With("templates/rock.toml", quarry["templates/rock.toml"]+`
[[entity]]
id = "moss"
name = "Moss"
parent = "top"
`).With("scenes/main.toml", yard["scenes/main.toml"]+`
[[entity]]
id = "herald"
name = "Herald"

[[entity.component]]
type = "Script"
name = "Herald"

[[entity]]
id = "rock1"
template = "rock"
parent = "herald"
`)

// afloat has a Boat at 100, 100 with a Buoy, whose file says only where the rope ends.
var afloat = editortest.Project{
	"scenes/main.toml": `format = 1

[[entity]]
id = "boat"
name = "Boat"
position = [100.0, 100.0]

[[entity.component]]
type = "ui_test.Buoy"
rope = [40.0, 0.0]
`,
}

// Buoy is a component as a package has it.
type Buoy struct {
	Rope   script.Vec2 `gizmo:"point"`
	Weight float64     `above:"0" most:"100"`
}

// stored has a Crate at 100, 100. It is turned, so its X goes down, where it is twice as long.
// Its Lid is around 100, 120: 20 pixels wide and 40 high.
var stored = editortest.Project{
	"scenes/main.toml": `format = 1

[[entity]]
id = "crate"
name = "Crate"
position = [100.0, 100.0]
rotation = 90.0
scale = [2.0, 1.0]

[[entity.component]]
type = "ui_test.Lid"
size = [20.0, 20.0]
offset = [10.0, 0.0]

[[entity.component]]
type = "Script"
name = "Guard"
fields = { Sight = 60.0, Speed = 1.0 }
`,
}

// Lid is a component with a size that is around another field.
type Lid struct {
	Size   script.Vec2 `gizmo:"size" around:"Offset"`
	Offset script.Vec2 `gizmo:"point"`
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

// packed is yard with a kit that says nothing, and with something of each kind to put in it.
var packed = yard.With("data/kits.toml", "format = 1\n\n[[entry]]\nkey = \"small\"\n").
	With("data/sheets.toml", animated["data/sheets.toml"]).With("assets/hero.png", animated["assets/hero.png"]).
	With("assets/rock.glb", "glTF").With("assets/sounds/click.wav", "").With("assets/sounds/bell.ogg", "").With("assets/letters.ttf", "").
	With("templates/rock.toml", quarry["templates/rock.toml"]).With("assets/whale.gltf", modelWith("swim", "dive"))

// modelWith returns a .gltf file of nothing but animations.
func modelWith(animations ...string) string {
	return `{"asset": {"version": "2.0"}, "animations": [{"name": "` + strings.Join(animations, `"}, {"name": "`) + `"}]}`
}

// raided is yard with raids. The dawn has two groups, and the first of them two ranks.
var raided = yard.With("data/raids.toml", `format = 1

[[entry]]
key = "dawn"
groups = [
  { count = 2, of = "archer", ranks = [{ damage = 1 }, { damage = 2, wait = 5 }] },
  { count = 3, of = "wall" },
]
`).With("templates/rock.toml", quarry["templates/rock.toml"])

// armed is yard with shots, which go along a path. The arrow says nothing.
var armed = yard.With("data/shots.toml", `format = 1

[[entry]]
key = "stone"
path = { bends = [{ along = 0.5, off = 0.25 }] }

[[entry]]
key = "arrow"
`).With("data/camps.toml", `format = 1

[[entry]]
key = "north"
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

// slanted is painted at 100, 50, on a grid that is seen at an angle: a step to the right goes 1 to
// the right and half as far down, and a step down goes 1 to the left and half as far down.
var slanted = painted.With("scenes/main.toml", strings.Replace(painted["scenes/main.toml"], `name = "Map"
`, `name = "Map"
position = [100.0, 50.0]

[[entity.component]]
type = "Projection"
right = [1.0, 0.5]
down = [-1.0, 0.5]
`, 1))

// gapped is an empty map of 2 by 2 cells. Its sheet has 3 by 2 tiles of 10 pixels, with a pixel
// between them and some more on the right: 2 and 3 are walls, and 4 moves.
var gapped = editortest.Project{
	"assets/tiles.png": editortest.Image(34, 21),
	"data/sheets.toml": `format = 1

[[entry]]
key = "ground"
image = "assets/tiles.png"
frameSize = [10.0, 10.0]
gap = [1.0, 1.0]
animations = [{ name = "waves", first = 3, frames = 2, rate = 4.0 }]
groups = [{ group = "wall", frames = [1, 2] }]
`,
	"data/tilegroups.toml": `format = 1

[[entry]]
key = "wall"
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
  [0, 0],
  [0, 0],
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
animation = "hero/walk"
`,
}

// fenced is yard with a gate, for the workbench of those.
var fenced = yard.With("data/gates.toml", "format = 1\n\n[[entry]]\nkey = \"north\"\nwide = 4\n")

// pinned is yard with a board, whose workbench has modes: see Board in board_test.go.
var pinned = yard.With("data/boards.toml", `format = 1

[[entry]]
key = "wall"
pins = [
	{ name = "a", at = [-2.0, 0.0] },
	{ name = "b", at = [0.0, 0.0] },
	{ name = "c", at = [2.0, 0.0] },
]
`)

// flagged is animated with flags, which show a picture out of a sheet. The one of foe does
// not say which frame, which is then 2.
var flagged = animated.With("data/flags.toml", `format = 1

[[entry]]
key = "hero"
art = { frame = 5, sheet = "hero" }

[[entry]]
key = "foe"
art = { sheet = "hero" }
`)

// guarded has a Guard at 96, 80, for whom a unit is 16 pixels. He looks as large as 32 of them,
// and his home is 5 units above. Banner is a panel of 32 by 32 pixels at 300, 200.
var guarded = guardWith("Home", "[0.0, -5.0]")

// guardWith is guarded with one setting of the guard. What it does not set has no gizmo.
func guardWith(field, value string) editortest.Project {
	fields := fmt.Sprintf("Home = [0.0, -5.0], %s = %s", field, value)
	if field == "Home" {
		fields = fmt.Sprintf("Home = %s", value)
	}
	return editortest.Project{
		"assets/box.png": editortest.Image(32, 32),
		"scenes/main.toml": fmt.Sprintf(`format = 1

[[entity]]
id = "camp"
name = "Camp"
scale = [16.0, 16.0]

[[entity]]
id = "guard"
name = "Guard"
parent = "camp"
position = [6.0, 5.0]
scale = [0.0625, 0.0625]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"

[[entity.component]]
type = "Script"
name = "Guard"
fields = { %s }

[[entity]]
id = "banner"
name = "Banner"
position = [300.0, 200.0]

[[entity.component]]
type = "Panel"
size = [32.0, 32.0]
`, fields),
	}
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

// stacked has a Square whose place its parent decides, a Shelf.
var stacked = editortest.Project{
	"assets/box.png": editortest.Image(32, 32),
	"scenes/main.toml": `format = 1

[[entity]]
id = "shelf"
name = "Shelf"
position = [100.0, 100.0]

[[entity.component]]
type = "Stack"

[[entity]]
id = "square"
name = "Square"
parent = "shelf"
position = [50.0, 20.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
}

// turned has a Square at 100, 50 whose parent is turned a quarter to the right, so that right in
// the scene is up for the square.
var turned = editortest.Project{
	"assets/box.png": editortest.Image(32, 32),
	"scenes/main.toml": `format = 1

[[entity]]
id = "arm"
name = "Arm"
rotation = 90.0

[[entity]]
id = "square"
name = "Square"
parent = "arm"
position = [50.0, -100.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
}

// signposted has a Post in the 3D world and on it a Sign, which is flat.
var signposted = editortest.Project{
	"assets/box.png": editortest.Image(32, 32),
	"scenes/main.toml": `format = 1

[[entity]]
id = "post"
name = "Post"

[[entity.component]]
type = "Transform3D"

[[entity]]
id = "sign"
name = "Sign"
parent = "post"
scale = [0.05, 0.05]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"
`,
}

// filmed is valley with a camera that looks at the ball from the front.
var filmed = valley.With("scenes/main.toml", valley["scenes/main.toml"]+`
[[entity]]
id = "camera"
name = "Camera"

[[entity.component]]
type = "Transform3D"
position = [2.0, 0.0, 11.0]

[[entity.component]]
type = "Camera3D"
screen = true
`)

// modelled has a Statue at 0, 0, 0 that stands on the ground, and a Block at 4, 0, 0 of 2 by 1 by 1
// metres.
var modelled = editortest.Project{
	"scenes/main.toml": `format = 1

[[entity]]
id = "statue"
name = "Statue"

[[entity.component]]
type = "Transform3D"

[[entity.component]]
type = "Model"

[[entity]]
id = "block"
name = "Block"

[[entity.component]]
type = "Transform3D"
position = [4.0, 0.0, 0.0]

[[entity.component]]
type = "Shape"
size = [2.0, 1.0, 1.0]
`,
}

// menus has entities in entities: Start and Stop on Buttons on Menu. Stop can be clicked on at 200,
// 300. Tower is beside them.
var menus = editortest.Project{
	"assets/box.png": editortest.Image(32, 32),
	"scenes/main.toml": `format = 1

[[entity]]
id = "menu"
name = "Menu"

[[entity]]
id = "buttons"
name = "Buttons"
parent = "menu"

[[entity]]
id = "start"
name = "Start"
parent = "buttons"

[[entity]]
id = "stop"
name = "Stop"
parent = "buttons"
position = [200.0, 300.0]

[[entity.component]]
type = "Sprite"
image = "assets/box.png"

[[entity]]
id = "tower"
name = "Tower"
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

// planted is quarry with a Trail that begins at 100, 200 and goes 50 to the right. Rocks can be
// painted under it.
var planted = quarry.With("scenes/main.toml", `format = 1

[[entity]]
id = "trail"
name = "Trail"
position = [100.0, 200.0]

[[entity.component]]
type = "Script"
name = "Trail"
fields = { Plants = "rock", Way = [[0.0, 0.0], [50.0, 0.0]] }
`)

// grown is a Trail in the 3D world, where trees can be painted.
var grown = editortest.Project{
	"templates/rock.toml": `format = 1

[[entity]]
id = "top"
name = "Rock"

[[entity.component]]
type = "Transform3D"
`,
	"scenes/main.toml": `format = 1

[[entity]]
id = "trail"
name = "Trail"

[[entity.component]]
type = "Transform3D"
position = [2.0, 0.0, 0.0]

[[entity.component]]
type = "Script"
name = "Trail"
fields = { Plants = "rock" }
`,
}

// Trail is a script with places that its tools change.
type Trail struct {
	Way    []script.Vec2
	Plants script.TemplateRef
}

func (r *Trail) ScriptName() string { return "Trail" }

// walkTrail is a tool with a line, and handles that can be moved, added and deleted.
func walkTrail(t *script.Tool, r *Trail) {
	if at, clicked := t.Line("Way", r.Way); clicked {
		r.Way = append(r.Way, at)
		t.Select(script.NewMarkName(fmt.Sprint("Place ", len(r.Way))))
	}
	way := []script.Vec2{}
	for i, at := range r.Way {
		grip := t.Handle(script.NewMarkName(fmt.Sprint("Place ", i+1)), at)
		if !grip.Deleted {
			way = append(way, grip.At)
		}
	}
	r.Way = way
}

func plantTrail(t *script.Tool, r *Trail) {
	if t.In3D() {
		stroke, _ := t.Brush3D(1)
		for _, at := range stroke {
			t.Spawn3D(r.Plants, at)
		}
		return
	}
	stroke, _ := t.Brush(20)
	for _, at := range stroke {
		t.Spawn(r.Plants, at)
	}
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

func (w *Walker) ScriptName() string { return "Walker" }

func (w *Walker) Overlay(_ script.Context, lines script.Lines) { lines.Circle(script.Vec2{}, w.Sight) }

// Guard is a script with a gizmo of each kind.
type Guard struct {
	Sight float64     `gizmo:"radius"`
	Reach script.Vec2 `gizmo:"box"`
	Home  script.Vec2 `gizmo:"point"`
	Speed float64     `least:"0" most:"10"`
	Luck  float64     `least:"0" most:"1"`
}

func (g *Guard) ScriptName() string { return "Guard" }

// Tower is an entry of the table towers.
type Tower struct {
	Cost  int
	Range float64 `gizmo:"radius"`
	Next  script.Ref[Tower]
	Hit   Effect
	Traps []Effect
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
	Flies   script.TemplateRef
	Leads   script.SceneRef
}

type Level struct{ Damage, Wait int }

// Raid is an entry of the table raids, with a list of structs that have a field of each kind.
type Raid struct {
	Groups []Group
	Pauses []float64
	Boss   Chief
}

type Chief struct{ Strength, Rank int }

type Group struct {
	Of     script.Ref[Tower]
	Count  int
	Does   Deed
	From   script.TemplateRef
	At     script.Vec2
	Look   script.Sprite
	Grow   script.Curve
	Helped []script.Ref[Tower]
	Ranks  []Level
	Carry  []Effect
}

// Herald is a script with a list of structs, and with references.
type Herald struct {
	Calls []Level
	Seeks []script.Ref[Tower]
	Leads script.EntityRef
	Posts []script.EntityRef
}

func (h *Herald) ScriptName() string { return "Herald" }

// Kit is an entry of the table kits, with a field for each kind of thing that it can refer to.
type Kit struct {
	Tower  script.Ref[Tower]
	Sheet  script.SheetRef
	Image  script.ImageRef
	Model  script.ModelRef
	Sound  script.SoundRef
	Font   script.FontRef
	Rises  script.TemplateRef
	Leads  script.SceneRef
	Swims  script.ModelAnimationRef
	Sounds []script.SoundRef
}

// Flag is an entry of the table flags.
type Flag struct{ Art script.Sprite }

// Gate is an entry of the table gates, which has a workbench of its own.
type Gate struct {
	Wide, High int
	Swing      Swing
}

// Swing is the type of a field with a tool.
type Swing struct{ Far float64 }

// Shot is an entry of the table shots.
type Shot struct{ Path Path }

// Camp is an entry of the table camps, with a tent and a path that stand on what is there.
type Camp struct {
	Tent script.Vec3
	Path []script.Vec3
}

func pitchCamp(t *script.Tool, c *Camp) {
	if tent := t.HandleOver("Tent", c.Tent); tent.Moved {
		c.Tent = tent.At
	}
}

func walkCamp(t *script.Tool, c *Camp) {
	if stroke, drawn := t.Stroke3D(); drawn {
		c.Path = stroke.Way
	}
}

// Path is the type of a field, and has a tool of its own.
type Path struct {
	Bends []Bend
	Speed float64
	Wide  float64
	Fade  script.Curve
}

// Bend is a place on the way from one handle of a preview to another, as parts of that.
type Bend struct {
	Along, Off float64
	Sharp      bool
}

type Deed string

func (Deed) Choices() []string { return []string{"shoots", "blocks"} }

// Effect is a block with three kinds. A wave has a gizmo.
type Effect interface{ Apply() }

type Burn struct{ Seconds float64 }

type Push struct {
	Far  int
	Into script.Ref[Tower]
}

type Wave struct {
	Wide float64 `gizmo:"radius"`
}

func (Wave) Apply() {}
func (Burn) Apply() {}
func (Push) Apply() {}

func init() {
	script.Register(func() script.Script {
		return &Walker{Speed: 1, Says: "hello", Sight: 60, Fade: script.Curve{{Value: 1}, {At: 1}}}
	})
	script.Register(func() script.Script { return &Guard{} })
	script.RegisterComponent(func() Buoy { return Buoy{Weight: 2} })
	script.RegisterComponent(func() Lid { return Lid{} })
	script.Register(func() script.Script { return &Herald{} })
	script.RegisterData("raids", func() Raid { return Raid{Pauses: []float64{1}} })
	script.Register(func() script.Script { return &Trail{} })
	script.RegisterTool("Walk", walkTrail)
	script.RegisterTool("Draw", drawPath)
	script.RegisterTool("Plant", plantTrail)
	script.RegisterTool("Aim", func(t *script.Tool, w *Tower) { w.Range = t.Handle("Reach", script.Vec2{X: w.Range}).At.X })
	script.RegisterData("towers", func() Tower { return Tower{Range: 3} })
	script.RegisterData("cards", func() Card { return Card{Copies: 1, Reach: 3, Does: "blocks", Size: script.Vec2{X: 1, Y: 1}} })
	script.RegisterData("shots", func() Shot { return Shot{} })
	script.RegisterData("kits", func() Kit { return Kit{} })
	script.RegisterData("flags", func() Flag { return Flag{Art: script.Sprite{Frame: 2}} })
	script.RegisterTool("Paint", func(t *script.Tool, f *Flag) { t.Field(&f.Art) })
	script.RegisterWorkbench("Flag", func(w *script.Workbench[Flag]) { // without a preview
		w.Panel("Cloth", func(t *script.Tool, f *Flag) { t.Text(fmt.Sprint("Frame ", f.Art.Frame)) })
	})
	script.RegisterData("gates", func() Gate { return Gate{Wide: 2, High: 3, Swing: Swing{Far: 1}} })
	script.RegisterTool("Open", func(t *script.Tool, s *Swing) {
		s.Far = t.Handle("Edge", script.Vec2{X: s.Far}).At.X
		t.Text(fmt.Sprintf("Before %d carts", script.Remember(t, "Traffic", traffic{Carts: 1}).Carts))
	})
	script.RegisterPreview(func(script.Preview, script.Ref[Gate]) {})
	script.RegisterWorkbench("Gate", func(w *script.Workbench[Gate]) {
		w.Panel("Shape", shapeOfGate)
		w.Panel("Sums", sumsOfGate)
	})
	script.RegisterPreview(func(script.Preview, script.Ref[Shot]) {})
	script.RegisterData("camps", func() Camp { return Camp{} })
	script.RegisterPreview(func(script.Preview, script.Ref[Camp]) {})
	script.RegisterTool("Pitch", pitchCamp)
	script.RegisterTool("Walk", walkCamp)
	script.RegisterPreview(func(script.Preview, script.Ref[Tower]) {}) // the fake game shows nothing in it
	script.RegisterBlock("burn", func() Burn { return Burn{Seconds: 2} })
	script.RegisterTool("Upgrade", upgrade)
	script.RegisterTool("First level", func(t *script.Tool, c *Card) {
		if len(c.Levels) > 0 {
			t.Field(&c.Levels[0].Wait)
			t.Field(&c.Levels[0].Damage)
		}
	})
	script.RegisterTool("Break", func(*script.Tool, *Tower) { panic("it fell over") })
	script.RegisterTool("Post", func(t *script.Tool, g *Guard) {
		t.Field(&g.Speed)
		if t.Button("Send home") {
			g.Home = script.Vec2{}
		}
	})
	script.RegisterBlock("wave", func() Wave { return Wave{Wide: 1} })
	script.RegisterBlock("push", func() Push { return Push{Far: 1} })
}

// traffic is what a gate is tried with.
type traffic struct {
	Carts int
	Who   script.Ref[Tower]
}

func shapeOfGate(t *script.Tool, g *Gate) {
	t.Field(&g.Wide)
	if g.Wide > 9 {
		panic("no hinge can hold that")
	}
	t.Field(&g.Swing)
	if t.Button("Double") {
		g.Wide, g.High = 2*g.Wide, 2*g.High
	}
}

func sumsOfGate(t *script.Tool, g *Gate) {
	t.Text(fmt.Sprintf("%s covers %d", t.Entry[Gate](), g.Wide*g.High))
	t.Handle("Hinge", script.Vec2{X: -1})
	if t.Button("Make it square") {
		g.High = g.Wide
	}
	now := script.Remember(t, "Traffic", traffic{Carts: 1})
	t.Field(&now.Carts)
	t.Field(&now.Who)
	if t.Button("Another cart") {
		now.Carts++
	}
}

// upgrade is a tool with every kind of control.
func upgrade(t *script.Tool, w *Tower) {
	t.Field(&w.Cost)
	by := t.Slider("By", 1, 0, 10)
	what := t.Choice("What", "cost", "range")
	twice := t.Switch("Twice", false)
	t.Group("Now", func() {
		if t.Button("Raise") {
			if twice {
				by *= 2
			}
			if what == "cost" {
				w.Cost += int(by)
			} else {
				w.Range += by
			}
		}
	})
	t.Text(fmt.Sprint("It costs ", w.Cost))
}

// drawPath is a tool for the type of a field, and works in its preview.
func drawPath(t *script.Tool, p *Path) {
	if name, ok := t.Menu("Shape", "Straight", "Bent"); ok {
		p.Bends = nil
		if name == "Bent" {
			p.Bends = []Bend{{Along: 0.5, Off: 0.5}, {Along: 0.75, Sharp: true}}
		}
	}
	from, _ := t.PreviewPlace("From")
	to, _ := t.PreviewPlace("To")
	way := to.Sub(from)
	on := script.Plane{Middle: from, X: way, Y: script.Vec3{Y: way.Length()}}
	for i, b := range p.Bends {
		g := t.HandleOn(script.NewMarkName(fmt.Sprint("Bend ", i+1)), on, script.Vec2{X: b.Along, Y: b.Off}, b.Sharp)
		if g.Moved {
			p.Bends[i].Along, p.Bends[i].Off = g.At.X, g.At.Y
		}
		if g.Selected {
			t.Field(&p.Bends[i].Sharp)
		}
	}
	if far, moved := t.HandleAlong("Fast", from.Add(script.Vec3{Y: -3}), script.Vec3{X: 2}, p.Speed); moved {
		p.Speed = far
	}
	badge := script.FacingPlane(script.Vec3{Y: 3})
	if far, moved := t.HandleAlongOn("Wide", badge, script.Vec2{X: 2}, p.Wide); moved {
		p.Wide = far
	}
	if at, clicked := t.LineOn("Badge", badge, []script.Vec2{{X: -1, Y: 1}, {X: 0, Y: 1}}); clicked {
		p.Speed = at.Y
	}
	t.Field(&p.Speed)
	t.Field(&p.Fade)
}
