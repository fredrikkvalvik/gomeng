package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Card{} })
}

// rise is how far a card comes up when the pointer is on it, in pixels.
const rise = 3

// Card is a card in the hand. It is played by dropping it on the map.
type Card struct{ state cardState }

type cardState struct {
	Name string
	Home script.Vec2 // its place in the hand
	Held bool        // it is being dragged
}

func (c *Card) ScriptName() string { return "Card" }

func (c *Card) Handlers() []script.Handler {
	return []script.Handler{
		script.On(c.Become), script.On(c.Move), script.On(c.CountEnergy),
		script.On(c.Lift), script.On(c.Lower), script.On(c.Follow), script.On(c.Land),
		script.On(c.Leave), script.On(c.Discard),
	}
}

func (c *Card) Update(ctx script.Context, dt float64) {}

func (c *Card) Become(ctx script.Context, dealt Dealt) {
	c.state.Name = dealt.Name
	label(ctx, cardNamed(dealt.Name))
	ctx.Play("assets/deal.wav")
	ctx.Announce(StatusAsked{Who: ctx.ID()})
}

// label writes on a card what it is.
func label(card script.Entity, kind CardKind) {
	write(card, "Name", kind.Name)
	write(card, "Cost", strconv.Itoa(kind.Cost))
	if picture, ok := card.Child("Picture"); ok {
		show(picture, kind.Look)
	}
}

func (c *Card) Move(ctx script.Context, placed Placed) {
	c.state.Home = placed.At
	if !c.state.Held {
		glide(ctx, c.state.Home, 0.3)
	}
}

// CountEnergy makes the cost red if there is too little energy.
func (c *Card) CountEnergy(ctx script.Context, changed StatusChanged) {
	cost, ok := ctx.Child("Cost")
	if !ok {
		return
	}
	if cardNamed(c.state.Name).Cost > changed.Energy {
		cost.SetTint(red)
	} else {
		cost.SetTint(script.White())
	}
}

func (c *Card) Lift(ctx script.Context, entered script.PointerEntered) {
	glide(ctx, script.Vec2{X: c.state.Home.X, Y: c.state.Home.Y - rise}, 0.1)
	ctx.SetLayer(1)
	ctx.Announce(Hinted{Words: c.state.Name + ": " + cardNamed(c.state.Name).Words})
}

func (c *Card) Lower(ctx script.Context, left script.PointerLeft) {
	c.goHome(ctx)
	ctx.Announce(Hinted{})
}

// Follow moves the card with the pointer. Over the map, a card that needs a place
// makes room for the marker, which shows what will be there.
func (c *Card) Follow(ctx script.Context, dragged script.Dragged) {
	if !c.state.Held {
		c.state.Held = true
		ctx.Announce(CardHeld{Held: true})
	}
	ctx.StopAnimation("glide")
	at := ctx.Position()
	ctx.SetPosition(script.Vec2{X: at.X + dragged.Move.X, Y: at.Y + dragged.Move.Y})
	place, over := onMap(ctx, dragged.Position)
	if over && cardNamed(c.state.Name).Does != helps {
		ctx.SetTint(script.Color{R: 1, G: 1, B: 1})
	} else {
		ctx.SetTint(script.White())
	}
	if over {
		ctx.Announce(Aiming{Name: c.state.Name, At: place})
	} else {
		ctx.Announce(AimingOver{})
	}
}

// Land goes back to the hand. If the card can be played, Played follows.
func (c *Card) Land(ctx script.Context, ended script.DragEnded) {
	c.state.Held = false
	ctx.Announce(CardHeld{Held: false})
	ctx.SetTint(script.White())
	ctx.Announce(AimingOver{})
	c.goHome(ctx)
	if place, over := onMap(ctx, ended.Position); over {
		ctx.Announce(PlayAsked{Card: ctx.ID(), Name: c.state.Name, At: place})
	}
}

// unitPixels is how many pixels a unit is, as in main.go. What is Fixed is placed
// in pixels, and everything on the map in units.
const unitPixels = 16

// onMap turns a position in the hand into one on the map, and says if it is there
// and not in the hand or the bar at the top. The hand is Fixed, and the camera never
// moves, so the top left corner of the screen is that of the map.
func onMap(ctx script.Context, p script.Vec2) (at script.Vec2, over bool) {
	hand, there := ctx.Find("Hand")
	ground, too := ctx.Find("Map")
	if !there || !too {
		return at, false
	}
	at.X = (p.X+hand.Position().X)/unitPixels - ground.Position().X
	at.Y = (p.Y+hand.Position().Y)/unitPixels - ground.Position().Y
	return at, at.Y >= 1 && at.Y < 8
}

func (c *Card) Leave(ctx script.Context, played Played) {
	if played.Card.Card == ctx.ID() {
		ctx.Announce(Hinted{})
		ctx.Destroy(ctx.ID())
	}
}

func (c *Card) Discard(ctx script.Context, started WaveStarted) { ctx.Destroy(ctx.ID()) }

func (c *Card) goHome(ctx script.Context) {
	glide(ctx, c.state.Home, 0.2)
	ctx.SetLayer(0)
}

func (c *Card) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Card) LoadState(data []byte) error { return script.Decode(data, &c.state) }
