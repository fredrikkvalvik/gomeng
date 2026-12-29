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
	Chance float64
	Then   []drop // a type can hold itself
}

type weapon struct {
	Damage int
	Swing  script.Curve
	Flight script.Trajectory
}

// song is a kind of file that only this game has a type for.
type song string

func (song) FileKind() string { return "sound" }

// movie is of a kind that there is not.
type movie string

func (movie) FileKind() string { return "movie" }

// tagged asks for gizmos and files, right and wrong ones.
type tagged struct {
	Range  float64     `gizmo:"radius"`
	Reach  script.Vec2 `json:"x" gizmo:"box"`
	Wrong  int         `gizmo:"radius"`
	Typo   float64     `gizmo:"radios"`
	Inside struct {
		Deep float64 `gizmo:"radius"`
	}
	Picture script.ImageFile
	Shot    script.TemplateName
	Shots   []script.TemplateName
	Own     song
	NoKind  movie
}

// Tagged is the same in a script.
type Tagged struct {
	Range float64     `gizmo:"radius"`
	Feet  script.Vec2 `gizmo:"point"`
	Wrong script.Vec2 `gizmo:"radius"`
	Noise script.SoundFile
}

func (r *Tagged) ScriptName() string { return "Tagged" }

func (r *Tagged) Update(ctx script.Context, dt float64) {}

func init() {
	script.RegisterData("monsters", func() monster { return monster{Health: 10, Speed: 1, hidden: 7} })
	script.RegisterData("weapons", func() weapon { return weapon{Damage: 1} })
	script.Register(func() script.Script { return &Reader{} })
	script.Register(func() script.Script { return &Tagged{} })
	script.Register(func() script.Script { return &Flier{} })
	script.Register(func() script.Script { return &Swinger{Own: script.Curve{{Value: 2}, {At: 1, Value: 4, Corner: true}}} })
	script.RegisterData("tagged", func() tagged { return tagged{Range: 2} })
}

// Flier logs where a weapon is on its way.
type Flier struct{ Weapon script.Ref[weapon] }

func (f *Flier) ScriptName() string { return "Flier" }

func (f *Flier) Update(ctx script.Context, dt float64) {
	w, _ := f.Weapon.Get()
	from, to := script.Vec2{}, script.Vec2{X: 10}
	ctx.Log(fmt.Sprint(w.Flight.At(0.5, from, to), " ", w.Flight.Heading(0.5, from, to).Angle(), " ", w.Flight))
	w.Flight.Shape[0].Arc = 99
	again, _ := f.Weapon.Get()
	ctx.Log(fmt.Sprint(again.Flight.Shape[0].Arc))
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
	again, _ := script.Data[monster](string(r.Enemy))
	ctx.Log(fmt.Sprint("again ", again.Health, " ", again.Drops))
}
