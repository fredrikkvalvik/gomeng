package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Notices{Seconds: 4} })
}

// Notices shows the latest Notice at the bottom of the screen for a while. It goes
// away in scenes without a hero, where it would cover other things.
type Notices struct {
	Seconds float64
	Number  int // of the notice that shows
}

func (n *Notices) ScriptName() string { return "QuestNotices" }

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
	n.Number++
	ctx.After(n.Seconds, NoticeOver{Number: n.Number})
}

func (n *Notices) Hide(ctx script.Context, over NoticeOver) {
	if over.Number == n.Number {
		ctx.SetHidden(true)
	}
}
