package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/fredrikkvalvik/gomeng/engine/gametest"
	"github.com/fredrikkvalvik/gomeng/engine/script"
	"github.com/fredrikkvalvik/gomeng/examples/cards/scripts"
)

func skipIfShort(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
}

// player plays the game with the pointer.
type player struct {
	*gametest.Game
	t *testing.T
}

func newPlayer(t *testing.T, scene string) *player {
	p := &player{gametest.StartAt(t, scripts.Host(), scene), t}
	p.away()
	return p
}

// away moves the pointer to where nothing reacts to it.
func (p *player) away() { p.MoveTo(script.Vec2{X: 5, Y: 80}) }

// labelled returns the entity of a kind on which a name is written, or nil.
func (p *player) labelled(kind, name string) script.Entity {
	for _, e := range p.All(kind) {
		if label, ok := e.Child("Name"); ok && label.Text() == name {
			return e
		}
	}
	return nil
}

func (p *player) card(name string) script.Entity { return p.labelled("Card", name) }

// play drags a card onto a field.
func (p *player) play(card, field script.Entity) { p.Drag(p.OnScreen(card), p.OnScreen(field)) }

// built is the card that is on a field.
func built(field script.Entity) string {
	label, _ := field.Child("Name")
	return label.Text()
}

func (p *player) fine() {
	p.t.Helper()
	assert.Empty(p.t, p.Problem())
	assert.Empty(p.t, p.Logs())
}

// Plays from the main menu and back.
func TestTheWholeGame(t *testing.T) {
	skipIfShort(t)
	p := newPlayer(t, "menu")
	p.Click("Continue")
	assert.Equal(t, "menu", p.Scene(), "there is no saved game")
	assert.False(t, p.Shown("Best"))
	assert.Less(t, p.OnScreen(p.Find("Play")).Y, p.OnScreen(p.Find("How to play")).Y)
	p.Click("How to play")
	assert.True(t, p.Shown("Help"))
	p.Click("Play")
	assert.Equal(t, "menu", p.Scene(), "the window covers the button")
	p.Click("Got it")
	assert.False(t, p.Shown("Help"))
	p.Click("Play")

	p.away()
	p.Wait(1)
	assert.Equal(t, "main", p.Scene())
	assert.Equal(t, "Energy: 3 of 3", p.Find("Energy").Text())
	cannon := p.card("Cannon")
	require.NotNil(t, cannon)
	home := cannon.Position()
	p.MoveTo(p.OnScreen(cannon))
	p.Wait(1)
	assert.Equal(t, home.Y-14, cannon.Position().Y, "it rises")
	p.away()
	p.Wait(1)
	assert.Equal(t, home, cannon.Position())
	p.Drag(p.OnScreen(cannon), script.Vec2{X: 160, Y: 90})
	p.away()
	assert.NotEqual(t, home, cannon.Position(), "it glides")
	p.Wait(1)
	assert.Equal(t, home, cannon.Position(), "nothing is there but the map")

	fields := p.All("Field")
	field, free := fields[0], fields[1]
	before := p.OnScreen(field)
	p.Drag(script.Vec2{X: 160, Y: 90}, script.Vec2{X: 170, Y: 100})
	assert.Equal(t, script.Vec2{X: 20 - 10./16, Y: 11.25 - 10./16}, p.Find("Camera").Position())
	assert.Equal(t, script.Vec2{X: before.X + 10, Y: before.Y + 10}, p.OnScreen(field), "the map follows the pointer")

	p.play(cannon, field)
	assert.Nil(t, p.card("Cannon"), "it has been played")
	assert.Equal(t, "Energy: 1 of 3", p.Find("Energy").Text())
	assert.Equal(t, "Cannon", built(field))
	p.play(p.card("Wizard"), free)
	assert.NotNil(t, p.card("Wizard"), "it costs too much")
	p.Wait(1)
	archers := func() (n int) {
		for _, card := range p.All("Card") {
			if label, _ := card.Child("Name"); label.Text() == "Archer" {
				n++
			}
		}
		return n
	}
	held := archers()
	p.play(p.card("Archer"), field)
	assert.Equal(t, held, archers(), "the field is taken")

	p.Click("End turn")
	assert.Empty(t, p.All("Card"))
	assert.True(t, p.Shown("Choice"))
	p.Click("End turn")
	p.Click("Menu")
	assert.False(t, p.Shown("Pause menu"), "nothing behind the window reacts")
	p.ClickAt(p.OnScreen(p.labelled("2", "Moat")))
	assert.False(t, p.Shown("Choice"))
	assert.NotNil(t, p.card("Moat"), "it is in the new hand")
	assert.Equal(t, "Energy: 3 of 3", p.Find("Energy").Text())
	assert.Len(t, p.All("Card"), 5)

	p.Click("Menu")
	p.Wait(1)
	assert.True(t, p.Shown("Pause menu"))
	assert.Equal(t, script.White(), p.Find("Pause menu").Tint(), "it has faded in")
	assert.NotZero(t, p.card("Moat").Position().Y, "the cards stand still")
	assert.EqualValues(t, "assets/music.wav", p.Music())
	p.Click("Resume")
	assert.False(t, p.Shown("Pause menu"))
	p.Wait(1)
	assert.Zero(t, p.card("Moat").Position().Y)
	p.Click("Menu")
	goblin := p.Find("Goblin")
	id, at := goblin.ID(), goblin.Position()
	p.Click("Main menu")
	p.away()
	assert.Empty(t, p.All("Goblin"))
	assert.Equal(t, "Most turns: 1", p.Find("Best").Text())
	assert.True(t, p.Shown("Best"))

	p.Click("Continue")
	p.away()
	goblin = p.Find("Goblin")
	require.Equal(t, id, goblin.ID(), "it is the same game")
	assert.InDelta(t, at.X, goblin.Position().X, 0.3)
	assert.Equal(t, "Cannon", built(p.Find("Field")))
	assert.NotNil(t, p.card("Moat"))
	assert.False(t, p.Shown("Pause menu"))
	p.Wait(1)
	assert.Greater(t, goblin.Position().X, at.X+0.6, "it walks on")
	p.fine()
}

// Goblins walk around the cards, so the last way cannot be closed.
func TestTheRoadStaysOpen(t *testing.T) {
	skipIfShort(t)
	p := newPlayer(t, "main")
	field := p.Find("Field")
	tiles, ok := p.Find("Map").Map()
	require.True(t, ok)
	gap := tiles.CellAt(field.Position())
	_, rows := tiles.Size()
	for y := range rows {
		if y != gap.Y && y != gap.Y-1 {
			tiles.SetTile(script.Cell{X: gap.X, Y: y}, 6)
		}
	}
	p.Wait(1)
	p.play(p.card("Cannon"), field)
	assert.NotNil(t, p.card("Cannon"), "it would close the only way")
	tiles.SetTile(script.Cell{X: gap.X, Y: 2}, 1)
	p.Wait(1)
	p.play(p.card("Cannon"), field)
	assert.Nil(t, p.card("Cannon"))
	assert.Equal(t, "Cannon", built(field))
	p.fine()
}

func TestMenusWithTheKeyboard(t *testing.T) {
	p := newPlayer(t, "menu")
	assert.Equal(t, "Play", p.Selected(), "there is nothing to continue")
	p.Press("ArrowDown")
	p.Press("Enter")
	assert.True(t, p.Shown("Help"))
	p.Press("Space")
	assert.False(t, p.Shown("Help"))
	assert.Equal(t, "How to play", p.Selected(), "it is where the player was")
	p.Press("ArrowUp")
	p.Press("Enter")
	require.Equal(t, "main", p.Scene())
	p.Wait(0.5)

	p.Press("Escape")
	assert.True(t, p.Shown("Pause menu"))
	assert.Equal(t, "Resume", p.Selected())
	p.MoveTo(p.OnScreen(p.Find("Pause menu")))
	p.MoveTo(p.OnScreen(p.Find("Main menu")))
	assert.Equal(t, "Main menu", p.Selected())
	p.Press("Tab")
	assert.Equal(t, "Resume", p.Selected(), "the mouse lies still")
	p.Press("Enter")
	assert.False(t, p.Shown("Pause menu"))
	assert.Equal(t, 1., p.Speed())
	p.fine()
}
