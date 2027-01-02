package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

// mood can only be one of its choices.
type mood string

func (m mood) Choices() []string { return []string{"calm", "angry"} }

// monster has every kind of field that data can have.
type monster struct {
	Title  string
	Health int
	Speed  float64
	Flies  bool
	Size   script.Vec2
	Mood   mood
	Friend script.Ref[monster]
	Weapon script.Ref[weapon]
	Drops  []drop

	hidden int
}

type drop struct {
	Weapon script.Ref[weapon]
	Chance float64 `least:"0" most:"1"`
	Then   []drop  // a type can hold itself
}

type weapon struct {
	Damage int
	Swing  script.Curve
	Rings  rings
}

// rings has lists of its own.
type rings struct {
	On   []ring
	Wear script.Curve
}

type ring struct {
	At    float64
	Loose bool
}

// tagged asks for gizmos and files, right and wrong ones.
type tagged struct {
	Range  float64     `gizmo:"radius"`
	Reach  script.Vec2 `json:"x" gizmo:"box"`
	Wrong  int         `gizmo:"radius"`
	Typo   float64     `gizmo:"radios"`
	Inside struct {
		Deep float64 `gizmo:"radius"`
	}
	Picture script.ImageRef
	Shot    script.TemplateRef
	Shots   []script.TemplateRef
	Count   int    `least:"1" most:"9"`
	Word    string `most:"9"`
}

// Tagged is the same in a script.
type Tagged struct {
	Range float64     `gizmo:"radius"`
	Feet  script.Vec2 `gizmo:"point"`
	Wrong script.Vec2 `gizmo:"radius"`
	Noise script.SoundRef
	Tune  script.Ref[script.SoundRef]
	Pals  []script.Ref[Tagged]
	Hums  []script.SoundRef `optional:"true"`
	Bell  script.SoundRef   `optional:"yes"`
	Loud  float64           `optional:"true"`
}

func (r *Tagged) ScriptName() string { return "Tagged" }

func init() {
	script.RegisterData("monsters", func() monster { return monster{Health: 10, Speed: 1, hidden: 7} })
	script.RegisterData("weapons", func() weapon { return weapon{Damage: 1} })
	script.Register(func() script.Script { return &Reader{} })
	script.Register(func() script.Script { return &Tagged{} })
	script.Register(func() script.Script { return &Ringer{} })
	script.Register(func() script.Script { return &Swinger{Own: script.Curve{{Value: 2}, {At: 1, Value: 4, Corner: true}}} })
	script.Register(func() script.Script { return &Painter{} })
	script.RegisterData("paints", func() paint { return paint{Color: "#ffcc00"} })
	script.RegisterData("tickets", func() ticket { printed++; return ticket{Number: printed} })
	script.Register(func() script.Script { return &Conductor{} })
	script.RegisterData("tagged", func() tagged { return tagged{Range: 2} })
	script.RegisterWorkbench("Sketch", func(w *script.Workbench[tagged]) { w.Mode("Draw", func(*script.Tool, *tagged) {}) })
}

// ticket has another Number each time that one is made.
type ticket struct {
	Number int
	To     string
}

var printed int

// Conductor reads a ticket.
type Conductor struct {
	Ticket script.Ref[ticket]
	Valid  bool
	Number int
	To     string
}

func (c *Conductor) ScriptName() string { return "Conductor" }

func (c *Conductor) Update(ctx script.Context, dt float64) {
	var t ticket
	t, c.Valid = c.Ticket.Get()
	c.Number, c.To = t.Number, t.To
}

type paint struct {
	Color script.HexColor
	Drops []script.HexColor
}

// Painter mixes the Color of its paint with its own, and logs that and the drops.
type Painter struct {
	Paint script.Ref[paint]
	Own   script.HexColor
}

func (p *Painter) ScriptName() string { return "Painter" }

func (p *Painter) Update(ctx script.Context, dt float64) {
	from, _ := p.Paint.Get()
	p.Own = from.Color.Color().Mix(p.Own.Color(), 0.5).Hex()
	ctx.Log(fmt.Sprintln(p.Own, from.Drops))
}

// Ringer logs the rings of a weapon, and changes its copy of them.
type Ringer struct{ Weapon script.Ref[weapon] }

func (r *Ringer) ScriptName() string { return "Ringer" }

func (r *Ringer) Update(ctx script.Context, dt float64) {
	w, _ := r.Weapon.Get()
	ctx.Log(fmt.Sprint(w.Rings))
	w.Rings.On[0].At, w.Rings.Wear[0].Value = 99, 99
	again, _ := r.Weapon.Get()
	ctx.Log(fmt.Sprint(again.Rings))
}

// Swinger logs two curves, and what one of them does to an animation.
type Swinger struct {
	Own    script.Curve
	Weapon script.Ref[weapon]
}

func (s *Swinger) ScriptName() string { return "Swinger" }

func (s *Swinger) Update(ctx script.Context, dt float64) {
	w, _ := s.Weapon.Get()
	ctx.Log(fmt.Sprint(s.Own.At(0.5), " ", w.Swing.At(0.5), " ", w.Swing))
	w.Swing[0].Value = 99
	again, _ := s.Weapon.Get()
	ctx.Log(fmt.Sprint(again.Swing[0].Value))
	ctx.Animate("swing", 1, again.Swing.At, func(ctx script.Context, t float64) { ctx.Log(fmt.Sprint("step ", t)) })
}

// Reader logs what it finds in the data.
type Reader struct{ Enemy script.Ref[monster] }

func (r *Reader) ScriptName() string { return "Reader" }

func (r *Reader) Update(ctx script.Context, dt float64) {
	ctx.Log(fmt.Sprint("all ", script.AllData[monster]()))
	m, ok := r.Enemy.Get()
	ctx.Log(fmt.Sprintf("%v %+v", ok, m))
	if len(m.Drops) == 0 {
		return
	}
	found, _ := m.Drops[0].Weapon.Get()
	ctx.Log(fmt.Sprint("damage ", found.Damage))

	// It is a copy at every depth.
	m.Health = 0
	m.Drops[0].Chance = 99
	if len(m.Drops[0].Then) > 0 {
		m.Drops[0].Then[0].Chance = 99
	}
	again, _ := r.Enemy.Get()
	ctx.Log(fmt.Sprint("again ", again.Health, " ", again.Drops))
}
