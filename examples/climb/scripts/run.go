package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Run{First: 5, Prize: 25} })
}

// Run owns the lives, the coins and the time, from the first level to the last.
// It is in the global scene, so they stay when the scene switches. Nothing else
// can change them.
type Run struct {
	First int // the lives at the start
	Prize int // how many coins give another life

	Level script.SceneRef // the first one
	Over  script.SceneRef // when no life is left
	Life  script.SoundRef // for another life

	Lives   int
	Coins   int
	Most    int // the coins there have been so far
	Deaths  int
	Seconds float64
	Running bool // the time counts
}

func (r *Run) ScriptName() string { return "Run" }

func (r *Run) Handlers() []script.Handler {
	return []script.Handler{
		script.On(r.Begin), script.On(r.BeginLevel), script.On(r.TakeCoin), script.On(r.TakeLife),
		script.On(r.GoOn), script.On(r.StopAtGoal), script.On(r.StopAtScene), script.On(r.Tell),
	}
}

func (r *Run) Update(ctx script.Context, dt float64) {
	if !r.Running {
		return
	}
	before := int(r.Seconds)
	r.Seconds += dt
	if int(r.Seconds) != before {
		r.tell(ctx)
	}
}

func (r *Run) Begin(ctx script.Context, begun RunBegun) {
	r.Lives, r.Coins, r.Most, r.Deaths, r.Seconds, r.Running = r.First, 0, 0, 0, 0, false
	ctx.DeleteGame(savedRun)
	ctx.Announce(SceneAsked{Scene: r.Level})
}

func (r *Run) BeginLevel(ctx script.Context, begun LevelBegun) {
	if r.Lives == 0 {
		r.Lives = r.First // the level was started by itself, from the editor
	}
	r.Most += begun.Coins
	r.Running = true
	r.tell(ctx)
}

func (r *Run) TakeCoin(ctx script.Context, taken CoinTaken) {
	r.Coins++
	if r.Coins%r.Prize == 0 {
		r.Lives++
		ctx.Play(r.Life)
	}
	r.tell(ctx)
}

func (r *Run) TakeLife(ctx script.Context, died HeroDied) {
	r.Lives--
	r.Deaths++
	r.tell(ctx)
	ctx.After(1, ReturnDue{})
}

func (r *Run) GoOn(ctx script.Context, due ReturnDue) {
	if r.Lives > 0 {
		ctx.Announce(HeroReturned{})
		return
	}
	ctx.DeleteGame(savedRun)
	ctx.Announce(SceneAsked{Scene: r.Over})
}

func (r *Run) StopAtGoal(ctx script.Context, reached GoalReached) { r.Running = false }

func (r *Run) StopAtScene(ctx script.Context, asked SceneAsked) { r.Running = false }

func (r *Run) Tell(ctx script.Context, asked RunAsked) { r.tell(ctx) }

func (r *Run) tell(ctx script.Context) {
	ctx.Announce(RunChanged{Lives: r.Lives, Coins: r.Coins, Most: r.Most, Deaths: r.Deaths, Seconds: r.Seconds})
}
