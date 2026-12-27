package scripts

import (
	"fmt"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &LevelBar{Width: 320} })
}

// LevelBar shows how far the next level is.
type LevelBar struct{ Width float64 } // of the full bar, in pixels

func (l *LevelBar) ScriptName() string { return "SwarmLevelBar" }

func (l *LevelBar) Handlers() []script.Handler { return []script.Handler{script.On(l.Show)} }

func (l *LevelBar) Update(ctx script.Context, dt float64) {}

func (l *LevelBar) Show(ctx script.Context, changed PointsChanged) {
	fill(ctx, changed.Part, l.Width)
	write(ctx, "Level", fmt.Sprintf("Level %d", changed.Level))
}
