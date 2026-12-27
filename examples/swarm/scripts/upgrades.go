package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("upgrades", func() Upgrade { return Upgrade{Most: 1} })
}

// Stats are what the hero can do. The first ones are baseStats, and upgrades add
// to them.
type Stats struct {
	Speed  float64 // units per second
	Health float64 // at most
	Reach  float64 // from how far gems come
	Might  float64 // 0.1 is a tenth more damage
	Haste  float64 // 0.1 is a tenth less time between shots
	Armor  float64 // how much less each hit hurts
}

func baseStats() Stats { return Stats{Speed: 4.25, Health: 100, Reach: 1.9} }

// Upgrade is something other than a weapon that the player can choose. They are in
// data/upgrades.toml. To add one, a new entry is enough.
type Upgrade struct {
	Name, Words string
	Icon        int // a frame of icons.png
	Most        int // how often it can be chosen

	// What it adds each time, see Stats.
	Speed, Health, Reach, Might, Haste, Armor float64
}

// rest is on offer when there is nothing else left to choose.
var rest = Offer{Name: "Rest", Words: "Get 40 health back", Icon: 5}

// restHealth is what it gives.
const restHealth = 40

// Offer is one of the things that the player can choose at a new level: a weapon, an
// upgrade, or neither for a rest.
type Offer struct {
	Weapon      script.Ref[Weapon]
	Upgrade     script.Ref[Upgrade]
	Name, Words string
	Icon        int
	Level       int // the one it would have, or 0 if it has none
}

// taken says how often each thing has been chosen, by key.
type taken struct{ Weapons, Upgrades map[string]int }

// offers returns everything that can still be chosen.
func (t taken) offers() []Offer {
	var all []Offer
	for _, key := range script.AllData[Weapon]() {
		w, _ := key.Get()
		level := t.Weapons[string(key)]
		if level >= len(w.Levels) {
			continue
		}
		next, _ := w.at(level + 1)
		all = append(all, Offer{Weapon: key, Name: w.Name, Words: next.Words, Icon: w.Icon, Level: level + 1})
	}
	for _, key := range script.AllData[Upgrade]() {
		u, _ := key.Get()
		if level := t.Upgrades[string(key)]; level < u.Most {
			all = append(all, Offer{Upgrade: key, Name: u.Name, Words: u.Words, Icon: u.Icon, Level: level + 1})
		}
	}
	return all
}

// stats adds up what has been chosen.
func (t taken) stats() Stats {
	s := baseStats()
	for _, key := range script.AllData[Upgrade]() {
		u, _ := key.Get()
		times := float64(t.Upgrades[string(key)])
		s.Speed += u.Speed * times
		s.Health += u.Health * times
		s.Reach += u.Reach * times
		s.Might += u.Might * times
		s.Haste += u.Haste * times
		s.Armor += u.Armor * times
	}
	return s
}
