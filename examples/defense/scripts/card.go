package scripts

import (
	"strconv"

	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/packages/sound"
	"github.com/fredrikkvalvik/gomeng/packages/view"
)

func init() {
	script.Register(func() script.Script { return &Card{} })
}

// rise is how far a card comes up when the pointer is on it, in pixels.
const rise = 3

// Card is a card in the hand. It is played by dropping it on the map.
type Card struct {
	Deal script.SoundRef // what it sounds like when the card is dealt
	Face Face            // the entities that show what is on the card

	state cardState
}

type cardState struct {
	Kind script.Ref[CardKind]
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

func (c *Card) Become(ctx script.Context, dealt Dealt) {
	c.state.Kind = dealt.Kind
	label(ctx, c.Face, cardOf(dealt.Kind))
	sound.Play(ctx, c.Deal)
	ctx.Announce(StatusAsked{Who: ctx.Ref()})
}

// Face is what shows what a card is: one in the hand, or a button that offers one.
type Face struct{ Name, Cost, Picture script.EntityRef }

// label writes on a card what it is.
func label(ctx script.Context, face Face, kind CardKind) {
	write(ctx, face.Name, kind.Name)
	write(ctx, face.Cost, strconv.Itoa(kind.Cost))
	if picture, ok := ctx.Entity(face.Picture); ok {
		script.Set(picture, kind.Look)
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
	cost, ok := ctx.Entity(c.Face.Cost)
	if !ok {
		return
	}
	if cardOf(c.state.Kind).Cost > changed.Energy {
		cost.SetTint(red)
	} else {
		cost.SetTint(script.White())
	}
}

func (c *Card) Lift(ctx script.Context, entered script.PointerEntered) {
	glide(ctx, c.state.Home.Sub(script.Vec2{Y: rise}), 0.1)
	ctx.SetLayer(1)
	card := cardOf(c.state.Kind)
	ctx.Announce(Hinted{Words: card.Name + ": " + card.Words})
}

func (c *Card) Lower(ctx script.Context, left script.PointerLeft) {
	c.goHome(ctx)
	ctx.Announce(Hinted{})
}

// Follow moves the card with the pointer. Over the map, a card that needs a place
// makes room for the marker, which shows what will be there.
func (c *Card) Follow(ctx script.Context, dragged script.Dragged) {
	c.state.Held = true
	ctx.StopAnimation("glide")
	ctx.SetPosition(ctx.Position().Add(dragged.Move))
	place, over := onMap(ctx, dragged.Position)
	if over && cardOf(c.state.Kind).Tower.IsSet() {
		ctx.SetTint(script.Color{R: 1, G: 1, B: 1})
	} else {
		ctx.SetTint(script.White())
	}
	if over {
		ctx.Announce(Aiming{Kind: c.state.Kind, At: place})
	} else {
		ctx.Announce(AimingOver{})
	}
}

// Land goes back to the hand. If the card can be played, Played follows.
func (c *Card) Land(ctx script.Context, ended script.DragEnded) {
	c.state.Held = false
	ctx.SetTint(script.White())
	ctx.Announce(AimingOver{})
	c.goHome(ctx)
	if place, over := onMap(ctx, ended.Position); over {
		ctx.Announce(PlayAsked{Card: ctx.Ref(), Kind: c.state.Kind, At: place})
	}
}

// Where the screen shows the map, between the bar at the top and the piles, in
// pixels.
const (
	mapTop    = 16
	mapBottom = 128
)

// onMap turns a position in the hand into one on the map, and says if the player
// can see the map there.
func onMap(ctx script.Context, p script.Vec2) (at script.Vec2, over bool) {
	hand, there := script.Find[Deck](ctx)
	marker, too := script.Find[Marker](ctx) // it is on the map
	if !there || !too {
		return at, false
	}
	if y := hand.Position().Y + p.Y; y < mapTop || y >= mapBottom {
		return at, false
	}
	return view.Convert(ctx, p, ctx.Ref(), marker.Ref())
}

func (c *Card) Leave(ctx script.Context, played Played) {
	if played.Card.Card == ctx.Ref() {
		ctx.Announce(Hinted{})
		ctx.Destroy(ctx.Ref())
	}
}

func (c *Card) Discard(ctx script.Context, started WaveStarted) { ctx.Destroy(ctx.Ref()) }

func (c *Card) goHome(ctx script.Context) {
	glide(ctx, c.state.Home, 0.2)
	ctx.SetLayer(0)
}

func (c *Card) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Card) LoadState(data []byte) error { return script.Decode(data, &c.state) }
