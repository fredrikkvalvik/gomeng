package main

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// climber plays the game with the keyboard. It sees where things are, as a player
// does, and dying fails the test.
type climber struct {
	*gametest.Game
	t    *testing.T
	eyes bool    // it checks what the camera shows
	last float64 // where the hero was in the update before
	fast float64 // how far it went in one update
}

// newClimber returns the game at the start of a scene.
func newClimber(t *testing.T, scene string) *climber {
	c := &climber{Game: gametest.StartAt(t, config, scene), t: t}
	c.tick()
	return c
}

// tick lets one update pass with some keys down.
func (c *climber) tick(keys ...script.Key) {
	c.Hold(keys...)
	c.Step()
	if heroes := c.All("Hero"); len(heroes) > 0 {
		at := heroes[0].Position().X
		c.fast, c.last = at-c.last, at
		if c.eyes && !c.Shown("Curtain") {
			c.sees()
		}
	}
}

// sees checks that the camera shows the hero, on whole pixels, and nothing beyond
// the edges of the map.
func (c *climber) sees() {
	c.t.Helper()
	at := c.Find("Camera").Position()
	columns, rows := c.tiles().Size()
	require.True(c.t, at.X >= 10 && at.X <= float64(columns)-10 && at.Y >= 5.625 && at.Y <= float64(rows)-5.625, "the camera is at %v", at)
	require.Equal(c.t, script.Vec2{X: math.Round(at.X * 16), Y: math.Round(at.Y * 16)}, script.Vec2{X: at.X * 16, Y: at.Y * 16})
	if !c.dead() {
		require.InDelta(c.t, at.X, c.at().X, 10)
		require.InDelta(c.t, at.Y, c.at().Y, 5.625)
	}
}

func (c *climber) waits(seconds float64) {
	for range int(seconds * 60) {
		c.tick()
	}
}

func (c *climber) at() script.Vec2 {
	c.t.Helper()
	return c.Find("Hero").Position()
}

// picture is the animation of the hero that plays.
func (c *climber) picture() string {
	sprite, _ := script.Get[script.Sprite](c.Find("Hero"))
	return sprite.Animation
}

func (c *climber) stands() bool { return c.picture() == "stand" || c.picture() == "run" }

func (c *climber) dead() bool { return c.picture() == "die" }

func (c *climber) tiles() script.Map {
	tiles, ok := c.Find("Map").Map()
	require.True(c.t, ok)
	return tiles
}

// enters waits for the next scene, and for the curtain to open.
func (c *climber) enters(scene string) {
	c.t.Helper()
	for range 3 * 60 {
		if c.Scene() == scene && !c.Shown("Curtain") {
			return
		}
		c.tick()
	}
	require.Fail(c.t, "the scene did not come", scene)
}

func (c *climber) words(name string) string {
	c.t.Helper()
	return c.Find(name).Text()
}

// run is how the script Run counts.
type run struct {
	Lives, Coins, Most int
	Seconds            float64
}

func (c *climber) run() (r run) {
	e := c.Find("Run")
	c.Field(e, "Lives", &r.Lives)
	c.Field(e, "Coins", &r.Coins)
	c.Field(e, "Most", &r.Most)
	c.Field(e, "Seconds", &r.Seconds)
	return r
}

func column(x int) func() float64 { return func() float64 { return float64(x) + 0.5 } }

// towards returns the key that brings the hero to x, and lets go in time to stop.
func (c *climber) towards(x float64) []script.Key {
	speed := c.fast * 60
	switch off := x - c.last - speed*math.Abs(speed)/168.75; {
	case off > 0.125:
		return []script.Key{"ArrowRight"}
	case off < -0.125:
		return []script.Key{"ArrowLeft"}
	}
	return nil
}

// until lets updates pass until something is so.
func (c *climber) until(what string, so func() bool, keys func() []script.Key) {
	c.t.Helper()
	for range 20 * 60 {
		if so() {
			return
		}
		c.tick(keys()...)
		cell := c.tiles().CellAt(c.at())
		require.False(c.t, c.dead(), "died at %d, %d: %s", cell.X, cell.Y, what)
	}
	cell := c.tiles().CellAt(c.at())
	require.Fail(c.t, "it takes too long", "at %d, %d: %s", cell.X, cell.Y, what)
}

func (c *climber) waitFor(what string, so func() bool) {
	c.t.Helper()
	c.until(what, so, func() []script.Key { return nil })
}

// runs goes to a column on foot, and falls if there is no ground.
func (c *climber) runs(x int) {
	c.t.Helper()
	to := column(x)()
	c.until(fmt.Sprintf("run to %d", x), func() bool { return math.Abs(to-c.last) < 0.3125 && c.stands() }, func() []script.Key { return c.towards(to) })
}

// leaps jumps and comes down at x. It holds the key for so many updates.
func (c *climber) leaps(what string, x func() float64, hold int) {
	c.t.Helper()
	up := 0
	c.until(what, func() bool { return up > 1 && c.stands() }, func() []script.Key {
		keys := c.towards(x())
		if up++; up <= hold {
			keys = append(keys, "Space")
		}
		return keys
	})
}

// high and low are for how long the key is held in a jump.
const high, low = 30, 3

func (c *climber) on(x, y int) {
	c.t.Helper()
	cell := c.tiles().CellAt(c.at())
	require.Equal(c.t, y, cell.Y, "it is at %d, %d, and should be at %d, %d", cell.X, cell.Y, x, y)
	require.InDelta(c.t, x, cell.X, 1)
}

func (c *climber) jumps(x, y int) {
	c.t.Helper()
	c.leaps(fmt.Sprintf("jump to %d, %d", x, y), column(x), high)
	c.on(x, y)
}

func (c *climber) hops(x, y int) {
	c.t.Helper()
	c.leaps(fmt.Sprintf("hop to %d, %d", x, y), column(x), low)
	c.on(x, y)
}

// springs goes to a spring, and lands somewhere else.
func (c *climber) springs(spring, x, y int) {
	c.t.Helper()
	c.until(fmt.Sprintf("go to the spring at %d", spring), func() bool { return c.picture() == "jump" }, func() []script.Key { return c.towards(column(spring)()) })
	c.until(fmt.Sprintf("fly to %d, %d", x, y), c.stands, func() []script.Key { return c.towards(column(x)()) })
	c.on(x, y)
}

// beats jumps on the closest goblin when that comes near.
func (c *climber) beats(hold int) {
	c.t.Helper()
	beaten := func(e script.Entity) bool { return e.Scale().Y < 1 }
	goblins := slices.DeleteFunc(c.All("Goblin"), beaten)
	require.NotEmpty(c.t, goblins)
	far := func(e script.Entity) float64 { return math.Abs(e.Position().X - c.last) }
	goblin := slices.MinFunc(goblins, func(a, b script.Entity) int { return cmp.Compare(far(a), far(b)) })
	near := 3.25
	if hold == low {
		near = 2.375
	}
	c.waitFor("wait for a goblin", func() bool { return far(goblin) < near })
	c.leaps("jump on a goblin", func() float64 { return goblin.Position().X }, hold)
	require.True(c.t, beaten(goblin), "it missed the goblin")
}

// boards jumps on a lift when that is in a place.
func (c *climber) boards(lift int, when func(script.Vec2) bool) {
	c.t.Helper()
	e := c.All("Lift")[lift]
	x := func() float64 { return e.Position().X }
	c.waitFor(fmt.Sprintf("wait for lift %d", lift), func() bool { return when(e.Position()) })
	c.leaps(fmt.Sprintf("jump on lift %d", lift), x, high)
	require.InDelta(c.t, e.Position().Y-0.75, c.at().Y, 0.01, "it is not on the lift")
}

// rides stands on a lift until that is in a place.
func (c *climber) rides(lift int, until func(script.Vec2) bool) {
	c.t.Helper()
	e := c.All("Lift")[lift]
	c.waitFor(fmt.Sprintf("ride lift %d", lift), func() bool { return until(e.Position()) })
	require.InDelta(c.t, e.Position().Y-0.75, c.at().Y, 0.01, "it is not on the lift")
}

// steps goes to the left (-1) or right (1) end of a lift.
func (c *climber) steps(lift int, side float64) {
	c.t.Helper()
	e := c.All("Lift")[lift]
	to := func() float64 { return e.Position().X + side*1.375 }
	c.until(fmt.Sprintf("go to the end of lift %d", lift), func() bool { return (to()-c.last)*side < 0.1875 }, func() []script.Key { return c.towards(to()) })
}

// dodges waits until an urchin goes away from where it is in its way.
func (c *climber) dodges(urchin int, clear func(at script.Vec2) bool) {
	c.t.Helper()
	e := c.All("Urchin")[urchin]
	before := clear(e.Position())
	c.waitFor(fmt.Sprintf("wait for urchin %d", urchin), func() bool {
		now := clear(e.Position())
		defer func() { before = now }()
		return now && !before
	})
}

// These say that something is on one side of a column or row.
func leftOf(x float64) func(script.Vec2) bool  { return func(at script.Vec2) bool { return at.X < x } }
func rightOf(x float64) func(script.Vec2) bool { return func(at script.Vec2) bool { return at.X > x } }
func above(y float64) func(script.Vec2) bool   { return func(at script.Vec2) bool { return at.Y < y } }
func below(y float64) func(script.Vec2) bool   { return func(at script.Vec2) bool { return at.Y > y } }

// arrives goes to the goal and into the next scene.
func (c *climber) arrives(x int, next string) {
	c.t.Helper()
	c.runs(x)
	c.enters(next)
}

func (c *climber) climbsLevel1() {
	c.t.Helper()
	c.runs(13)
	c.jumps(16, 14)
	c.jumps(19, 12)
	c.runs(21)
	c.jumps(26, 16)
	c.jumps(27, 15)
	c.beats(high)
	c.runs(41)
	c.jumps(43, 15)
	c.runs(44)
	c.jumps(50, 16)
	c.runs(52)
	c.jumps(56, 16)
	c.jumps(57, 15)
	c.beats(high)
	c.runs(61)
	c.jumps(63, 15)
	c.runs(65)
	c.jumps(69, 16)
	c.jumps(74, 15)
	c.jumps(79, 13)
	c.runs(80)
	c.jumps(84, 11)
	c.runs(87)
	c.beats(high)
	c.runs(94)
	c.jumps(96, 10)
	c.springs(99, 102, 6)
	c.jumps(103, 5)
	c.beats(high)
	c.beats(high)
	c.runs(112)
	c.runs(115)
	c.runs(117)
	c.jumps(118, 15)
	c.runs(120)
	c.beats(high)
	c.runs(128)
	c.boards(0, leftOf(131.5))
	c.rides(0, rightOf(136.5))
	c.jumps(141, 16)
	c.arrives(146, "level2")
}

func (c *climber) climbsLevel2() {
	c.t.Helper()
	c.runs(9)
	c.dodges(0, above(23))
	c.runs(18)
	c.boards(0, leftOf(21.5))
	c.rides(0, rightOf(28.5))
	c.jumps(32, 25)
	c.beats(low)
	c.runs(37)
	c.beats(low)
	c.springs(46, 44, 19)
	c.runs(45)
	c.jumps(49, 16)
	c.runs(55)
	c.jumps(56, 15)
	c.dodges(1, leftOf(60))
	c.jumps(61, 16)
	c.runs(64)
	c.jumps(65, 15)
	c.beats(high)
	c.beats(high)
	c.runs(74)
	c.jumps(75, 15)
	c.boards(1, below(16))
	c.rides(1, above(13))
	c.boards(2, above(14))
	c.rides(2, above(14))
	c.boards(3, above(14))
	c.steps(3, 1)
	c.rides(3, above(12))
	c.jumps(97, 10)
	c.dodges(2, above(8))
	c.runs(102)
	c.dodges(3, above(8))
	c.runs(108)
	c.runs(112)
	c.springs(116, 121, 19)
	c.runs(122)
	c.jumps(126, 25)
	c.jumps(127, 24)
	c.beats(high)
	c.beats(high)
	c.runs(133)
	c.jumps(134, 23)
	c.dodges(4, above(23))
	c.runs(139)
	c.jumps(140, 24)
	c.arrives(145, "level3")
}

func (c *climber) climbsLevel3() {
	c.t.Helper()
	c.runs(8)
	c.jumps(10, 74)
	c.runs(12)
	c.jumps(15, 71)
	c.runs(18)
	c.jumps(21, 68)
	c.runs(24)
	c.jumps(27, 66)
	c.beats(high)
	c.runs(32)
	c.jumps(33, 65)
	c.springs(36, 33, 60)
	c.runs(31)
	c.boards(0, rightOf(26.5))
	c.rides(0, leftOf(13.5))
	c.leaps("leave lift 0", column(8), high) // the next lift can be in between
	c.runs(8)
	c.on(8, 56)
	c.runs(5)
	c.runs(9)
	c.boards(1, below(56))
	c.rides(1, above(47.5))
	c.jumps(16, 46)
	c.runs(18)
	c.jumps(21, 46)
	c.dodges(1, above(45))
	c.runs(25)
	c.jumps(28, 44)
	c.runs(30)
	c.beats(high)
	c.springs(36, 34, 35)
	c.dodges(2, rightOf(33))
	c.springs(32, 29, 29)
	c.runs(26)
	c.boards(2, rightOf(22.5))
	c.steps(2, -1)
	c.rides(2, leftOf(13.5))
	c.jumps(8, 24)
	c.runs(3)
	c.runs(8)
	c.boards(3, below(24))
	c.rides(3, above(15.5))
	c.boards(4, leftOf(16.5))
	c.steps(4, 1)
	c.rides(4, rightOf(24.5))
	c.jumps(29, 13)
	c.runs(31)
	c.jumps(34, 10)
	c.arrives(35, "won")
}

// Plays the whole game with the keyboard, from the main menu to the best time.
func TestTheWholeGame(t *testing.T) {
	skipIfShort(t)
	c := newClimber(t, "menu")
	c.eyes = true
	assert.False(t, c.Shown("Best"))
	c.Click("Continue")
	assert.Equal(t, "menu", c.Scene(), "there is no saved game")
	c.Click("How to play")
	assert.True(t, c.Shown("Help"))
	c.tick("Escape")
	assert.False(t, c.Shown("Help"))
	c.Click("Play")
	c.enters("level1")
	c.climbsLevel1()
	c.climbsLevel2()
	c.climbsLevel3()
	c.waits(0.5)
	assert.Equal(t, "Deaths: 0", c.words("Deaths"))
	assert.Equal(t, "A new best time!", c.words("Best"))
	run := c.run()
	assert.Equal(t, 96, run.Most)
	assert.Equal(t, fmt.Sprintf("Coins: %d of 96", run.Coins), c.words("Coins"))
	assert.Equal(t, 5+run.Coins/25, run.Lives, "25 coins give a life")
	t.Log(c.words("Time"), c.words("Coins"))

	c.Click("Main menu")
	c.enters("menu")
	assert.Contains(t, c.words("Best"), "Best time: ")
	c.tick("Enter")
	c.enters("level1")
	assert.Zero(t, c.run().Coins, "there was nothing to go on with, so it is a new run")
	assert.Empty(t, c.Problem())
	assert.Empty(t, c.Logs())
}

// tiny is what rounding can make of a place, in units.
const tiny = 1e-6

func ids(entities []script.Entity) (ids []string) {
	for _, e := range entities {
		ids = append(ids, e.ID())
	}
	return ids
}

// puts places the hero somewhere, standing still.
func (c *climber) puts(x, y float64) {
	c.Find("Hero").SetPosition(script.Vec2{X: x, Y: y})
	c.last, c.fast = x, 0
}

// However long an update takes, the hero does not get through anything solid.
func TestWallsStopEverything(t *testing.T) {
	c := newClimber(t, "level1")
	tiles := c.tiles()
	for y := range 21 { // a room of 12 by 6 cells, with a ledge in it
		for x := range 20 {
			tile := 0
			if x == 3 || x == 16 || y == 10 || y == 17 {
				tile = 2
			}
			tiles.SetTile(script.Cell{X: x, Y: y}, tile)
		}
	}
	tiles.SetTile(script.Cell{X: 8, Y: 15}, 9)
	const floor, ceiling, left, right = 17 - 0.5, 11 + 0.375, 4 + 0.3125, 16 - 0.3125
	for _, seconds := range []float64{1. / 60, 0.1, 0.5, 2} {
		moves := func(updates int, keys ...script.Key) {
			c.Hold(keys...)
			for range updates {
				c.StepBy(seconds)
				at := c.at()
				require.True(t, at.X >= left-tiny && at.X <= right+tiny && at.Y >= ceiling-tiny && at.Y <= floor+tiny, "it is at %v after an update of %v", at, seconds)
			}
		}
		long := int(math.Ceil(2 / seconds))
		c.puts(6.25, 12.5)
		moves(long)
		assert.InDelta(t, floor, c.at().Y, tiny)
		moves(long, "ArrowRight")
		assert.InDelta(t, right, c.at().X, tiny)
		moves(long, "ArrowLeft", "Space")
		assert.InDelta(t, left, c.at().X, tiny)
		c.puts(8.5, 12.5)
		moves(long)
		assert.InDelta(t, 14.5, c.at().Y, tiny, "it lands on the ledge")
	}
	assert.Empty(t, c.Logs())
}

func TestLedgesLetTheHeroUp(t *testing.T) {
	c := newClimber(t, "level1")
	c.puts(35, 16.5)
	c.waits(0.1)
	c.jumps(35, 13)
	c.waits(0.5)
	c.on(35, 13)
	c.runs(38)
	assert.Equal(t, 16, c.tiles().CellAt(c.at()).Y, "it walks off the end")
	assert.Empty(t, c.Logs())
}

// The hero and its lift move in the same update, so there is no gap or slipping.
func TestLiftsCarry(t *testing.T) {
	c := newClimber(t, "level2")
	for _, i := range []int{0, 1} { // one goes sideways, one up and down
		lift := c.All("Lift")[i]
		at := lift.Position()
		c.puts(at.X+0.625, at.Y-0.875)
		c.waits(0.2)
		aside := c.at().X - lift.Position().X
		for range 200 {
			c.tick()
			require.InDelta(t, lift.Position().X+aside, c.at().X, 0.001)
			require.InDelta(t, lift.Position().Y-0.75, c.at().Y, 0.001)
		}
		assert.NotEqual(t, at, lift.Position())
	}
	assert.Empty(t, c.Logs())
}

func TestForgivesAJump(t *testing.T) {
	c := newClimber(t, "level1")
	const ground = 16.5
	stand := func() {
		c.puts(6.25, ground)
		c.waits(1) // it may still have been on its way up
	}
	// top returns how high the hero gets with the key held for so many updates.
	top := func(hold int) float64 {
		stand()
		highest := 0.
		for i := range 60 {
			if i < hold {
				c.tick("Space")
			} else {
				c.tick()
			}
			highest = max(highest, ground-c.at().Y)
		}
		return highest
	}
	stand()
	c.tick("Space")
	assert.Less(t, c.at().Y, ground, "it jumps in the update in which the key goes down")
	assert.InDelta(t, 3.5, top(40), 0.0625)
	assert.InDelta(t, 1.375, top(1), 0.1875)
	assert.Greater(t, top(8), top(1)+0.625)
	assert.Less(t, top(8), 3.125)

	// late returns if it can still jump so many updates after it left an edge.
	late := func(updates int) bool {
		stand()
		c.puts(21.8125, 12.5) // at the end of the ground, above a pit
		c.waits(0.1)
		for c.stands() {
			c.tick("ArrowRight")
		}
		for range updates - 1 {
			c.tick("ArrowRight")
		}
		c.tick("ArrowRight", "Space")
		return c.picture() == "jump"
	}
	assert.True(t, late(1))
	assert.True(t, late(4))
	assert.False(t, late(7))

	// early returns if it jumps when it lands so many updates after the key.
	early := func(updates int) bool {
		stand()
		c.puts(6.25, ground-3.75)
		c.tick()
		for landing := 0; ; landing++ { // it falls 3.75 units in 23 updates
			if landing == 23-updates {
				c.tick("Space")
			} else {
				c.tick()
			}
			if c.picture() == "jump" {
				return true
			}
			if landing > 40 {
				return false
			}
		}
	}
	assert.True(t, early(2))
	assert.True(t, early(5))
	assert.False(t, early(12))
	assert.Empty(t, c.Logs())
}

func TestEnemies(t *testing.T) {
	c := newClimber(t, "level2")
	goblin := c.All("Goblin")[0]
	at := goblin.Position()
	c.puts(at.X, at.Y-1.5)
	for range 60 {
		c.tick()
	}
	assert.NotContains(t, ids(c.All("Goblin")), goblin.ID())
	assert.Equal(t, 5, c.run().Lives)

	goblin = c.All("Goblin")[0]
	c.puts(goblin.Position().X-0.5, goblin.Position().Y)
	c.tick()
	assert.True(t, c.dead(), "from the side, it hurts")
	assert.Equal(t, 4, c.run().Lives)
	c.waits(1.2)
	assert.False(t, c.dead())

	urchin := c.All("Urchin")[0]
	at = urchin.Position()
	c.puts(at.X, at.Y-1.25)
	c.waits(0.5)
	assert.True(t, c.dead(), "an urchin hurts from above too")
	assert.Empty(t, c.Logs())
}

func TestDyingAndSaving(t *testing.T) {
	c := newClimber(t, "menu")
	c.Click("Play")
	c.enters("level1")
	start := c.at()
	pit := func() {
		c.puts(23, 15)
		c.waits(0.7)
		assert.True(t, c.dead())
	}
	c.puts(10.5, start.Y)
	c.waits(0.2)
	assert.Equal(t, 1, c.run().Coins)
	pit()
	c.waits(1.2)
	assert.InDelta(t, start.X, c.at().X, 0.1, "it is back at the start")
	assert.Equal(t, "4", c.words("Lives"))

	flag := c.All("Checkpoint")[0].Position()
	c.puts(flag.X, flag.Y)
	c.waits(1)
	pit()
	c.waits(2)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "it is back at the checkpoint")
	coins := len(c.All("Coin"))

	c.tick("Escape")
	assert.True(t, c.Shown("Pause menu"))
	before := c.run().Seconds
	c.tick("ArrowRight")
	c.waits(0.5)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "nothing moves in a pause")
	assert.Equal(t, before, c.run().Seconds)
	c.tick("Escape")
	assert.False(t, c.Shown("Pause menu"))
	c.waits(0.1)
	c.tick("Escape")
	height := c.at().Y
	c.tick("Space")
	assert.False(t, c.Shown("Pause menu"))
	for range 10 {
		c.tick("Space")
		assert.Equal(t, height, c.at().Y, "Space has pressed Resume, and is no jump")
	}
	c.runs(84)
	c.tick("Escape")
	c.Click("Main menu")
	c.enters("menu")
	c.waits(1.5)

	c.Click("Continue")
	c.enters("level1")
	c.waits(0.1)
	assert.InDelta(t, flag.X, c.at().X, 0.1, "it goes on from the checkpoint")
	assert.Len(t, c.All("Coin"), coins)
	run := c.run()
	assert.Equal(t, 1, run.Coins)
	assert.Equal(t, 3, run.Lives, "lives do not come back")
	assert.Equal(t, "3", c.words("Lives"))

	for range 2 {
		pit()
		c.waits(1.2)
	}
	pit()
	c.enters("over")
	assert.Equal(t, "Deaths: 5", c.words("Deaths"))
	c.tick("Space")
	assert.Empty(t, c.Selected(), "that was meant as a jump")
	c.waits(0.5)
	assert.Equal(t, "Play again", c.Selected())
	c.tick("Space")
	c.enters("level1")
	run = c.run()
	assert.Equal(t, 5, run.Lives)
	assert.Zero(t, run.Coins)
	assert.Empty(t, c.Problem())
	assert.Empty(t, c.Logs())
}

// What is on the screen in every scene must be all there.
func TestFitsOnTheScreen(t *testing.T) {
	c := newClimber(t, "menu")
	fits := func(name string) {
		t.Helper()
		first, last := c.Covers(c.Find(name))
		assert.True(t, first.X >= 0 && first.Y >= 0 && last.X <= 320 && last.Y <= 180, "%s is from %v to %v", name, first, last)
	}
	fits("Main menu")
	c.Click("How to play")
	fits("Window")
	c.Click("Got it")
	c.Click("Play")
	c.enters("level1")
	c.tick()
	fits("Hud")
	fits("Banner")
	for _, name := range []string{"level2", "level3", "won", "over"} {
		c = newClimber(t, name)
		c.waits(0.1)
		if name == "won" || name == "over" {
			fits("Results")
		} else {
			fits("Banner")
		}
	}
	assert.Empty(t, c.Logs())
}
