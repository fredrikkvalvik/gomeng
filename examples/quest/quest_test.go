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
	"github.com/fredrikkvalvik/gomeng/examples/quest/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// quester plays the game with the keyboard.
type quester struct {
	*gametest.Game
	t *testing.T
}

func newQuester(t *testing.T) *quester {
	q := &quester{gametest.Start(t, scripts.Host()), t}
	q.wait(1)
	return q
}

// begins starts a new game and reads what it begins with.
func (q *quester) begins() {
	q.t.Helper()
	q.chooses("New game")
	q.until("the village", func() bool { return q.Shown("Dialogue") })
	q.reads()
}

func (q *quester) ends() {
	q.t.Helper()
	assert.Empty(q.t, q.Problem())
	assert.Empty(q.t, q.Logs())
}

func (q *quester) wait(updates int) {
	for range updates {
		q.holds()
	}
}

// holds lets one update pass with keys down.
func (q *quester) holds(keys ...script.Key) {
	q.Hold(keys...)
	q.Step()
}

func (q *quester) types(key script.Key) {
	q.Hold()
	q.Press(key)
}

func (q *quester) until(what string, done func() bool) {
	q.t.Helper()
	q.Hold()
	q.WaitUntil(what, 20, done)
}

// in returns something in a window.
func (q *quester) in(window, name string) script.Entity {
	q.t.Helper()
	child, ok := q.Find(window).Child(name)
	require.True(q.t, ok, "%s in %s", name, window)
	return child
}

func (q *quester) words(window, name string) string {
	q.t.Helper()
	return q.in(window, name).Text()
}

// tune is the music that plays.
func (q *quester) tune() string {
	return strings.TrimSuffix(strings.TrimPrefix(q.Music(), "assets/music-"), ".wav")
}

// open returns the window on top.
func (q *quester) open() string {
	for _, window := range []string{"Help", "Dialogue", "Bag window", "Pause menu", "Fight", "Ending", "Main menu"} {
		if q.Shown(window) {
			return window
		}
	}
	return ""
}

// chooses goes to a button of the window on top and presses it.
func (q *quester) chooses(button string) {
	q.t.Helper()
	window := q.open()
	require.NotEmpty(q.t, window)
	q.fits(window)
	q.in(window, button)
	for range 10 {
		if q.Selected() == button {
			q.types("Enter")
			return
		}
		q.types("ArrowDown")
	}
	require.Fail(q.t, button+" cannot be chosen in "+window)
}

// fits checks that every text of a window stays inside of its button or panel.
func (q *quester) fits(window string) {
	q.t.Helper()
	parent, ok := q.Find(window), true
	texts := q.textsIn(parent.ID())
	for _, e := range texts {
		words := e.Text()
		first, last := q.Covers(e)
		e.SetText("")
		around, end := q.Covers(e) // the button that the text is on
		e.SetText(words)
		margin := 0.
		if around == end {
			if parent, ok = e.Parent(); !ok {
				continue
			}
			around, end = q.Covers(parent)
			margin = 2
		}
		if around == end {
			continue // there is nothing around it
		}
		assert.GreaterOrEqual(q.t, first.X, around.X+margin, words)
		assert.LessOrEqual(q.t, last.X, end.X-margin, words)
		assert.GreaterOrEqual(q.t, first.Y, around.Y, words)
		assert.LessOrEqual(q.t, last.Y, end.Y, words)
	}
}

// textsIn returns everything with a text that moves with an entity.
func (q *quester) textsIn(window string) (texts []script.Entity) {
	var inside func(e script.Entity) bool
	inside = func(e script.Entity) bool {
		parent, ok := e.Parent()
		return ok && (parent.ID() == window || inside(parent))
	}
	for _, e := range q.Entities() {
		if e.Text() != "" && inside(e) {
			texts = append(texts, e)
		}
	}
	return texts
}

// reads goes through a talk, giving these answers, and returns what was said.
func (q *quester) reads(answers ...string) string {
	q.t.Helper()
	var said []string
	for q.Shown("Dialogue") {
		q.fits("Dialogue")
		said = append(said, q.words("Dialogue", "Words"))
		if q.in("Dialogue", "Choices").Hidden() {
			q.types("Space")
			continue
		}
		require.NotEmpty(q.t, answers, said)
		chosen := ""
		for _, number := range []string{"1", "2", "3"} {
			if strings.HasPrefix(q.words("Dialogue", number), answers[0]) {
				chosen = number
			}
		}
		require.NotEmpty(q.t, chosen, answers[0])
		answers = answers[1:]
		q.chooses(chosen)
	}
	assert.Empty(q.t, answers)
	return strings.Join(said, "\n")
}

func (q *quester) hero() script.Entity {
	q.t.Helper()
	return q.Find("Hero")
}

func (q *quester) tiles() script.Map {
	q.t.Helper()
	tiles, ok := q.Find("Map").Map()
	require.True(q.t, ok)
	return tiles
}

// thing checks that there is something in a cell that the hero can use.
func (q *quester) thing(name string, x, y int) {
	q.t.Helper()
	require.True(q.t, slices.ContainsFunc(q.All(name), func(e script.Entity) bool {
		return !e.Hidden() && q.tiles().CellAt(e.Position()) == script.Cell{X: x, Y: y}
	}), "%s in %d, %d", name, x, y)
}

// isThere says if there still is an entity with an ID.
func (q *quester) isThere(id string) bool {
	return slices.ContainsFunc(q.Entities(), func(e script.Entity) bool { return e.ID() == id })
}

// rules says where the hero can walk.
func (q *quester) rules() script.PathRules {
	rules := script.PathRules{Walls: []string{"wall", "water"}}
	if trees := q.All("Trees"); len(trees) > 0 {
		tiles, ok := trees[0].Map()
		require.True(q.t, ok)
		rules.Maps = []script.Map{tiles}
	}
	for _, e := range q.Group("solid") {
		if !e.Hidden() {
			rules.Blocked = append(rules.Blocked, q.tiles().CellAt(e.Position()))
		}
	}
	return rules
}

// pixel is the size of one, in units.
const pixel = 1. / 16

// walks goes to a cell with the keys, and fights what comes in between. It says
// if the hero got there, and not to another scene instead.
func (q *quester) walks(x, y int) bool {
	q.t.Helper()
	place := q.Scene()
	for range 60 * 60 {
		if q.Shown("Fight") {
			require.True(q.t, q.fights(), "it is lost")
		}
		if q.Scene() != place {
			return false
		}
		at := q.hero().Position()
		from, to := q.tiles().CellAt(at), script.Cell{X: x, Y: y}
		next := to
		if from != to {
			way, ok := q.tiles().Path(from, to, q.rules())
			require.True(q.t, ok, "there is no way from %v to %v", from, to)
			next = way[0]
		}
		middle := q.tiles().Center(next)
		var keys []script.Key
		if at.X < middle.X-pixel {
			keys = append(keys, "ArrowRight")
		} else if at.X > middle.X+pixel {
			keys = append(keys, "A")
		}
		if at.Y < middle.Y-pixel {
			keys = append(keys, "S")
		} else if at.Y > middle.Y+pixel {
			keys = append(keys, "ArrowUp")
		}
		if len(keys) == 0 && from == to {
			return true
		}
		q.holds(keys...)
	}
	require.Fail(q.t, "the hero does not get there", "%d, %d", x, y)
	return false
}

// travels walks to an exit, and waits for the hero in the other scene.
func (q *quester) travels(x, y int, scene string) {
	q.t.Helper()
	require.False(q.t, q.walks(x, y), "the exit does nothing")
	q.until(scene, func() bool { return q.Scene() == scene && len(q.All("Hero")) > 0 })
}

// uses walks to a free cell beside something, turns to it and uses it.
func (q *quester) uses(name string, x, y int) {
	q.t.Helper()
	q.thing(name, x, y)
	sides := []struct {
		x, y int
		key  script.Key
	}{{x, y + 1, "ArrowUp"}, {x - 1, y, "ArrowRight"}, {x + 1, y, "ArrowLeft"}, {x, y - 1, "ArrowDown"}}
	for _, side := range sides {
		at := q.tiles().CellAt(q.hero().Position())
		cell := script.Cell{X: side.x, Y: side.y}
		if _, ok := q.tiles().Path(at, cell, q.rules()); !ok && at != cell {
			continue
		}
		require.True(q.t, q.walks(side.x, side.y))
		for range 5 {
			q.holds(side.key)
		}
		q.types("E")
		return
	}
	require.Fail(q.t, "there is no way to the "+name)
}

// stats returns the lines in the bag that say how the hero is.
func (q *quester) stats() string { return q.words("Bag window", "Stats") }

func (q *quester) has(item string) bool {
	q.t.Helper()
	for _, slot := range []string{"1", "2", "3", "4", "5", "6", "7", "8"} {
		if e := q.in("Bag window", slot); !e.Hidden() && strings.HasPrefix(q.words("Bag window", slot), item) {
			return true
		}
	}
	return false
}

// fights plays a fight with some sense, and says if it was won.
func (q *quester) fights() bool {
	q.t.Helper()
	free := func(button string) bool {
		e := q.in("Fight", button)
		return !e.Hidden() && !e.Disabled()
	}
	number := func(name string) (now, most int) {
		words := strings.Fields(q.words("Fight", name))
		left, right, _ := strings.Cut(words[len(words)-1], "/")
		return atoi(left), atoi(right)
	}
	for range 100 {
		q.until("a turn", func() bool { return free("Attack") || free("Next") })
		words := q.words("Fight", "Words")
		if free("Next") {
			q.chooses("Next")
			assert.False(q.t, q.Shown("Fight"))
			assert.Zero(q.t, q.loud("found.wav"), "a fight has its own sounds")
			return strings.HasPrefix(words, "You win")
		}
		health, most := number("Hero name")
		spirit, _ := number("Spirit")
		switch {
		case strings.HasPrefix(words, "Something big") && spirit > 0:
			q.chooses("Skill")
			q.chooses("2")
		case health*5 < most*2 && free("Item") && (q.has("Potion") || q.has("Honey cake")):
			q.chooses("Item")
			for _, slot := range []string{"1", "2", "3"} {
				if name := q.words("Fight", slot); strings.HasPrefix(name, "Potion") || strings.HasPrefix(name, "Honey") {
					q.chooses(slot)
					break
				}
			}
		case spirit > 2:
			q.chooses("Skill")
			q.chooses("1")
		default:
			q.chooses("Attack")
		}
	}
	require.Fail(q.t, "the fight never ends")
	return false
}

func atoi(s string) (n int) {
	for _, digit := range s {
		n = n*10 + int(digit-'0')
	}
	return n
}

// Plays the whole quest with the keyboard, from the main menu to the end.
func TestTheWholeGame(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.chooses("How to play")
	assert.Equal(t, "Help", q.open())
	q.fits("Help")
	q.types("Escape")
	assert.Equal(t, "Main menu", q.open())
	q.begins()

	assert.Equal(t, "Talk to Runa, by the well", q.words("Notices", "Words"))

	q.uses("Person", 26, 12)
	assert.Contains(t, q.reads(), "Halt!")
	q.uses("Person", 15, 11)
	assert.Contains(t, q.reads("That sounds dangerous."), "Think about it")
	q.uses("Person", 15, 11)
	assert.Contains(t, q.reads("I will find it."), "changed your mind")
	assert.Equal(t, "Find the bell in the cave", q.words("Notices", "Words"))
	q.uses("Person", 19, 19)
	assert.Contains(t, q.reads(), "two potions")
	q.uses("Person", 7, 17)
	assert.Contains(t, q.reads(), "without a hammer")
	q.uses("Chest", 21, 24)
	assert.Contains(t, q.reads(), "You got the Potion!")
	assert.Contains(t, q.stats(), "Coins 5")
	q.uses("Person", 26, 11)
	assert.Contains(t, q.reads(), "Go on, then", "Odd has stepped aside")

	q.travels(36, 3, "cave")
	assert.Equal(t, "cave", q.tune())
	q.uses("Chest", 13, 19)
	q.reads()
	q.uses("Thing", 27, 25)
	assert.Contains(t, q.reads(), "TOR")
	q.uses("Thing", 37, 20)
	assert.Contains(t, q.reads(), "It is locked")
	q.uses("Chest", 25, 7)
	assert.Contains(t, q.reads(), "You got the Iron key!")
	q.uses("Chest", 4, 10)
	q.reads()

	q.travels(8, 36, "village")
	q.uses("Person", 7, 17)
	assert.Contains(t, q.reads(), "My hammer!")
	assert.Contains(t, q.stats(), "Steel sword")
	assert.False(t, q.has("Hammer"))
	q.uses("Person", 19, 19)
	assert.Contains(t, q.reads("Rest"), "As good as new")
	q.uses("Person", 19, 19)
	assert.Contains(t, q.reads("A potion"), "all at once")

	q.travels(36, 3, "cave")
	q.uses("Thing", 37, 20)
	assert.Contains(t, q.reads(), "The key turns")
	assert.False(t, q.has("Iron key"))
	q.walks(37, 9)
	assert.True(t, q.has("Silver bell"))
	assert.Equal(t, "Bring the bell to Runa", q.words("Notices", "Words"))
	q.travels(8, 36, "village")
	q.uses("Person", 15, 11)
	assert.Contains(t, q.reads(), "You have it!")
	q.until("the end", func() bool { return q.Shown("Ending") })
	q.wait(1)
	q.fits("Ending")
	assert.False(t, q.Shown("Notices"), "it would cover the button")
	assert.Contains(t, q.words("Ending", "Score"), "You ended at level")
	q.wait(90)
	q.chooses("Main menu")
	q.until("the main menu", func() bool { return q.Scene() == "menu" })
	q.wait(1)
	assert.False(t, q.usable("Continue"), "there is nothing left to continue")
	q.ends()
}

// usable says if a button of the main menu is there and can be pressed.
func (q *quester) usable(button string) bool {
	e := q.in("Main menu", button)
	return !e.Hidden() && !e.Disabled()
}

// stands puts the hero somewhere, to save the walk.
func (q *quester) stands(x, y int) {
	q.hero().SetPosition(q.tiles().Center(script.Cell{X: x, Y: y}))
	q.wait(1)
}

func TestWalls(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	for _, start := range []script.Cell{{X: 26, Y: 9}, {X: 8, Y: 5}, {X: 14, Y: 13}, {X: 2, Y: 25}, {X: 25, Y: 12}, {X: 24, Y: 3}} {
		for _, keys := range [][]script.Key{{"ArrowLeft"}, {"D"}, {"W"}, {"ArrowDown"}, {"D", "S"}, {"ArrowUp", "ArrowLeft"}} {
			q.stands(start.X, start.Y)
			for range 90 {
				q.holds(keys...)
				at := q.hero().Position()
				cell := q.tiles().CellAt(script.Vec2{X: at.X, Y: at.Y + 0.25})
				require.False(t, q.tiles().InGroup(cell, "wall") || q.tiles().InGroup(cell, "water"), "%v from %v leads into %v", keys, start, cell)
				require.False(t, q.rules().Maps[0].InGroup(cell, "wall"), "%v from %v leads into the tree in %v", keys, start, cell)
				for _, blocked := range q.rules().Blocked {
					other := q.tiles().Center(blocked)
					apart := max(math.Abs(other.X-at.X), math.Abs(other.Y-at.Y))
					require.GreaterOrEqual(t, apart, 0.62, "%v from %v leads into who is in %v", keys, start, blocked)
				}
			}
		}
	}
	q.stands(20, 12)
	before := q.hero().Position()
	for range 60 {
		q.holds("ArrowRight")
	}
	assert.InDelta(t, before.X+4.7, q.hero().Position().X, 0.125, "nothing is in the way here")
	assert.Equal(t, q.hero().Position(), q.Find("Camera").Position(), "the camera follows")
	q.stands(2, 25)
	assert.Equal(t, script.Vec2{X: 10, Y: 28 - 5.625}, q.Find("Camera").Position(), "but not beyond the map")
	q.ends()
}

func TestLostFight(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	q.uses("Chest", 21, 24)
	q.reads()
	q.stands(36, 3)
	q.until("the cave", func() bool { return q.Scene() == "cave" && len(q.All("Hero")) > 0 })
	q.wait(60)
	q.stands(37, 9)
	q.until("the king", func() bool { return q.Shown("Fight") })
	assert.Equal(t, "fight", q.tune())
	q.types("Escape")
	assert.True(t, q.Shown("Fight"))
	assert.False(t, q.Shown("Pause menu"), "only the window on top gets the keys")
	q.chooses("Flee")
	assert.Equal(t, "There is no way out!", q.words("Fight", "Words"))
	for range 40 {
		q.until("a turn", func() bool {
			return !q.in("Fight", "Attack").Hidden() || !q.in("Fight", "Next").Hidden()
		})
		if !q.in("Fight", "Next").Hidden() {
			break
		}
		q.chooses("Attack")
	}
	assert.Equal(t, "Everything goes dark...", q.words("Fight", "Words"))
	q.chooses("Next")
	q.wait(1)
	assert.Zero(t, q.loud("heal.wav"), "a fight has its own sounds")
	q.until("home", func() bool { return q.Scene() == "village" && q.Shown("Dialogue") })
	assert.Contains(t, q.reads(), "You wake up")
	assert.Contains(t, q.stats(), "Health 24 of 24")
	assert.Equal(t, "village", q.tune())
	assert.True(t, q.has("Potion"), "nothing is lost")
	q.uses("Chest", 21, 24)
	assert.Contains(t, q.reads(), "It is empty", "what has happened stays")
	q.uses("Person", 19, 19)
	q.reads()
	q.uses("Person", 19, 19)
	q.reads("A potion")
	assert.Contains(t, q.stats(), "Coins 0")
	q.uses("Person", 19, 19)
	assert.Contains(t, q.reads("A potion"), "cost me five coins")
	q.ends()
}

func TestFleeAndHeal(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	q.uses("Chest", 21, 24)
	q.reads()
	q.types("I")
	q.fits("Bag window")
	q.chooses("2")
	assert.Equal(t, "You are not hurt.", q.words("Bag window", "About"))
	q.types("Escape")
	assert.Empty(t, q.open())

	q.stands(36, 3)
	q.until("the cave", func() bool { return q.Scene() == "cave" && len(q.All("Hero")) > 0 })
	q.wait(60)
	hurt := func() bool { return !strings.Contains(q.stats(), "Health 24 of 24") }
	for i := 0; i < 20 && !hurt(); i++ {
		q.stands(24, 11)
		q.until("a goblin", func() bool { return q.Shown("Fight") })
		for q.Shown("Fight") {
			q.until("a turn", func() bool {
				return !q.in("Fight", "Flee").Hidden() || !q.in("Fight", "Next").Hidden()
			})
			if !q.in("Fight", "Next").Hidden() {
				q.chooses("Next")
			} else if hurt() {
				q.chooses("Flee")
			} else {
				q.chooses("Attack")
			}
		}
	}
	require.True(t, hurt())
	q.wait(60)
	assert.False(t, q.Shown("Fight"), "the goblin needs some time")
	q.stands(8, 33)
	q.types("Tab")
	q.chooses("2")
	q.wait(1)
	assert.Positive(t, q.loud("heal.wav"))
	assert.False(t, hurt())
	assert.False(t, q.has("Potion"), "it is used up")
	q.fits("Bag window")
	q.types("Escape")
	q.ends()
}

func TestSaves(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	q.uses("Person", 15, 11)
	q.reads("I will find it.")
	q.uses("Chest", 21, 24)
	q.reads()
	q.stands(36, 3)
	q.until("the cave", func() bool { return q.Scene() == "cave" && len(q.All("Hero")) > 0 })
	slime := q.Find("Foe").ID()
	q.walks(8, 22)
	q.until("a fight", func() bool { return q.Shown("Fight") || !q.isThere(slime) })
	if q.Shown("Fight") {
		require.True(t, q.fights())
	}
	q.stands(20, 24)
	q.types("P")
	q.fits("Pause menu")
	q.chooses("Save")
	assert.Empty(t, q.open())
	q.until("a notice", func() bool { return q.words("Notices", "Words") == "The game is saved" })
	at, stats := q.hero().Position(), q.stats()
	beaten := !q.isThere(slime)

	q.Restart()
	q.wait(1)
	q.chooses("New game")
	assert.Equal(t, "Replace old game?", q.words("Main menu", "New game"))
	q.types("W")
	q.types("Enter")
	require.NotEmpty(t, q.All("Hero"), "it goes on")
	assert.Equal(t, "cave", q.Scene())
	assert.InDelta(t, at.X, q.hero().Position().X, pixel)
	assert.InDelta(t, at.Y, q.hero().Position().Y, pixel)
	assert.Equal(t, stats, q.stats())
	assert.Equal(t, beaten, !q.isThere(slime))
	assert.Empty(t, q.open())
	q.wait(60)
	assert.NotEqual(t, "The game is saved", q.words("Notices", "Words"), "that was before")
	q.stands(7, 36)
	q.until("the village", func() bool { return q.Scene() == "village" && len(q.All("Hero")) > 0 })
	q.uses("Person", 26, 11)
	assert.Contains(t, q.reads(), "Go on, then", "the bridge is still open")
	q.uses("Chest", 21, 24)
	assert.Contains(t, q.reads(), "It is empty")

	// With the mouse
	click := func(e script.Entity) { q.ClickAt(q.OnScreen(e)) }
	click(q.in("Status", "Bag"))
	assert.Equal(t, "Bag window", q.open())
	click(q.in("Status", "Menu"))
	assert.Equal(t, "Bag window", q.open(), "it is covered")
	require.True(t, q.has("Honey cake"))
	click(q.in("Bag window", "2"))
	assert.False(t, q.has("Honey cake"), "the fight has made the hero hungry")
	click(q.in("Bag window", "Next"))
	click(q.in("Status", "Menu"))
	assert.Equal(t, "Pause menu", q.open())
	click(q.in("Pause menu", "Main menu"))
	assert.Equal(t, "Main menu", q.open())
	click(q.in("Main menu", "Continue"))
	require.NotEmpty(t, q.All("Hero"))
	assert.Empty(t, q.open())
	q.ends()
}

// loud says how loud a file is heard now.
func (q *quester) loud(file string) (volume float64) {
	for _, sound := range q.Sounds() {
		if sound.File.String() == "assets/"+file {
			volume += sound.Volume
		}
	}
	return volume
}

// What the hero gets has a sound, wherever it comes from.
func TestSoundsOfTheStory(t *testing.T) {
	q := newQuester(t)
	q.begins()
	hears := func(found, heal bool, why string) {
		t.Helper()
		q.wait(2)
		assert.Equal(t, found, q.loud("found.wav") > 0, "found: %s", why)
		assert.Equal(t, heal, q.loud("heal.wav") > 0, "heal: %s", why)
		q.wait(60)
	}
	q.uses("Chest", 21, 24)
	hears(true, false, "a chest")
	q.reads()
	hears(false, false, "a chest that was opened before")
	q.uses("Person", 19, 19)
	q.reads()
	hears(false, true, "potions and a rest")
	q.uses("Person", 19, 19)
	for q.in("Dialogue", "Choices").Hidden() {
		q.types("Space")
	}
	q.chooses("2")
	hears(false, false, "coins are paid")
	q.reads()
	hears(true, false, "a potion is bought")
	q.uses("Person", 19, 19)
	q.reads("Rest")
	hears(false, true, "a rest")
	q.stands(36, 3)
	q.until("the cave", func() bool { return q.Scene() == "cave" && len(q.All("Hero")) > 0 })
	q.uses("Chest", 11, 32)
	hears(true, false, "a chest with only coins")
	q.ends()
}

func TestSounds(t *testing.T) {
	q := newQuester(t)
	q.begins()
	loud := q.loud
	q.wait(60)
	assert.InDelta(t, 0.45, loud("music-village.wav"), 0.01)
	q.uses("Person", 15, 11)
	require.Equal(t, "Dialogue", q.open())
	q.wait(30)
	assert.InDelta(t, 0.45*0.4, loud("music-village.wav"), 0.01)
	q.reads("I will find it.")
	q.wait(60)
	assert.InDelta(t, 0.45, loud("music-village.wav"), 0.01)

	q.stands(36, 3)
	q.until("the cave", func() bool { return q.Scene() == "cave" && len(q.All("Hero")) > 0 })
	q.wait(100)
	assert.InDelta(t, 0.35, loud("wind.wav"), 0.01)
	q.uses("Thing", 27, 25)
	q.wait(30)
	assert.InDelta(t, 0.35, loud("wind.wav"), 0.01, "it goes on in a talk")
	q.reads()
	q.ends()
}
