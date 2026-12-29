package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// talk is something that a person or a thing has to say. When the hero uses it,
// the first talk for it counts whose When is true, so the latest part of the
// story comes first. To add a line, add it to Lines.
type talk struct {
	Who  string
	Told bool     // nobody says it, so no name is shown
	When []string // facts, or names of items in the bag, that must all be there
	ID   string   // for a talk that only follows a choice

	Lines   []string // shown one after the other
	Choices []choice // shown with the last line, at most 3

	Do    Happened         // what comes of it, after the last line
	Scene script.SceneName // the scene to go to at the end
}

// choice is an answer the player can give.
type choice struct {
	Text  string
	Next  string // the ID of the talk that follows; empty to end it
	Price int    // in coins
	Poor  string // the ID of the talk that follows without enough coins
}

var talks = []talk{
	// Runa, the elder: the main quest

	{Who: "Runa", When: []string{"Silver bell"}, Lines: []string{
		"That sound... You have it! You have the silver bell!",
		"The Goblin King beaten, by someone from Birkdal. They will sing about this.",
		"Come. Tonight it rings again, and you shall be the one to pull the rope.",
	}, Do: Happened{Take: []string{"Silver bell"}, Learn: []string{"bell home"}}, Scene: "end"},
	{Who: "Runa", When: []string{"asked"}, Lines: []string{
		"The cave is north of the bridge. Odd will let you pass now.",
		"See Liv before you go, and rest with her if you get hurt.",
	}},
	{Who: "Runa", When: []string{"refused"}, Lines: []string{
		"You came back. Have you changed your mind about the bell?",
	}, Choices: []choice{{Text: "I will find it.", Next: "runa yes"}, {Text: "Not yet.", Next: "runa no"}}},
	{Who: "Runa", Lines: []string{
		"There you are! Something terrible has happened.",
		"The silver bell is gone. For a hundred years its sound has kept the creatures of the cave asleep.",
		"Last night the Goblin King himself came and took it. Now they are all awake.",
		"I am too old to go after him. Will you bring our bell home?",
	}, Choices: []choice{{Text: "I will find it.", Next: "runa yes"}, {Text: "That sounds dangerous.", Next: "runa no"}}},
	{ID: "runa yes", Who: "Runa", Lines: []string{
		"I knew it. Take this cake, I baked it this morning.",
		"The cave is across the bridge, to the north-east. Tell Odd that I sent you.",
	}, Do: Happened{Learn: []string{"asked"}, Give: []string{"Honey cake"}}},
	{ID: "runa no", Who: "Runa", Lines: []string{
		"It is. Think about it. But not for too long.",
	}, Do: Happened{Learn: []string{"refused"}}},

	// Odd, who guards the bridge

	{Who: "Odd", When: []string{"Silver bell"}, Lines: []string{"Is that... Quick, bring it to Runa!"}},
	{Who: "Odd", When: []string{"asked"}, Lines: []string{
		"So Runa sent you. Go on, then.",
		"When a goblin draws back its arm, use your shield. That is all I know, and it cost me a tooth.",
	}},
	{Who: "Odd", Lines: []string{
		"Halt! Nobody crosses the bridge today.",
		"There are creatures about. Ask Runa, by the well, if you do not believe me.",
	}},

	{Who: "Barrier", Told: true, Lines: []string{"The bridge is closed. Odd keeps an eye on it."}},

	// Tor, the smith: the side quest

	{Who: "Tor", When: []string{"hammer home"}, Lines: []string{
		"How is the sword? Keep it dry, and it will outlive us both.",
	}},
	{Who: "Tor", When: []string{"Hammer"}, Lines: []string{
		"My hammer! I would know it anywhere.",
		"A promise is a promise. I have kept this one for someone who deserves it.",
		"You got the Steel sword!",
	}, Do: Happened{Take: []string{"Hammer"}, Give: []string{"Steel sword"}, Learn: []string{"hammer home"}}},
	{Who: "Tor", When: []string{"tor asked"}, Lines: []string{
		"No hammer yet? I last had it by the lake in the cave.",
	}},
	{Who: "Tor", Lines: []string{
		"A smith without a hammer. Laugh if you like.",
		"I was after iron in the cave when the bats came. I ran, and it is still lying there by the lake.",
		"Bring it back, and I will give you a real sword for that wooden one.",
	}, Do: Happened{Learn: []string{"tor asked"}}},

	// Liv, the healer

	{Who: "Liv", When: []string{"liv met"}, Lines: []string{
		"Let me look at you. What do you need?",
	}, Choices: []choice{
		{Text: "Rest a while.", Next: "liv rest"},
		{Text: "A potion. (5 coins)", Next: "liv sold", Price: 5, Poor: "liv poor"},
		{Text: "Nothing, thanks."},
	}},
	{Who: "Liv", Lines: []string{
		"You are going to do something foolish. I can tell.",
		"Here, two potions. Choose them in your bag, or in a fight.",
		"Come back whenever you are hurt. Resting is free.",
	}, Do: Happened{Learn: []string{"liv met"}, Give: []string{"Potion", "Potion"}, Rest: true}},
	{ID: "liv rest", Who: "Liv", Lines: []string{"There. As good as new."}, Do: Happened{Rest: true}},
	{ID: "liv sold", Who: "Liv", Lines: []string{"Do not drink it all at once."}, Do: Happened{Give: []string{"Potion"}}},
	{ID: "liv poor", Who: "Liv", Lines: []string{"The herbs cost me five coins, dear. I have heard that goblins carry some."}},

	// Pip, who knows things

	{Who: "Pip", When: []string{"Silver bell"}, Lines: []string{"Ding dong! Ding dong! Can I ring it? Please?"}},
	{Who: "Pip", When: []string{"asked"}, Lines: []string{
		"Bats are hard to hit. But my brother says that a power blow always lands!",
		"And there is a chest behind the trees in the south. I did not open it. I only looked.",
	}},
	{Who: "Pip", Lines: []string{"It was so quiet last night. No bell. I did not like it."}},

	// Things

	{Who: "Sign", Lines: []string{"BIRKDAL. North-east, across the bridge: the cave. KEEP OUT!"}},
	{Who: "Well", Lines: []string{"You drop a pebble. After a while: plop."}},
	{Who: "Old sign", Lines: []string{"The letters are scratched into the rock: KING THIS WAY. KNOCK FIRST."}},
	{Who: "Iron door", When: []string{"Iron key"}, Lines: []string{
		"The key turns with a groan. The door swings open.",
	}, Do: Happened{Take: []string{"Iron key"}, Learn: []string{"door open"}}},
	{Who: "Iron door", Lines: []string{"It is locked. Somebody in here must have the key."}},
	{Who: "Lost hammer", Lines: []string{
		"A hammer lies by the water, with TOR burnt into the handle.",
		"You got the Hammer!",
	}, Do: Happened{Give: []string{"Hammer"}, Learn: []string{"hammer found"}}},

	// When the hero comes in at an entrance with this name

	{Who: "Start", Told: true, Lines: []string{
		"Birkdal, early in the morning. Something is wrong.",
		"It is the silence. The silver bell did not ring at dawn.",
	}},
	{Who: "Home", Told: true, Lines: []string{
		"You wake up in front of your own house. Everything hurts a little less than it should.",
		"Liv: \"Odd carried you all the way. Rest before you go back, and take potions with you!\"",
	}},
}

// goal is what the player is to do next. As with talks, the first one counts
// whose When is true.
type goal struct {
	When []string
	Text string
}

var goals = []goal{
	{When: []string{"bell home"}}, // nothing
	{When: []string{"Silver bell"}, Text: "Bring the bell to Runa"},
	{When: []string{"door open"}, Text: "Face the Goblin King"},
	{When: []string{"Iron key"}, Text: "Open the iron door in the cave"},
	{When: []string{"asked"}, Text: "Find the bell in the cave"},
	{Text: "Talk to Runa, by the well"},
}

// talkOf returns what somebody has to say now, or false for nothing.
func talkOf(who string, tale Tale) (talk, bool) {
	for _, t := range talks {
		if t.Who == who && t.ID == "" && tale.KnowsAll(t.When) {
			return t, true
		}
	}
	return talk{}, false
}

// talkWith returns the talk that follows a choice.
func talkWith(id string) (talk, bool) {
	for _, t := range talks {
		if t.ID == id && id != "" {
			return t, true
		}
	}
	return talk{}, false
}
