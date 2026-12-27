package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Director{Pace: 1, Tough: 1, Pause: 1.5} })
}

// Director follows the plan of the run: it says when enemies come, and when the
// run is over. It owns the time and the number of beaten enemies.
type Director struct {
	Time  float64 // seconds since the start; set it to begin later in the plan
	Pace  float64 // how fast the plan goes by, to try a run in less time
	Tough float64 // how many times the health in the plan enemies have
	Pause float64 // seconds from the end of the run to its result

	state directorState
}

type directorState struct {
	Waits     []float64 // seconds until each of the streams brings the next group
	Surprises int       // how many there have been
	Second    int       // the last one that was announced
	Level     int
	Beaten    int
	Over, Won bool
}

func (d *Director) ScriptName() string { return "SwarmDirector" }

func (d *Director) Handlers() []script.Handler {
	return []script.Handler{
		script.On(d.CountBeaten), script.On(d.CountLevel), script.On(d.Win), script.On(d.Lose), script.On(d.End),
	}
}

func (d *Director) Start(ctx script.Context) {
	d.state = directorState{Waits: make([]float64, len(streams)), Level: 1, Second: -1}
	for d.state.Surprises < len(surprises) && surprises[d.state.Surprises].At < d.Time {
		d.state.Surprises++
	}
}

func (d *Director) Update(ctx script.Context, dt float64) {
	if d.state.Over {
		return
	}
	d.Time += dt * d.Pace
	if second := int(d.Time); second != d.state.Second {
		d.state.Second = second
		ctx.Announce(SecondPassed{Seconds: second})
	}
	for i, s := range streams {
		if d.Time < s.From || d.Time >= s.To || i >= len(d.state.Waits) {
			continue
		}
		if d.state.Waits[i] -= dt; d.state.Waits[i] <= 0 {
			d.state.Waits[i] += s.Every
			ctx.Announce(Come{Kind: s.Kind, Count: s.Count, Tough: toughAt(d.Time) * d.Tough})
		}
	}
	if d.state.Surprises < len(surprises) && d.Time >= surprises[d.state.Surprises].At {
		s := surprises[d.state.Surprises]
		d.state.Surprises++
		tough := toughAt(d.Time) * d.Tough
		if s.At == bossTime {
			tough = d.Tough // without that, the boss has exactly the health it has in kinds
			ctx.Play("assets/boss.wav")
		} else {
			ctx.Play("assets/horde.wav")
		}
		ctx.Announce(Come{Kind: s.Kind, Count: s.Count, Tough: tough, Around: true})
		ctx.Announce(Cried{Words: s.Words})
	}
}

func (d *Director) CountBeaten(ctx script.Context, beaten Beaten) {
	d.state.Beaten++
	ctx.Announce(TallyChanged{Beaten: d.state.Beaten})
}

func (d *Director) CountLevel(ctx script.Context, gained LevelGained) { d.state.Level = gained.Level }

func (d *Director) Win(ctx script.Context, beaten BossBeaten) { d.finish(ctx, true) }

func (d *Director) Lose(ctx script.Context, died HeroDied) { d.finish(ctx, false) }

// finish waits a moment, so that the player sees what has happened.
func (d *Director) finish(ctx script.Context, won bool) {
	if d.state.Over {
		return
	}
	d.state.Over, d.state.Won = true, won
	ctx.After(d.Pause, EndDue{})
}

// End also remembers the best result there has ever been.
func (d *Director) End(ctx script.Context, due EndDue) {
	result := Result{Won: d.state.Won, Seconds: int(d.Time), Level: d.state.Level, Beaten: d.state.Beaten}
	var best Result
	if !ctx.Recall(bestResult, &best) || result.betterThan(best) {
		ctx.Store(bestResult, result)
	}
	ctx.Announce(RunEnded{Result: result})
}

func (d *Director) SaveState() ([]byte, error) { return script.Encode(d.state) }

func (d *Director) LoadState(data []byte) error { return script.Decode(data, &d.state) }
