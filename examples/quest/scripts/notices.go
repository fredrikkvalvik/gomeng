package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Notices{Seconds: 4} })
}

// Notices shows the latest Notice at the bottom of the screen for a while. It goes
// away in scenes without a hero, where it would cover other things.
type Notices struct{ Seconds float64 }

func (n *Notices) ScriptName() string { return "Notices" }

func (n *Notices) Handlers() []script.Handler {
	return []script.Handler{script.On(n.Show), script.On(n.Hide)}
}

func (n *Notices) Update(ctx script.Context, dt float64) {
	if ctx.Hidden() {
		return
	}
	if _, there := ctx.Find(heroName); !there {
		ctx.SetHidden(true)
	}
}

func (n *Notices) Show(ctx script.Context, notice Notice) {
	write(ctx, "Words", notice.Text)
	ctx.SetHidden(false)
	ctx.Cancel(NoticeOver{})
	ctx.After(n.Seconds, NoticeOver{})
}

func (n *Notices) Hide(ctx script.Context, over NoticeOver) { ctx.SetHidden(true) }
