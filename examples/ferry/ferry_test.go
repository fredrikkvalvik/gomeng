package main

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/examples/ferry/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// skipper plays the game with the keyboard. It knows what a player can see.
type skipper struct {
	*gametest.Game
	t    *testing.T
	last script.Vec2 // where the boat was in the update before
	via  script.Vec2 // where it goes first
	plan int         // updates until it thinks again
}

// newSkipper returns the game at the start of a day.
func newSkipper(t *testing.T) *skipper {
	s := &skipper{Game: gametest.StartAt(t, scripts.Host(), "day"), t: t}
	s.last = s.boat()
	s.Step()
	return s
}

// place returns where a 3D entity is, whatever it moves with. Only the boat and what is on
// an isle are turned, and nothing asks for the latter.
func place(e script.Entity) script.Vec2 {
	at, _ := script.Get[script.Transform3D](e)
	if up, ok := e.Parent(); ok {
		beside := place(up)
		return script.Vec2{X: beside.X + at.Position.X, Y: beside.Y + at.Position.Z}
	}
	return script.Vec2{X: at.Position.X, Y: at.Position.Z}
}

func (s *skipper) boat() script.Vec2 { return place(s.Find("Boat")) }

func (s *skipper) heading() float64 {
	at, _ := script.Get[script.Transform3D](s.Find("Boat"))
	return at.Rotation.Y
}

// put moves the boat.
func (s *skipper) put(x, z, heading float64) {
	boat := s.Find("Boat")
	at, _ := script.Get[script.Transform3D](boat)
	at.Position, at.Rotation.Y = script.Vec3{X: x, Z: z}, heading
	script.Set(boat, at)
}

// isles are the names, in the order of their pictures, and how far each reaches.
var (
	isles   = []string{"Harbour", "Mill", "Lighthouse", "Orchard", "Chapel"}
	reaches = map[string]float64{"Harbour": 5.6, "Mill": 5, "Lighthouse": 4.2, "Orchard": 5.6, "Chapel": 4.7}
)

// riders returns where those on the boat want to go, by the pictures in the corner.
func (s *skipper) riders() (to []string) {
	for _, name := range []string{"Rider 1", "Rider 2", "Rider 3"} {
		if s.Shown(name) {
			sprite, _ := script.Get[script.Sprite](s.Find(name))
			to = append(to, isles[sprite.Frame])
		}
	}
	return to
}

func (s *skipper) landed() (landed int) {
	s.Field(s.Find("Day"), "Landed", &landed)
	return landed
}

func (s *skipper) hearts() (full int) {
	for _, name := range []string{"Heart 1", "Heart 2", "Heart 3"} {
		if sprite, _ := script.Get[script.Sprite](s.Find(name)); sprite.Frame == 0 {
			full++
		}
	}
	return full
}

// circle is something that the boat goes around.
type circle struct {
	at     script.Vec2
	radius float64
}

func (s *skipper) circles() (all []circle) {
	for _, name := range isles {
		e := s.Find(name)
		all = append(all, circle{place(e), reaches[name] + 1.2})
		jetty := s.Child(e, "Jetty")
		at, _ := script.Get[script.Transform3D](jetty)
		sin, cos := math.Sincos(at.Rotation.Y * math.Pi / 180)
		from := place(jetty)
		for _, along := range []float64{1, 2.4, 3.8} {
			all = append(all, circle{script.Vec2{X: from.X + along*sin, Y: from.Y + along*cos}, 1.7})
		}
	}
	for _, e := range s.All("Rock") {
		all = append(all, circle{place(e), breadth(e) + 1.7})
	}
	for _, e := range s.All("Whale") {
		all = append(all, circle{place(e), 4.5})
	}
	return all
}

// breadth returns how far from the middle of a rock or a whale the boat hits it.
func breadth(e script.Entity) float64 {
	at, _ := script.Get[script.Transform3D](e)
	return 1.1 * at.Scale.X
}

// free says if the boat can be at a place, or would be there without what it is at now.
func free(circles []circle, at script.Vec2) bool {
	for _, c := range circles {
		if c.at.Distance(at) < c.radius {
			return false
		}
	}
	return at.Length() < 39
}

// around returns where to go first on the way to a place: the farthest that it can go to
// in a straight line, on the shortest way over cells of a metre.
func (s *skipper) around(to script.Vec2) script.Vec2 {
	var circles []circle
	for _, c := range s.circles() {
		if c.at.Distance(to) > c.radius {
			circles = append(circles, c) // the last bit goes close to a jetty
		}
	}
	type cell struct{ x, y int }
	cellOf := func(at script.Vec2) cell { return cell{int(math.Round(at.X)), int(math.Round(at.Y))} }
	middle := func(c cell) script.Vec2 { return script.Vec2{X: float64(c.x), Y: float64(c.y)} }
	start, goal := cellOf(s.boat()), cellOf(to)
	next := map[cell]cell{goal: goal} // from each cell to the one after it
	for queue := []cell{goal}; len(queue) > 0; queue = queue[1:] {
		c := queue[0]
		if c == start {
			break
		}
		for _, by := range []cell{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
			n := cell{c.x + by.x, c.y + by.y}
			if _, known := next[n]; known || n != start && middle(n).Distance(s.boat()) > 2 && !free(circles, middle(n)) {
				continue
			}
			next[n] = c
			queue = append(queue, n)
		}
	}
	straight := func(from, to script.Vec2) bool {
		steps := from.Distance(to) * 2
		for i := 1.; i < steps; i++ {
			if !free(circles, from.Mix(to, i/steps)) {
				return false
			}
		}
		return true
	}
	if straight(s.boat(), to) {
		return to
	}
	at, ok := next[start]
	require.True(s.t, ok, "there is no way to %v from %v", to, s.boat())
	for next[at] != at && straight(s.boat(), middle(next[at])) {
		at = next[at]
	}
	return middle(at)
}

// tick steers for one update: towards a place, and slower when that is where it stops.
func (s *skipper) tick(to script.Vec2) {
	if s.plan--; s.plan < 0 {
		s.via, s.plan = s.around(to), 10
	}
	via, at := s.via, s.boat()
	off := math.Remainder(math.Atan2(via.X-at.X, via.Y-at.Y)*180/math.Pi-s.heading(), 360)
	var keys []script.Key
	if off > 4 {
		keys = append(keys, script.KeyLeft)
	} else if off < -4 {
		keys = append(keys, script.KeyRight)
	}
	speed := s.speed()
	left := at.Distance(to)
	switch most := math.Sqrt(2 * 3 * max(left-0.6, 0)); {
	case speed > 1 && s.danger(speed) || speed > most+0.3 || math.Abs(off) > 70 && speed > 2:
		keys = append(keys, script.KeyDown)
	case speed < most && left > 0.8:
		keys = append(keys, script.KeyUp)
	}
	s.Hold(keys...)
	s.Step()
}

// danger says if the boat is about to hit a rock or a whale.
func (s *skipper) danger(speed float64) bool {
	sin, cos := math.Sincos(s.heading() * math.Pi / 180)
	at := s.boat()
	ahead := script.Vec2{X: at.X + sin*0.6*speed, Y: at.Y + cos*0.6*speed}
	for e := range script.All[scripts.Hard](s.Game) {
		if place(e).Distance(ahead) < breadth(e)+1.3 {
			return true
		}
	}
	return false
}

// speed returns how fast the boat went since it was asked before, in the last update.
func (s *skipper) speed() float64 {
	at := s.boat()
	pace := at.Distance(s.last) * 60
	s.last = at
	return pace
}

// berth returns the place beside the jetty of an isle that is closest to the boat.
func (s *skipper) berth(isle script.Entity) script.Vec2 {
	jetty := s.Child(isle, "Jetty")
	at, _ := script.Get[script.Transform3D](jetty)
	sin, cos := math.Sincos(at.Rotation.Y * math.Pi / 180)
	from, best := place(jetty), script.Vec2{X: math.Inf(1)}
	for _, side := range []float64{-2, 2} {
		beside := script.Vec2{X: from.X + 3.6*sin + side*cos, Y: from.Y + 3.6*cos - side*sin}
		if beside.Distance(s.boat()) < best.Distance(s.boat()) {
			best = beside
		}
	}
	return best
}

// waiting counts who waits on an isle.
func (s *skipper) waiting(isle string) (count int) {
	var all []scripts.Waiter
	s.Field(s.Find("Day"), "Waiters", &all)
	for _, waiter := range all {
		if waiter.At.String() == strings.ToLower(isle) {
			count++
		}
	}
	return count
}

// next returns the closest isle where somebody gets on or off, if there is one.
func (s *skipper) next() (isle script.Entity, ok bool) {
	riders := s.riders()
	best := math.Inf(1)
	for _, name := range isles {
		e := s.Find(name)
		useful := slices.Contains(riders, name) || len(riders) < 3 && s.waiting(name) > 0
		if away := s.boat().Distance(s.berth(e)); useful && away < best {
			isle, best, ok = e, away, true
		}
	}
	return isle, ok
}

// sails goes to an isle, and stays until nobody there gets on or off any more.
func (s *skipper) sails(isle script.Entity) {
	s.t.Helper()
	s.plan = 0
	to := s.berth(isle)
	for range 40 * 60 {
		if s.boat().Distance(to) < 1 || s.over() {
			break
		}
		s.tick(to)
	}
	require.True(s.t, s.over() || s.boat().Distance(to) < 1, "the boat did not get to %s: it is at %v", s.Name(isle), s.boat())
	s.Hold()
	for quiet := 0; quiet < 50 && !s.over(); quiet++ {
		before := len(s.riders())
		s.Step()
		if len(s.riders()) != before {
			quiet = 0
		}
	}
	s.last = s.boat()
}

func (s *skipper) over() (over bool) {
	s.Field(s.Find("Day"), "Over", &over)
	return over
}

func TestTheWholeGame(t *testing.T) {
	skipIfShort(t)
	g := gametest.Start(t, scripts.Host())
	g.Wait(0.5)
	assert.True(t, slices.ContainsFunc(g.Sounds(), func(v script.Voice) bool { return v.File.String() == "assets/music.wav" }))
	assert.Equal(t, "Play", g.Selected())
	g.Click("How to play")
	g.Wait(0.5)
	assert.True(t, g.Shown("Help"))
	g.Press(script.KeyEscape)
	assert.False(t, g.Shown("Help"))
	g.Click("Play")
	g.WaitUntil("the day begins", 3, func() bool { return g.Scene() == "day" && !g.Shown("Curtain") })

	s := &skipper{Game: g, t: t}
	s.last = s.boat()
	for !s.over() {
		isle, ok := s.next()
		if !ok {
			s.Step()
			continue
		}
		s.sails(isle)
	}
	assert.Equal(t, 12, s.landed())
	assert.Positive(t, s.hearts())
	var day float64
	s.Field(s.Find("Day"), "Time", &day)
	t.Logf("everybody was home after %.0f seconds", day)
	assert.Greater(t, day, 130., "the game is too short")
	assert.Less(t, day, 215., "a player needs more time than this")
	s.WaitUntil("the results", 4, func() bool { return s.Shown("Results") })
	assert.Equal(t, "Everybody is home!", s.results("Title"))
	s.Wait(0.5)
	s.Press(script.KeyDown)
	assert.Equal(t, "Main menu", s.Selected())
	s.Press(script.KeyEnter)
	s.WaitUntil("the menu", 3, func() bool { return s.Scene() == "menu" })
	s.Wait(0.5)
	assert.Contains(t, s.Find("Best").Text(), "left", "it remembers how well that went")
	assert.Empty(t, s.Logs())
}

// results returns a text of the window at the end.
func (s *skipper) results(name string) string {
	s.t.Helper()
	return s.Child(s.Find("Results"), name).Text()
}

func TestTheSunSets(t *testing.T) {
	s := newSkipper(t)
	morning, _ := script.Get[script.Light](s.All("Sun")[0])
	s.SetField(s.Find("Day"), "Time", 269.5)
	s.Wait(1)
	assert.True(t, s.over())
	evening, _ := script.Get[script.Light](s.All("Sun")[0])
	assert.Less(t, evening.Strength, morning.Strength)
	s.Wait(3)
	assert.True(t, s.Shown("Results"))
	assert.Equal(t, "The sun has set", s.results("Title"))
	at := s.boat()
	s.Hold(script.KeyUp)
	s.Wait(1)
	assert.InDelta(t, 0, at.Distance(s.boat()), 1e-9, "the day is over")
	s.Hold()
	s.Click("Sail again")
	s.WaitUntil("another day", 3, func() bool { return !s.Shown("Results") && !s.Shown("Curtain") })
	assert.False(t, s.over())
	assert.Empty(t, s.Logs())
}

func TestRocksBreakTheBoat(t *testing.T) {
	s := newSkipper(t)
	rock := place(s.Find("Rock"))
	for hearts := 3; hearts > 0; hearts-- {
		require.Equal(t, hearts, s.hearts())
		s.put(rock.X, rock.Y+6, 180)
		s.Hold(script.KeyUp)
		s.WaitUntil("a crash", 3, func() bool { return s.hearts() < hearts })
		assert.Greater(t, rock.Distance(s.boat()), 2.)
		s.Hold()
		s.Wait(2.5)
		assert.Equal(t, script.White(), s.Find("Hull").Tint(), "it blinks only while it is safe")
	}
	assert.True(t, s.over())
	s.Wait(1)
	assert.Equal(t, "The boat has sunk", s.results("Title"))
	hull, _ := script.Get[script.Transform3D](s.Find("Hull"))
	assert.Less(t, hull.Position.Y, -2.)
}

func TestShoresStopTheBoat(t *testing.T) {
	s := newSkipper(t)
	for _, isle := range isles {
		middle := place(s.Find(isle))
		for turn := 0.; turn < 360; turn += 45 {
			sin, cos := math.Sincos(turn * math.Pi / 180)
			s.put(middle.X-9*sin, middle.Y-9*cos, turn)
			s.Hold(script.KeyUp)
			for range 90 {
				s.Step()
				require.Greater(t, middle.Distance(s.boat()), reaches[isle], "the boat is on land at %s", isle)
			}
		}
	}
	assert.Equal(t, 3, s.hearts())
	s.put(39, -30, 90)
	s.Wait(3)
	assert.LessOrEqual(t, s.boat().Distance(script.Vec2{}), 40.001, "that is the edge of the sea")
}

func TestOnlyASlowBoatTakesPeople(t *testing.T) {
	s := newSkipper(t)
	s.Wait(0.1)
	mill := s.Find("Mill")
	require.Equal(t, 1, s.waiting("Mill"))
	var frames []int
	for _, bubble := range s.All("Bubble") {
		sprite, _ := script.Get[script.Sprite](bubble)
		frames = append(frames, sprite.Frame)
	}
	assert.Contains(t, frames, 4, "that is the chapel")

	to := s.berth(mill)
	s.put(to.X, to.Y, 90)
	s.Wait(1)
	assert.Zero(t, s.waiting("Mill"))
	require.Len(t, s.riders(), 1)
	assert.True(t, s.Shown("Seat 1"))
	assert.False(t, s.Shown("Seat 2"))
	assert.True(t, s.Shown("Rider 1"))

	to = s.berth(s.Find("Chapel"))
	s.put(to.X, to.Y, 0)
	s.Wait(1)
	assert.Empty(t, s.riders())
	assert.Equal(t, 1, s.landed())
	assert.Equal(t, "1 of 12 home", s.Find("Count").Text())
}

func TestTheMouseSteersToo(t *testing.T) {
	s := newSkipper(t)
	s.put(5, 10, 90)
	s.Wait(1.5) // for the camera
	at := s.boat()
	s.MoveTo(script.Vec2{X: 430, Y: 230})
	s.HoldMouse(true)
	s.Wait(1.5)
	s.HoldMouse(false)
	moved := s.boat()
	assert.Greater(t, moved.X, at.X+2)
	assert.Greater(t, moved.Y, at.Y+0.5, "further down on the screen is closer to the camera")
}

func TestTurnsTheView(t *testing.T) {
	s := newSkipper(t)
	s.Wait(1)
	camera := func() script.Transform3D {
		at, _ := script.Get[script.Transform3D](s.Find("Camera"))
		return at
	}
	before := s.OnScreen(s.Find("Harbour"))
	s.Press(script.KeyE)
	s.Wait(2)
	assert.InDelta(t, 45, camera().Rotation.Y, 1e-9)
	assert.NotEqual(t, before, s.OnScreen(s.Find("Harbour")))
	boat := s.OnScreen(s.Find("Boat"))
	assert.InDelta(t, 240, boat.X, 1, "it still looks at the boat")
	assert.InDelta(t, 135, boat.Y, 1)
}

func TestPause(t *testing.T) {
	s := newSkipper(t)
	s.Press(script.KeyEscape)
	assert.Zero(t, s.Speed())
	at := s.boat()
	s.Hold(script.KeyW)
	s.Wait(1)
	assert.Equal(t, at, s.boat())
	s.Hold()
	s.Click("Resume")
	s.Hold(script.KeyW)
	s.Wait(1)
	assert.NotEqual(t, at, s.boat())
}
