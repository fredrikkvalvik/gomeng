package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.Register(func() script.Script { return &Story{} })
}

// Story owns the tale, in the global scene. Nothing else can change it: others
// announce what has Happened.
type Story struct{ state Tale }

func (s *Story) ScriptName() string { return "QuestStory" }

func (s *Story) Handlers() []script.Handler {
	return []script.Handler{script.On(s.Begin), script.On(s.Tell), script.On(s.GoOn), script.On(s.Remind)}
}

// Start lets a scene run by itself from the editor.
func (s *Story) Start(ctx script.Context) { s.Begin(ctx, StoryBegan{}) }

func (s *Story) Update(ctx script.Context, dt float64) {}

func (s *Story) Begin(ctx script.Context, began StoryBegan) {
	s.state = newTale()
	ctx.Announce(StoryChanged{Tale: s.state})
}

func (s *Story) Tell(ctx script.Context, asked StoryAsked) {
	ctx.Send(asked.From, StoryChanged{Tale: s.state})
}

func (s *Story) GoOn(ctx script.Context, happened Happened) {
	before := s.state
	s.state = s.state.after(happened)
	ctx.Announce(StoryChanged{Tale: s.state})
	if goal := s.state.Goal(); goal != before.Goal() && goal != "" {
		ctx.Announce(Notice{Text: goal})
	}
}

// Remind shows the goal again in every place.
func (s *Story) Remind(ctx script.Context, arrived Arrived) {
	ctx.Announce(Notice{Text: s.state.Goal()})
}

func (s *Story) SaveState() ([]byte, error) { return script.Encode(s.state) }

func (s *Story) LoadState(data []byte) error { return script.Decode(data, &s.state) }
