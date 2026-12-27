package engine

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	quest "github.com/fredrikkvalvik/gomeng/examples/quest/scripts"
)

// quester plays the quest example with the keyboard.
type quester struct {
	*hand
	logs *bytes.Buffer
}

func newQuester(t *testing.T) *quester {
	logs := logged(t)
	t.Chdir("../examples/quest")
	return startQuest(t, logs, t.TempDir())
}

// startQuest starts the game with a directory for its saved games.
func startQuest(t *testing.T, logs *bytes.Buffer, dir string) *quester {
	t.Helper()
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: quest.Host(), Scene: "scenes/menu.toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	g.saves = &saves{dir: dir, values: map[string]api.Value{}}
	q := &quester{&hand{t: t, g: g}, logs}
	q.wait(1)
	return q
}

// begins starts a new game and reads what it begins with.
func (q *quester) begins() {
	q.t.Helper()
	q.chooses("New game")
	q.until("the village", func() bool { return q.shows("Dialogue") })
	q.reads()
}

func (q *quester) ends() {
	q.t.Helper()
	assert.Empty(q.t, q.g.ScriptProblem())
	assert.Empty(q.t, q.logs.String())
}

func (q *quester) wait(updates int) {
	for range updates {
		q.holds()
	}
}

// holds lets one update pass with keys down.
func (q *quester) holds(keys ...api.Key) {
	held := map[api.Key]bool{}
	for _, key := range keys {
		held[key] = true
	}
	q.g.typed(typing{held: held})
	q.g.step(1. / 60)
}

func (q *quester) types(key api.Key) {
	q.g.typed(typing{pressed: []api.Key{key}, held: map[api.Key]bool{key: true}})
	q.g.step(1. / 60)
	q.wait(1)
}

func (q *quester) until(what string, done func() bool) {
	q.t.Helper()
	for range 60 * 20 {
		if done() {
			return
		}
		q.holds()
	}
	require.Fail(q.t, "it never happened: "+what)
}

func (q *quester) shows(window string) bool {
	e := named(q.g, window)
	return e != nil && !e.IsHidden()
}

// in returns something in a window.
func (q *quester) in(window, name string) *scene.Entity {
	q.t.Helper()
	require.NotNil(q.t, named(q.g, window))
	child, ok := scriptEntity{named(q.g, window), q.g}.Child(name)
	require.True(q.t, ok, "%s in %s", name, window)
	return child.(scriptEntity).entity
}

func (q *quester) words(window, name string) string {
	q.t.Helper()
	return scriptEntity{q.in(window, name), q.g}.Text()
}

// open returns the window on top.
func (q *quester) open() string {
	for _, window := range []string{"Help", "Dialogue", "Bag window", "Pause menu", "Fight", "Ending", "Main menu"} {
		if q.shows(window) {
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
	option := q.in(window, button)
	for range 10 {
		if colorOf(option.Transform.Tint) == (api.Color{R: 1, G: 1, B: 1, A: 1}) {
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
	q.g.arrange()
	for _, e := range q.g.entities() {
		texts := scene.ComponentsOf[scene.Text](e)
		if len(texts) == 0 || texts[0].Text == "" || !e.MovesWith(named(q.g, window)) {
			continue
		}
		around, place := e, api.Vec2{}
		if !scene.Has[scene.Button](e) {
			around, place = e.Parent(), e.Transform.Position
		}
		if !scene.Has[scene.Button](around) && !scene.Has[scene.Panel](around) {
			continue
		}
		text := q.g.fonts.visual(q.g.themed(e, texts[0]), 1).area()
		frame := q.g.visualOf(around, around.Components[0])
		if frame == nil {
			frame = q.g.visualOf(around, around.Components[1]) // after its Anchor
		}
		inside := frame.area()
		assert.GreaterOrEqual(q.t, place.X+text.Min.X, inside.Min.X+2, texts[0].Text)
		assert.LessOrEqual(q.t, place.X+text.Max.X, inside.Max.X-2, texts[0].Text)
		assert.GreaterOrEqual(q.t, place.Y+text.Min.Y, inside.Min.Y, texts[0].Text)
		assert.LessOrEqual(q.t, place.Y+text.Max.Y, inside.Max.Y, texts[0].Text)
	}
}

// reads goes through a talk, giving these answers, and returns what was said.
func (q *quester) reads(answers ...string) string {
	q.t.Helper()
	var said []string
	for q.shows("Dialogue") {
		q.fits("Dialogue")
		said = append(said, q.words("Dialogue", "Words"))
		if q.in("Dialogue", "Choices").IsHidden() {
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

func (q *quester) hero() *scene.Entity { return named(q.g, "Hero") }

func (q *quester) tiles() api.Map {
	q.t.Helper()
	tiles, ok := scriptEntity{named(q.g, "Map"), q.g}.Map()
	require.True(q.t, ok)
	return tiles
}

// thing returns the entity in a cell that the hero can use or fight.
func (q *quester) thing(name string, x, y int) *scene.Entity {
	q.t.Helper()
	e := q.g.find(func(e *scene.Entity) bool {
		return e.Name == name && !e.IsHidden() && q.tiles().CellAt(e.Transform.Position) == api.Cell{X: x, Y: y}
	})
	require.NotNil(q.t, e, "%s in %d, %d", name, x, y)
	return e
}

// rules says where the hero can walk.
func (q *quester) rules() api.PathRules {
	rules := api.PathRules{Walls: []string{"wall", "water"}}
	for _, e := range q.g.current.scene.Entities() {
		if (e.Name == "Person" || e.Name == "Thing" || e.Name == "Chest") && !e.IsHidden() {
			rules.Blocked = append(rules.Blocked, q.tiles().CellAt(e.Transform.Position))
		}
	}
	return rules
}

// walks goes to a cell with the keys, and fights what comes in between. It says
// if the hero got there, and not to another scene instead.
func (q *quester) walks(x, y int) bool {
	q.t.Helper()
	place := q.g.current
	for range 60 * 60 {
		if q.shows("Fight") {
			require.True(q.t, q.fights(), "it is lost")
		}
		if q.g.current != place {
			return false
		}
		at := q.hero().Transform.Position
		from, to := q.tiles().CellAt(at), api.Cell{X: x, Y: y}
		next := to
		if from != to {
			way, ok := q.tiles().Path(from, to, q.rules())
			require.True(q.t, ok, "there is no way from %v to %v", from, to)
			next = way[0]
		}
		middle := q.tiles().Center(next)
		var keys []api.Key
		if at.X < middle.X-1 {
			keys = append(keys, "ArrowRight")
		} else if at.X > middle.X+1 {
			keys = append(keys, "A")
		}
		if at.Y < middle.Y-1 {
			keys = append(keys, "S")
		} else if at.Y > middle.Y+1 {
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
	q.until(scene, func() bool { return q.g.current.file == "scenes/"+scene+".toml" && q.hero() != nil })
}

// uses walks to a free cell beside something, turns to it and uses it.
func (q *quester) uses(name string, x, y int) {
	q.t.Helper()
	q.thing(name, x, y)
	sides := []struct {
		x, y int
		key  api.Key
	}{{x, y + 1, "ArrowUp"}, {x - 1, y, "ArrowRight"}, {x + 1, y, "ArrowLeft"}, {x, y - 1, "ArrowDown"}}
	for _, side := range sides {
		at := q.tiles().CellAt(q.hero().Transform.Position)
		cell := api.Cell{X: side.x, Y: side.y}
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
		if e := q.in("Bag window", slot); !e.Transform.Hidden && strings.HasPrefix(q.words("Bag window", slot), item) {
			return true
		}
	}
	return false
}

// fights plays a fight with some sense, and says if it was won.
func (q *quester) fights() bool {
	q.t.Helper()
	free := func(button string) bool {
		e := scriptEntity{q.in("Fight", button), q.g}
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
			assert.False(q.t, q.shows("Fight"))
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
func TestQuestExample(t *testing.T) {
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
	assert.Equal(t, "assets/music-cave.wav", q.g.music.File)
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
	q.until("the end", func() bool { return q.shows("Ending") })
	q.wait(1)
	q.fits("Ending")
	assert.False(t, q.shows("Notices"), "it would cover the button")
	assert.Contains(t, q.words("Ending", "Score"), "You ended at level")
	q.wait(90)
	assert.False(t, q.g.saves.has("game"), "there is nothing left to continue")
	q.chooses("Main menu")
	q.until("the main menu", func() bool { return q.shows("Main menu") })
	q.ends()
}

// stands puts the hero somewhere, to save the walk.
func (q *quester) stands(x, y int) {
	q.hero().Transform.Position = q.tiles().Center(api.Cell{X: x, Y: y})
	q.wait(1)
}

func TestQuestWalls(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	for _, start := range []api.Cell{{X: 26, Y: 9}, {X: 8, Y: 5}, {X: 14, Y: 13}, {X: 2, Y: 25}, {X: 25, Y: 12}, {X: 24, Y: 3}} {
		for _, keys := range [][]api.Key{{"ArrowLeft"}, {"D"}, {"W"}, {"ArrowDown"}, {"D", "S"}, {"ArrowUp", "ArrowLeft"}} {
			q.stands(start.X, start.Y)
			for range 90 {
				q.holds(keys...)
				at := q.hero().Transform.Position
				cell := q.tiles().CellAt(api.Vec2{X: at.X, Y: at.Y + 4})
				require.False(t, q.tiles().In(cell, "wall") || q.tiles().In(cell, "water"), "%v from %v leads into %v", keys, start, cell)
				for _, blocked := range q.rules().Blocked {
					other := q.tiles().Center(blocked)
					apart := max(math.Abs(other.X-at.X), math.Abs(other.Y-at.Y))
					require.GreaterOrEqual(t, apart, 10., "%v from %v leads into who is in %v", keys, start, blocked)
				}
			}
		}
	}
	q.stands(20, 12)
	before := q.hero().Transform.Position
	for range 60 {
		q.holds("ArrowRight")
	}
	assert.InDelta(t, before.X+75, q.hero().Transform.Position.X, 2, "nothing is in the way here")
	assert.Equal(t, q.hero().Transform.Position, named(q.g, "Camera").Transform.Position, "the camera follows")
	q.stands(2, 25)
	assert.Equal(t, api.Vec2{X: 160, Y: 28*16 - 90}, named(q.g, "Camera").Transform.Position, "but not beyond the map")
	q.ends()
}

func TestQuestLostFight(t *testing.T) {
	skipIfShort(t)
	q := newQuester(t)
	q.begins()
	q.uses("Chest", 21, 24)
	q.reads()
	q.stands(36, 3)
	q.until("the cave", func() bool { return q.g.current.file == "scenes/cave.toml" && q.hero() != nil })
	q.wait(60)
	q.stands(37, 9)
	q.until("the king", func() bool { return q.shows("Fight") })
	assert.Equal(t, "assets/music-fight.wav", q.g.music.File)
	q.types("Escape")
	assert.True(t, q.shows("Fight"))
	assert.False(t, q.shows("Pause menu"), "only the window on top gets the keys")
	q.chooses("Flee")
	assert.Equal(t, "There is no way out!", q.words("Fight", "Words"))
	for range 40 {
		q.until("a turn", func() bool {
			return !q.in("Fight", "Attack").Transform.Hidden || !q.in("Fight", "Next").Transform.Hidden
		})
		if !q.in("Fight", "Next").Transform.Hidden {
			break
		}
		q.chooses("Attack")
	}
	assert.Equal(t, "Everything goes dark...", q.words("Fight", "Words"))
	q.chooses("Next")
	q.until("home", func() bool { return q.g.current.file == "scenes/village.toml" && q.shows("Dialogue") })
	assert.Contains(t, q.reads(), "You wake up")
	assert.Contains(t, q.stats(), "Health 24 of 24")
	assert.Equal(t, "assets/music-village.wav", q.g.music.File)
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

func TestQuestFleeAndHeal(t *testing.T) {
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
	q.until("the cave", func() bool { return q.g.current.file == "scenes/cave.toml" && q.hero() != nil })
	q.wait(60)
	hurt := func() bool { return !strings.Contains(q.stats(), "Health 24 of 24") }
	for i := 0; i < 20 && !hurt(); i++ {
		q.stands(24, 11)
		q.until("a goblin", func() bool { return q.shows("Fight") })
		for q.shows("Fight") {
			q.until("a turn", func() bool {
				return !q.in("Fight", "Flee").Transform.Hidden || !q.in("Fight", "Next").Transform.Hidden
			})
			if !q.in("Fight", "Next").Transform.Hidden {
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
	assert.False(t, q.shows("Fight"), "the goblin needs some time")
	q.stands(8, 33)
	q.types("Tab")
	q.chooses("2")
	assert.False(t, hurt())
	assert.False(t, q.has("Potion"), "it is used up")
	q.fits("Bag window")
	q.types("Escape")
	q.ends()
}

func TestQuestSaves(t *testing.T) {
	skipIfShort(t)
	logs := logged(t)
	t.Chdir("../examples/quest")
	dir := t.TempDir()
	q := startQuest(t, logs, dir)
	q.begins()
	q.uses("Person", 15, 11)
	q.reads("I will find it.")
	q.uses("Chest", 21, 24)
	q.reads()
	q.stands(36, 3)
	q.until("the cave", func() bool { return q.g.current.file == "scenes/cave.toml" && q.hero() != nil })
	slime := q.g.find(func(e *scene.Entity) bool { return e.Name == "Foe" }).ID()
	q.walks(8, 22)
	q.until("a fight", func() bool { return q.shows("Fight") || q.g.Entity(slime) == nil })
	if q.shows("Fight") {
		require.True(t, q.fights())
	}
	q.stands(20, 24)
	q.types("P")
	q.fits("Pause menu")
	q.chooses("Save")
	assert.Empty(t, q.open())
	q.until("a notice", func() bool { return q.words("Notices", "Words") == "The game is saved" })
	at, stats := q.hero().Transform.Position, q.stats()
	beaten := q.g.Entity(slime) == nil

	q = startQuest(t, logs, dir)
	q.chooses("New game")
	assert.Equal(t, "Replace old game?", q.words("Main menu", "New game"))
	q.types("W")
	q.types("Enter")
	require.NotNil(t, q.hero(), "it goes on")
	assert.Equal(t, "scenes/cave.toml", q.g.current.file)
	assert.InDelta(t, at.X, q.hero().Transform.Position.X, 1)
	assert.InDelta(t, at.Y, q.hero().Transform.Position.Y, 1)
	assert.Equal(t, stats, q.stats())
	assert.Equal(t, beaten, q.g.Entity(slime) == nil)
	assert.Empty(t, q.open())
	q.wait(60)
	assert.NotEqual(t, "The game is saved", q.words("Notices", "Words"), "that was before")
	q.stands(7, 36)
	q.until("the village", func() bool { return q.g.current.file == "scenes/village.toml" && q.hero() != nil })
	q.uses("Person", 26, 11)
	assert.Contains(t, q.reads(), "Go on, then", "the bridge is still open")
	q.uses("Chest", 21, 24)
	assert.Contains(t, q.reads(), "It is empty")

	// With the mouse
	click := func(e *scene.Entity) {
		at := q.g.View(e).Mul(e.World()).Apply(api.Vec2{})
		q.moves(at.X, at.Y)
		q.presses(at.X, at.Y)
		q.releases(at.X, at.Y)
		q.wait(1)
	}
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
	require.NotNil(t, q.hero())
	assert.Empty(t, q.open())
	q.ends()
}
