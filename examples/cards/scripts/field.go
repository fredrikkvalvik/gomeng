package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Field{} })
}

// Field is a place on the map for one card. Its child Name says which.
type Field struct{ Taken bool }

func (f *Field) ScriptName() string { return "Field" }

func (f *Field) Handlers() []script.Handler {
	return []script.Handler{script.On(f.Invite), script.On(f.Take)}
}

func (f *Field) Update(ctx script.Context, dt float64) {}

func (f *Field) Invite(ctx script.Context, dropped script.Dropped) {
	if !f.Taken {
		ctx.Send(dropped.Entity, Invited{Field: ctx.ID()})
	}
}

func (f *Field) Take(ctx script.Context, played Played) {
	f.Taken = true
	if name, ok := ctx.Child("Name"); ok {
		name.SetText(played.Name)
	}
}
