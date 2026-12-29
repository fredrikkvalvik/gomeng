package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

// Tale is everything the game remembers about the hero and what has happened.
// Story owns it. Others get a copy, and must not change its lists.
type Tale struct {
	Level      int
	Experience int // since the last level
	Health     int
	Spirit     int
	Coins      int
	Bag        []Held
	Facts      []string // what has happened, such as "asked", and the IDs of opened chests and beaten foes
}

// Held is how many of an item are in the bag.
type Held struct {
	Item  string
	Count int
}

// newTale is how a new game begins.
func newTale() Tale {
	t := Tale{Level: 1, Bag: []Held{{Item: "Wooden sword", Count: 1}}}
	t.Health, t.Spirit = t.MostHealth(), t.MostSpirit()
	return t
}

func (t Tale) MostHealth() int { return 18 + 6*t.Level }

func (t Tale) MostSpirit() int { return 3 + t.Level }

// Needed is the experience it takes to get to the next level.
func (t Tale) Needed() int { return 6 + 4*t.Level }

// Power is the damage that the hero does, and up to 2 more.
func (t Tale) Power() int { return 1 + t.Level + t.Weapon().Power }

// Weapon is the strongest one in the bag.
func (t Tale) Weapon() item {
	best := item{Name: "Bare hands"}
	for _, held := range t.Bag {
		if i := itemNamed(held.Item); i.Power > best.Power {
			best = i
		}
	}
	return best
}

// Knows says if something has happened, or if an item is in the bag.
func (t Tale) Knows(fact string) bool {
	for _, known := range t.Facts {
		if known == fact {
			return true
		}
	}
	return t.Count(fact) > 0
}

func (t Tale) KnowsAll(facts []string) bool {
	for _, fact := range facts {
		if !t.Knows(fact) {
			return false
		}
	}
	return true
}

// Count is how many of an item are in the bag.
func (t Tale) Count(name string) int {
	for _, held := range t.Bag {
		if held.Item == name {
			return held.Count
		}
	}
	return 0
}

// Goal is what to do next.
func (t Tale) Goal() string {
	for _, g := range goals {
		if t.KnowsAll(g.When) {
			return g.Text
		}
	}
	return ""
}

// after returns the tale with what has happened in it. The lists are new, because
// others have the old ones.
func (t Tale) after(h Happened) Tale {
	facts := append([]string{}, t.Facts...)
	for _, fact := range h.Learn {
		if !t.Knows(fact) {
			facts = append(facts, fact)
		}
	}
	t.Facts = facts
	for _, name := range h.Give {
		t.Bag = counted(t.Bag, name, 1)
	}
	for _, name := range h.Take {
		t.Bag = counted(t.Bag, name, -1)
	}
	t.Coins = max(t.Coins+h.Coins, 0)
	t.Experience += h.Experience
	for t.Experience >= t.Needed() {
		t.Experience -= t.Needed()
		t.Level++
		h.Rest = true // a new level is as good as a night's sleep
	}
	t.Health = script.Clamp(t.Health+h.Health, 0, t.MostHealth())
	t.Spirit = script.Clamp(t.Spirit+h.Spirit, 0, t.MostSpirit())
	if h.Rest {
		t.Health, t.Spirit = t.MostHealth(), t.MostSpirit()
	}
	return t
}

// counted returns a bag with more or less of an item.
func counted(bag []Held, name string, more int) []Held {
	var changed []Held
	found := false
	for _, held := range bag {
		if held.Item == name {
			held.Count += more
			found = true
		}
		if held.Count > 0 {
			changed = append(changed, held)
		}
	}
	if !found && more > 0 {
		changed = append(changed, Held{Item: name, Count: more})
	}
	return changed
}
