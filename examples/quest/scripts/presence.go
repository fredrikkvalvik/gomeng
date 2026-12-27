package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Presence{} })
}

// Presence hides its entity depending on the story.
type Presence struct {
	After string // a fact; it is only here after that
	Until string // a fact; it is only here until then
}

func (p *Presence) ScriptName() string { return "QuestPresence" }

func (p *Presence) Handlers() []script.Handler { return []script.Handler{script.On(p.Follow)} }

func (p *Presence) Start(ctx script.Context) { ctx.Announce(StoryAsked{From: ctx.ID()}) }

func (p *Presence) Update(ctx script.Context, dt float64) {}

func (p *Presence) Follow(ctx script.Context, changed StoryChanged) {
	early := p.After != "" && !changed.Tale.Knows(p.After)
	late := p.Until != "" && changed.Tale.Knows(p.Until)
	ctx.SetHidden(early || late)
}
