package engine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/api"
	"github.com/fredrikkvalvik/gomeng/engine/scene"
	defense "github.com/fredrikkvalvik/gomeng/examples/defense/scripts"
)

// defender plays the defense example with the pointer and the keyboard.
type defender struct {
	hand
	logs *bytes.Buffer
}

// newDefender starts the example in one of its scenes. Every run in it is the
// one of the seed.
func newDefender(t *testing.T, name string, seed int64) *defender {
	t.Helper()
	logs := logged(t)
	t.Chdir("../examples/defense")
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: defense.Host(), Scene: "scenes/" + name + ".toml", Global: "scenes/global.toml"})
	require.NoError(t, err)
	g.saves = &saves{dir: t.TempDir(), values: map[string]api.Value{}}
	d := &defender{hand{t: t, g: g}, logs}
	if name == "main" {
		d.set("Rules", "Seed", api.Value{Kind: api.KindInt, Int: seed})
		d.wait(1)
	}
	return d
}

// set changes a field of the script on an entity that has it.
func (d *defender) set(name, field string, v api.Value) {
	d.t.Helper()
	e := named(d.g, name)
	require.NotNil(d.t, e, name)
	for i, c := range e.Components {
		fields, err := d.g.ScriptFields(c)
		if err != nil || !slices.ContainsFunc(fields, func(f api.Field) bool { return f.Name == field }) {
			continue
		}
		require.NoError(d.t, d.g.setScriptField(d.g.worldOf(e.ID()), scene.SetField{Entity: e.ID(), Component: i, Field: field, Value: v}))
		return
	}
	require.Fail(d.t, "no field "+field)
}

func (d *defender) wait(seconds float64) {
	for range int(seconds * 60) {
		d.g.step(1. / 60)
	}
}

func (d *defender) on(e *scene.Entity) api.Vec2 {
	d.t.Helper()
	require.NotNil(d.t, e)
	return d.g.View(e).Mul(e.World()).Apply(api.Vec2{})
}

func (d *defender) click(e *scene.Entity) {
	d.t.Helper()
	at := d.on(e)
	d.moves(at.X, at.Y)
	d.presses(at.X, at.Y)
	d.releases(at.X, at.Y)
}

func (d *defender) types(key api.Key) {
	d.g.typed(typing{pressed: []api.Key{key}, held: map[api.Key]bool{key: true}})
	d.g.step(1. / 60)
	d.g.typed(typing{})
}

func (d *defender) shown(name string) bool { return !named(d.g, name).IsHidden() }

// words returns what an entity or something that moves with it says.
func (d *defender) words(name string) string { return scriptEntity{named(d.g, name), d.g}.Text() }

func (d *defender) cardName(e *scene.Entity) string {
	label, _ := scriptEntity{e, d.g}.Child("Name")
	return label.Text()
}

func (d *defender) all(name string) (all []*scene.Entity) {
	for _, w := range d.g.worlds() {
		for _, e := range w.scene.Entities() {
			if e.Name == name {
				all = append(all, e)
			}
		}
	}
	return all
}

// cards returns the names of the cards in the hand, from the left.
func (d *defender) cards() (names []string) {
	for _, e := range d.all("Card") {
		names = append(names, d.cardName(e))
	}
	return names
}

func (d *defender) card(name string) *scene.Entity {
	for _, e := range d.all("Card") {
		if d.cardName(e) == name {
			return e
		}
	}
	return nil
}

// center is where a cell of the map is on the screen.
func center(x, y int) api.Vec2 { return api.Vec2{X: float64(x)*16 + 8, Y: float64(y)*16 + 8} }

// holds drags a card over a cell, and drops does so and lets go. drops says if it
// was played.
func (d *defender) holds(card *scene.Entity, x, y int) {
	d.t.Helper()
	from, to := d.on(card), center(x, y)
	d.moves(from.X, from.Y)
	d.presses(from.X, from.Y)
	d.moves((from.X+to.X)/2, (from.Y+to.Y)/2)
	d.moves(to.X, to.Y)
}

func (d *defender) drops(card *scene.Entity, x, y int) bool {
	d.t.Helper()
	d.holds(card, x, y)
	d.releases(center(x, y).X, center(x, y).Y)
	d.wait(0.4)
	return d.g.Entity(card.ID()) == nil
}

func (d *defender) number(name string) int {
	d.t.Helper()
	var n int
	_, err := fmt.Sscanf(d.words(name), "%d", &n)
	require.NoError(d.t, err, d.words(name))
	return n
}

// health is the bar above an enemy.
func (d *defender) health(enemy *scene.Entity) api.Entity {
	d.t.Helper()
	bar, ok := scriptEntity{enemy, d.g}.Child("Health")
	require.True(d.t, ok)
	return bar
}

// fine says that no script has failed and nothing was logged.
func (d *defender) fine() {
	d.t.Helper()
	assert.Empty(d.t, d.g.ScriptProblem())
	assert.Empty(d.t, d.logs.String())
}

// goodCells are where a sensible player builds: beside the road, where it turns.
var goodCells = [][2]int{
	{5, 5}, {3, 5}, {6, 5}, {5, 4}, {3, 4}, {7, 5}, {13, 5}, {5, 7}, {6, 7}, {15, 5},
	{5, 3}, {13, 4}, {4, 7}, {15, 3}, {16, 5}, {14, 3}, {8, 5}, {12, 5}, {13, 7}, {16, 3},
	{3, 6}, {3, 3}, {5, 2}, {7, 7}, {12, 7}, {15, 6}, {2, 3}, {3, 7}, {2, 1}, {4, 1},
}

// build plays the hand, the most expensive cards first.
func (d *defender) build() {
	for {
		var best *scene.Entity
		most := -1
		for _, card := range d.all("Card") {
			label, _ := scriptEntity{card, d.g}.Child("Cost")
			cost, err := strconv.Atoi(label.Text())
			require.NoError(d.t, err)
			if name := d.cardName(card); cost > d.number("Energy") || name == "Wall" {
				continue
			}
			if cost == 0 {
				cost = 10 // first of all
			}
			if cost > most {
				best, most = card, cost
			}
		}
		if best == nil {
			return
		}
		played := false
		switch d.cardName(best) {
		case "Supplies", "Feast":
			played = d.drops(best, 9, 3)
		case "Fireball", "Meteor":
			for x := 5; x < 9 && !played; x++ {
				played = d.drops(best, x, 6)
			}
		default:
			for _, cell := range goodCells {
				if played = d.drops(best, cell[0], cell[1]); played {
					break
				}
			}
		}
		if !played {
			return
		}
	}
}

// fight starts the wave and waits until it is over.
func (d *defender) fight() {
	d.t.Helper()
	d.types("Space")
	for range 60 * 240 {
		d.g.step(1. / 60)
		if d.shown("Choice") || d.shown("Ending") {
			return
		}
	}
	require.Fail(d.t, "the wave does not end", d.words("Hint"))
}

// choose takes the best of the three cards.
func (d *defender) choose() string {
	d.t.Helper()
	d.wait(0.7)
	liked := []string{"Ballista", "Blizzard", "Mortar", "Cannon", "Feast", "Archer", "Meteor", "Frost", "Supplies", "Fireball", "Wall"}
	best := slices.MinFunc([]string{"1", "2", "3"}, func(a, b string) int {
		return slices.Index(liked, d.cardName(named(d.g, a))) - slices.Index(liked, d.cardName(named(d.g, b)))
	})
	name := d.cardName(named(d.g, best))
	d.click(named(d.g, best))
	d.wait(0.7)
	return name
}

// Plays a whole run from the main menu to the victory.
func TestDefenseIsWon(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "menu", 0)
	d.moves(1, 1)
	d.click(named(d.g, "Continue"))
	assert.NotNil(t, named(d.g, "Continue"), "there is no saved run")
	assert.False(t, d.shown("Best"))
	d.click(named(d.g, "How to play"))
	assert.True(t, d.shown("Help"))
	d.click(named(d.g, "Got it"))
	d.click(named(d.g, "New game"))
	d.set("Rules", "Seed", api.Value{Kind: api.KindInt, Int: 5})
	d.wait(1)
	d.click(named(d.g, "Speed"))
	assert.Equal(t, "2x", d.words("Speed"))

	for wave := 1; wave <= 6; wave++ {
		require.Equal(t, fmt.Sprintf("Wave %d of 6", wave), d.words("Wave"))
		require.Len(t, d.all("Card"), 5)
		assert.Equal(t, "3 of 3", d.words("Energy"))
		towers := len(d.all("Tower"))
		d.build()
		assert.GreaterOrEqual(t, len(d.all("Tower")), towers, "they stay")
		d.fight()
		if wave < 6 {
			require.True(t, d.shown("Choice"), "lost in wave %d", wave)
			taken := d.choose()
			assert.False(t, d.shown("Choice"))
			assert.Contains(t, d.cards(), taken, "the new card is in the next hand")
		}
	}
	require.True(t, d.shown("Ending"))
	assert.Equal(t, "You have won!", scriptEntity{d.under("Ending", "Title"), d.g}.Text())
	d.wait(0.5)
	d.click(d.under("Ending", "Main menu"))
	d.moves(1, 1)
	assert.Equal(t, "Best: wave 6 of 6   Won: 1", d.words("Best"))
	assert.True(t, scriptEntity{named(d.g, "Continue"), d.g}.Disabled(), "the run is over")
	d.fine()
}

// under returns something that moves with an entity, by its name.
func (d *defender) under(parent, name string) *scene.Entity {
	return d.g.find(func(e *scene.Entity) bool { return e.Name == name && e.MovesWith(named(d.g, parent)) })
}

// Without any towers, everybody gets to the castle.
func TestDefenseIsLost(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 1)
	d.types("F")
	for !d.shown("Ending") {
		d.fight()
		if d.shown("Choice") {
			assert.Less(t, d.number("Lives"), 10)
			d.choose()
		}
	}
	assert.Zero(t, d.number("Lives"))
	d.wait(0.5)
	d.types(api.Key("Escape"))
	assert.False(t, d.shown("Pause menu"), "there is nothing to pause")
	d.click(d.under("Ending", "Play again"))
	d.wait(1)
	assert.Equal(t, 10, d.number("Lives"))
	assert.Equal(t, "Wave 1 of 6", d.words("Wave"))
	d.fine()
}

// names is a list of texts as a value for a script.
func names(texts ...string) api.Value {
	v := api.Value{Kind: api.KindList}
	for _, text := range texts {
		v.List = append(v.List, api.Value{Kind: api.KindString, String: text})
	}
	return v
}

func TestDefenseDeck(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	deck := []string{"Archer", "Archer", "Archer", "Archer", "Cannon", "Fireball", "Frost", "Supplies", "Wall", "Wall"}
	require.Equal(t, []string{"Supplies", "Wall", "Archer", "Archer", "Wall"}, d.cards())
	assert.Equal(t, 5, d.number("Draw count"))

	home := d.card("Archer").Transform.Position
	assert.False(t, d.drops(d.card("Archer"), 5, 9), "that is the hand, not the map")
	assert.Equal(t, home, d.card("Archer").Transform.Position, "it goes back")
	assert.True(t, d.drops(d.card("Supplies"), 0, 1), "it does not matter where")
	first := d.cards()
	require.Len(t, first, 6)
	assert.Equal(t, 3, d.number("Draw count"))
	assert.Equal(t, 1, d.number("Discard count"))
	assert.Equal(t, "3 of 3", d.words("Energy"), "it is free")
	for i, card := range d.all("Card") {
		at := d.on(card)
		assert.True(t, at.X >= 24 && at.X <= 296, "card %d is at %v", i, at)
	}

	assert.True(t, d.drops(d.card("Archer"), 5, 5))
	assert.True(t, d.drops(d.card("Wall"), 6, 5))
	assert.True(t, d.drops(d.card("Wall"), 6, 4))
	assert.Equal(t, "0 of 3", d.words("Energy"))
	assert.False(t, d.drops(d.card("Archer"), 7, 5))
	assert.Equal(t, "Archer costs 1 energy, and you have 0", d.words("Hint"))
	d.wait(3)
	assert.Equal(t, "Next: 8 goblins", d.words("Hint"), "it has been read")

	left := d.cards()
	d.types("Space")
	d.wait(0.1)
	assert.Empty(t, d.cards())
	assert.Equal(t, 7, d.number("Discard count"))
	d.fight()
	taken := d.choose()
	second := d.cards()
	assert.Len(t, second, 5)
	assert.Equal(t, 6, d.number("Draw count"), "the discard pile was shuffled")
	assert.Zero(t, d.number("Discard count"))
	assert.Contains(t, second, taken)

	// The first hand and what was drawn since are the whole deck.
	drawn := append(append([]string{"Supplies", "Archer", "Wall", "Wall"}, left...), second[1:4]...)
	slices.Sort(drawn)
	assert.Equal(t, deck, drawn)
	d.fine()
}

// Enemies cross the river in one of three places. Two are beside each other.
func TestDefenseKeepsAWayOpen(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	d.holds(d.card("Wall"), 6, 6)
	assert.True(t, d.shown("Marker"))
	assert.Equal(t, center(6, 6), named(d.g, "Marker").Transform.Position)
	assert.Equal(t, "Build on free grass", d.words("Hint"), "it says so before the card is dropped")
	d.moves(center(10, 5).X+5, center(10, 5).Y-5)
	assert.Equal(t, center(10, 5), named(d.g, "Marker").Transform.Position)
	assert.True(t, d.under("Marker", "Range").IsHidden(), "a wall does not shoot")
	d.releases(center(10, 5).X, center(10, 5).Y)
	d.wait(0.4)
	assert.False(t, d.shown("Marker"))
	require.Len(t, d.all("Tower"), 1)
	assert.False(t, d.drops(d.card("Archer"), 10, 5))
	assert.Equal(t, "Something stands there already", d.words("Hint"))
	d.holds(d.card("Archer"), 10, 6)
	assert.InDelta(t, 42./64, d.under("Marker", "Range").Transform.Scale.X, 0.001)
	d.releases(center(10, 6).X, center(10, 6).Y)
	d.wait(0.4)
	require.Len(t, d.all("Tower"), 2)
	assert.False(t, d.drops(d.card("Wall"), 10, 1))
	assert.Equal(t, "That would close the last way to the castle", d.words("Hint"))
	assert.Equal(t, "1 of 3", d.words("Energy"))

	d.types("Space")
	crossed := false
	for range 60 * 20 {
		d.g.step(1. / 60)
		for _, enemy := range d.all("Enemy") {
			at := enemy.Transform.Position
			if at.X > 160 && at.X < 176 {
				assert.Less(t, at.Y, 32., "the other crossings are closed")
				crossed = true
			}
		}
	}
	assert.True(t, crossed)
	d.fine()
}

func TestDefenseTowers(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2) // with a Frost and an Archer
	d.set("Map", "Coming", names("ogre", "wolf"))
	require.True(t, d.drops(d.card("Archer"), 13, 5))
	require.True(t, d.drops(d.card("Frost"), 13, 4))
	d.types("Space")
	d.wait(1.5)
	enemies := d.all("Enemy")
	require.Len(t, enemies, 2)
	ogre, wolf := enemies[0], enemies[1]
	for d.g.Entity(wolf.ID()) != nil && d.health(wolf).Hidden() {
		d.wait(1. / 60)
	}
	require.NotNil(t, d.g.Entity(wolf.ID()))
	assert.Greater(t, wolf.Transform.Position.X, ogre.Transform.Position.X, "the wolf is faster")
	assert.True(t, d.health(ogre).Hidden(), "nobody shoots at who is behind")
	for d.g.Entity(wolf.ID()) != nil {
		d.wait(0.1)
	}
	for d.health(ogre).Hidden() {
		d.wait(0.1)
	}
	assert.Greater(t, ogre.Transform.Position.X, 160., "it is its turn when it is in range")
	d.fine()
}

func TestDefenseFireball(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	d.set("Map", "Coming", names("goblin", "ogre", "goblin", "goblin"))
	require.True(t, d.drops(d.card("Fireball"), 3, 2))
	assert.False(t, d.drops(d.card("Archer"), 10, 2), "that is water")
	d.types("Space")
	for named(d.g, "Trap") != nil {
		d.wait(1. / 60)
	}
	d.wait(0.2)
	assert.Equal(t, "3 enemies left", d.words("Hint"), "the first has fallen")
	assert.NotNil(t, named(d.g, "Burst"))
	d.wait(0.5)
	assert.Nil(t, named(d.g, "Burst"))
	d.fine()
}

func TestDefensePauseAndSpeed(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 1)
	d.types("Space")
	d.wait(1)
	goblin := named(d.g, "Enemy")
	walks := func() float64 {
		before := goblin.Transform.Position.X
		d.wait(1)
		return goblin.Transform.Position.X - before
	}
	assert.InDelta(t, 20, walks(), 1)
	d.click(named(d.g, "Speed"))
	assert.InDelta(t, 40, walks(), 2)
	d.types("Escape")
	assert.True(t, d.shown("Pause menu"))
	assert.Zero(t, walks())
	d.types("F")
	d.types("Space")
	assert.Zero(t, walks())
	d.types("Escape")
	assert.False(t, d.shown("Pause menu"))
	d.wait(0.1)
	assert.Equal(t, 2., d.g.speed, "it is as fast as before")
	d.fine()
}

// A saved run goes on with the same cards, offers and enemies, however often it is
// continued.
func TestDefenseContinues(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 9)
	require.True(t, d.drops(d.card("Archer"), 5, 5))
	hand := d.cards()
	leave := func() {
		d.types("Escape")
		d.wait(0.3)
		d.click(named(d.g, "Main menu"))
		d.moves(1, 1)
		require.NotNil(t, named(d.g, "Continue"))
	}
	resume := func() {
		d.click(named(d.g, "Continue"))
		d.moves(1, 20)
		d.wait(0.5)
	}
	leave()
	resume()
	assert.Equal(t, hand, d.cards())
	assert.Equal(t, "2 of 3", d.words("Energy"))
	assert.Len(t, d.all("Tower"), 1)
	assert.False(t, d.shown("Pause menu"))

	d.types("Space")
	d.wait(3)
	require.NotNil(t, named(d.g, "Enemy"))
	leave()
	resume()
	assert.Nil(t, named(d.g, "Enemy"), "the wave starts over")
	assert.Equal(t, hand, d.cards())
	assert.Len(t, d.all("Tower"), 1)

	future := func() (seen []string) {
		for range 2 {
			d.build()
			d.fight()
			d.wait(0.7)
			for _, n := range []string{"1", "2", "3"} {
				seen = append(seen, d.cardName(named(d.g, n)))
			}
			d.choose()
			seen = append(append(seen, d.words("Lives"), d.words("Hint")), d.cards()...)
		}
		return seen
	}
	leave()
	file := filepath.Join(d.g.saves.dir, "games", "run")
	kept, err := os.ReadFile(file)
	require.NoError(t, err)
	resume()
	first := future()
	leave()
	require.NoError(t, os.WriteFile(file, kept, 0o644))
	resume()
	assert.Equal(t, first, future())
	d.fine()
}

// A wave can be over before the next enemy would have been due.
func TestDefenseShortWave(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 2)
	d.set("Map", "Coming", names("goblin"))
	require.True(t, d.drops(d.card("Fireball"), 0, 2))
	d.fight()
	d.click(named(d.g, "1"))
	d.wait(2)
	assert.Equal(t, "Wave 2 of 6", d.words("Wave"))
	assert.Nil(t, named(d.g, "Enemy"), "nobody comes while the player builds")
	d.fine()
}

// In dev builds, a new version of the game can take over at any moment.
func TestDefenseMovesToANewVersion(t *testing.T) {
	skipIfShort(t)
	d := newDefender(t, "main", 5)
	d.build()
	d.types("Space")
	d.wait(10)
	require.NotEmpty(t, d.all("Enemy"))
	left := d.words("Hint")
	state, err := d.g.Save()
	require.NoError(t, err)
	require.NoError(t, d.g.Load(state))
	assert.Equal(t, left, d.words("Hint"))
	d.fight()
	assert.True(t, d.shown("Choice"))
	d.fine()
}

// How long an update takes with 100 enemies and 30 towers that shoot at them, for
// a budget of 16 ms:
//
//	go test -tags dev ./engine -run '^$' -bench Defense
func BenchmarkDefense(b *testing.B) {
	b.Chdir("../examples/defense")
	g, err := newGame(Config{Width: 320, Height: 180, PixelArt: true, Scripts: defense.Host(), Scene: "scenes/main.toml", Global: "scenes/global.toml"})
	require.NoError(b, err)
	g.saves = &saves{dir: b.TempDir(), values: map[string]api.Value{}}
	crowd := make([]string, 110) // some fall before all have come
	for i := range crowd {
		crowd[i] = "ogre king" // the strongest, and the slowest
	}
	ground := named(g, "Map")
	for i, c := range ground.Components {
		for field, v := range map[string]api.Value{"Coming": names(crowd...), "Pause": {Kind: api.KindFloat, Float: 0.25}} {
			if data, ok := c.Data.(*scene.Script); ok && data.Name == "DefenseHorde" {
				require.NoError(b, g.setScriptField(g.current, scene.SetField{Entity: ground.ID(), Component: i, Field: field, Value: v}))
			}
		}
	}
	for _, cell := range goodCells {
		id, err := g.spawn(ground.ID(), "tower", center(cell[0], cell[1]))
		require.NoError(b, err)
		g.spawnWished()
		require.NoError(b, g.setScriptField(g.current, scene.SetField{Entity: id, Component: 1, Field: "Card", Value: api.Value{Kind: api.KindString, String: "Archer"}}))
	}
	step := func() { g.step(1. / 60) }
	step()
	g.typed(typing{pressed: []api.Key{"Space"}})
	for range 60 * 28 { // until all are there, and are all along the road
		step()
	}
	count := func(name string) (n int) {
		for _, e := range g.entities() {
			if e.Name == name {
				n++
			}
		}
		return n
	}
	for count("Enemy") > 100 {
		step()
	}
	require.Equal(b, 100, count("Enemy"))
	require.Equal(b, 30, count("Tower"))
	var worst time.Duration
	shots := 0
	b.ResetTimer()
	for b.Loop() {
		start := time.Now()
		step()
		worst = max(worst, time.Since(start))
		shots += count("Shot")
	}
	b.ReportMetric(float64(count("Enemy")), "enemies-left")
	b.ReportMetric(float64(shots)/float64(b.N), "shots/op")
	b.ReportMetric(float64(worst.Microseconds())/1000, "worst-ms")
}
