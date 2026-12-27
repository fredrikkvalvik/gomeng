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

type weapon struct{ Damage int }

func init() {
	script.RegisterData("monsters", func() monster { return monster{Health: 10, Speed: 1, hidden: 7} })
	script.RegisterData("weapons", func() weapon { return weapon{Damage: 1} })
	script.Register(func() script.Script { return &Reader{} })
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
