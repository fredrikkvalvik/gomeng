package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Card{} })
}

// rise is how far a card comes up when the pointer is on it. It is in pixels,
// because the hand is Fixed. The lower edge is then at that of the screen.
const rise = 14

// Card can be dragged onto a field to play it.
type Card struct {
	Name string
	Cost int

	state cardState
}

type cardState struct{ Home script.Vec2 }

func (c *Card) ScriptName() string { return "Card" }

func (c *Card) Handlers() []script.Handler {
	return []script.Handler{
		script.On(c.Become), script.On(c.Lift), script.On(c.Lower),
		script.On(c.Follow), script.On(c.Land), script.On(c.Ask), script.On(c.Leave), script.On(c.Discard),
	}
}

// Start lets the card come in from the lower right.
func (c *Card) Start(ctx script.Context) {
	c.state.Home = ctx.Position()
	ctx.SetPosition(script.Vec2{X: 200, Y: 60})
	glide(ctx, c.state.Home, 0.4)
	ctx.Play("assets/deal.wav")
}

func (c *Card) Update(ctx script.Context, dt float64) {}

// Become makes this the card that the hand has dealt.
func (c *Card) Become(ctx script.Context, dealt Dealt) {
	c.Name, c.Cost = dealt.Name, dealt.Cost
	label(ctx, dealt)
}

// label writes on a card what it is.
func label(card script.Entity, dealt Dealt) {
	if name, ok := card.Child("Name"); ok {
		name.SetText(dealt.Name)
	}
	if cost, ok := card.Child("Cost"); ok {
		cost.SetText(strconv.Itoa(dealt.Cost))
	}
}

func (c *Card) Lift(ctx script.Context, entered script.PointerEntered) {
	glide(ctx, script.Vec2{X: c.state.Home.X, Y: c.state.Home.Y - rise}, 0.12)
	ctx.SetLayer(1)
}

func (c *Card) Lower(ctx script.Context, left script.PointerLeft) { c.goHome(ctx) }

func (c *Card) Follow(ctx script.Context, dragged script.Dragged) {
	ctx.StopAnimation("glide")
	at := ctx.Position()
	ctx.SetPosition(script.Vec2{X: at.X + dragged.Move.X, Y: at.Y + dragged.Move.Y})
}

// Land goes back to the hand. If the card was dropped on a free field, Invited
// follows.
func (c *Card) Land(ctx script.Context, ended script.DragEnded) { c.goHome(ctx) }

func (c *Card) Ask(ctx script.Context, invited Invited) {
	ctx.Announce(PlayAsked{Card: ctx.ID(), Field: invited.Field, Name: c.Name, Cost: c.Cost})
}

func (c *Card) Leave(ctx script.Context, played Played) {
	ctx.Play("assets/play.wav")
	ctx.Destroy(ctx.ID())
}

func (c *Card) Discard(ctx script.Context, ended TurnEnded) { ctx.Destroy(ctx.ID()) }

func (c *Card) goHome(ctx script.Context) {
	glide(ctx, c.state.Home, 0.2)
	ctx.SetLayer(0)
}

func (c *Card) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Card) LoadState(data []byte) error { return script.Decode(data, &c.state) }
