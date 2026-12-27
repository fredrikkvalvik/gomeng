package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &BossBar{Width: 200} })
}

// BossBar shows how much health the boss has, once it is there.
type BossBar struct{ Width float64 } // of the full bar, in pixels

func (b *BossBar) ScriptName() string { return "SwarmBossBar" }

func (b *BossBar) Handlers() []script.Handler { return []script.Handler{script.On(b.Show)} }

func (b *BossBar) Update(ctx script.Context, dt float64) {}

func (b *BossBar) Show(ctx script.Context, hurt BossHurt) {
	ctx.SetHidden(false)
	fill(ctx, hurt.Part, b.Width)
}
