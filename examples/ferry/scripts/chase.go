package scripts

import (
	"math"

	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func init() {
	script.Register(func() script.Script { return &Chase{Tilt: 40, Away: 60, Haste: 5, Ahead: 0.5} })
}

// Chase keeps a camera without perspective over the boat. The player turns it.
type Chase struct {
	TurnLeft, TurnRight script.ActionRef

	Tilt  float64 // how steep it looks down, in degrees
	Away  float64 // how far it is from the boat, in metres
	Haste float64 // how soon it is where the boat is: the higher, the sooner
	Ahead float64 // it looks at where the boat will be in so many seconds

	state chaseState
}

type chaseState struct {
	At, Last script.Vec2
	Turn     float64 // that it has now
	Want     float64 // that it goes to
	Shake    float64
	Hearts   int // that the boat had
}

// pixel is the size of one on the screen, in metres: there are 16 in each. The camera
// moves by whole ones, or else what stands still would flicker.
const pixel = 1.0 / 16

func (c *Chase) ScriptName() string { return "Chase" }

func (c *Chase) Start(ctx script.Context) {
	if boat, ok := script.Find[Boat](ctx); ok {
		at := flat(placeOf(ctx, boat))
		c.state = chaseState{At: at, Last: at}
		c.place(ctx, 0)
	}
}

func (c *Chase) Handlers() []script.Handler {
	return []script.Handler{script.On(c.Type), script.On(c.Hit)}
}

func (c *Chase) Type(ctx script.Context, pressed script.KeyPressed) {
	switch {
	case pressed.Is(c.TurnLeft):
		c.state.Want -= 45
	case pressed.Is(c.TurnRight):
		c.state.Want += 45
	}
}

func (c *Chase) Hit(ctx script.Context, hull HullChanged) {
	if hull.Hearts < c.state.Hearts {
		c.state.Shake = 0.35
	}
	c.state.Hearts = hull.Hearts
}

func (c *Chase) Update(ctx script.Context, dt float64) {
	boat, ok := script.Find[Boat](ctx)
	if !ok || dt == 0 {
		return
	}
	at := flat(placeOf(ctx, boat))
	to := at.Add(at.Sub(c.state.Last).Mul(c.Ahead / dt))
	c.state.Last = at
	c.state.At = c.state.At.Mix(to, script.Closer(c.Haste, dt))
	c.state.Turn = script.Mix(c.state.Turn, c.state.Want, script.Closer(9, dt))
	if math.Abs(c.state.Turn-c.state.Want) < 0.05 {
		c.state.Turn = c.state.Want
	}
	c.state.Shake = max(c.state.Shake-dt, 0)
	c.place(ctx, 0.25*c.state.Shake*math.Sin(60*c.state.Shake))
}

// place puts the camera behind and above what it looks at.
func (c *Chase) place(ctx script.Context, shake float64) {
	place, _ := script.Get[script.Transform3D](ctx)
	place.Rotation = script.Vec3{X: -c.Tilt, Y: c.state.Turn}
	back := place.Front() // of a camera, that is the way it does not look
	right := script.Transform3D{Rotation: script.Vec3{Y: c.state.Turn + 90}}.Front()
	above := back.Cross(right)
	at := up(c.state.At, 0)
	whole := func(v float64) float64 { return math.Round(v/pixel) * pixel }
	at = right.Mul(whole(at.Dot(right)) + whole(shake)).Add(above.Mul(whole(at.Dot(above)))).Add(back.Mul(c.Away))
	place.Position = at
	script.Set(ctx, place)
}

func (c *Chase) SaveState() ([]byte, error) { return script.Encode(c.state) }

func (c *Chase) LoadState(data []byte) error { return script.Decode(data, &c.state) }
