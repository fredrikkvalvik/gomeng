package scripts

// Stats are what the hero can do. The first ones are baseStats, and upgrades add
// to them.
type Stats struct {
	Speed  float64 // pixels per second
	Health float64 // at most
	Reach  float64 // from how far gems come, in pixels
	Might  float64 // 0.1 is a tenth more damage
	Haste  float64 // 0.1 is a tenth less time between shots
	Armor  float64 // how much less each hit hurts
}

func baseStats() Stats { return Stats{Speed: 68, Health: 100, Reach: 30} }

// upgrade is something other than a weapon that the player can choose. To add
// one, a new entry in upgrades is enough.
type upgrade struct {
	Name, Words string
	Icon        int   // a frame of icons.png
	Most        int   // how often it can be chosen
	Adds        Stats // each time
}

var upgrades = []upgrade{
	{Name: "Boots", Words: "You walk faster", Icon: 4, Most: 4, Adds: Stats{Speed: 8}},
	{Name: "Heart", Words: "25 more health", Icon: 5, Most: 5, Adds: Stats{Health: 25}},
	{Name: "Magnet", Words: "Gems come from further away", Icon: 6, Most: 4, Adds: Stats{Reach: 16}},
	{Name: "Might", Words: "All weapons hurt more", Icon: 7, Most: 5, Adds: Stats{Might: 0.15}},
	{Name: "Haste", Words: "Weapons fire more often", Icon: 8, Most: 5, Adds: Stats{Haste: 0.08}},
	{Name: "Shield", Words: "Every hit hurts less", Icon: 9, Most: 4, Adds: Stats{Armor: 1.5}},
}

// rest is on offer when there is nothing else left to choose.
var rest = Offer{Name: "Rest", Words: "Get 40 health back", Icon: 5}

// restHealth is what it gives.
const restHealth = 40

// Offer is one of the things that the player can choose at a new level.
type Offer struct {
	Name, Words string
	Icon        int
	Level       int // the one it would have, or 0 if it has none
}

// offersFor returns everything that can still be chosen, when taken says how
// often each thing has been.
func offersFor(taken map[string]int) []Offer {
	var all []Offer
	for _, w := range weapons {
		if level := taken[w.Name]; level < len(w.Levels) {
			all = append(all, Offer{Name: w.Name, Words: w.Levels[level].Words, Icon: w.Icon, Level: level + 1})
		}
	}
	for _, u := range upgrades {
		if level := taken[u.Name]; level < u.Most {
			all = append(all, Offer{Name: u.Name, Words: u.Words, Icon: u.Icon, Level: level + 1})
		}
	}
	return all
}

// statsFor adds up what has been taken.
func statsFor(taken map[string]int) Stats {
	s := baseStats()
	for _, u := range upgrades {
		times := float64(taken[u.Name])
		s.Speed += u.Adds.Speed * times
		s.Health += u.Adds.Health * times
		s.Reach += u.Adds.Reach * times
		s.Might += u.Adds.Might * times
		s.Haste += u.Adds.Haste * times
		s.Armor += u.Adds.Armor * times
	}
	return s
}
