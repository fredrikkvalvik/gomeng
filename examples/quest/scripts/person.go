package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Person{} })
}

// Person says what talks.go has for it when the hero comes to talk. A sign or a
// door can do that too.
type Person struct{ Name string }

func (p *Person) ScriptName() string { return "QuestPerson" }

func (p *Person) Handlers() []script.Handler { return []script.Handler{script.On(p.Talk)} }

func (p *Person) Start(ctx script.Context) { stand(ctx, ctx.Position()) }

func (p *Person) Update(ctx script.Context, dt float64) {}

func (p *Person) Talk(ctx script.Context, used Used) { ctx.Announce(TalkAsked{Who: p.Name}) }
