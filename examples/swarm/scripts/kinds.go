package scripts

// kind is one sort of enemy. To add one, make a template with its name and an
// entity called Enemy, whose sheet has the frames in white below the others.
// Then add it here and to the plan.
type kind struct {
	Name    string
	Health  float64
	Speed   float64 // units per second
	Damage  float64 // when it touches the hero
	Radius  float64 // units
	Weight  float64 // how little a push moves it; 1 is normal
	Worth   int     // of the gem it leaves
	Flies   bool    // over trees and stones
	Sway    float64 // how fast it goes from side to side, in units per second
	Dash    float64 // seconds from one dash to the next, or 0
	Boss    bool    // beating it wins the run
	Range   float64 // how close it comes, for those that shoot
	Darts   int     // how many it shoots at once, or 0
	Spread  float64 // degrees between two darts
	Pause   float64 // seconds between two shots
	DartHit float64 // the damage of a dart
}

var kinds = []kind{
	{Name: "blob", Health: 6, Speed: 1.5, Damage: 5, Radius: 0.375, Weight: 1, Worth: 1},
	{Name: "bat", Health: 5, Speed: 3.1, Damage: 4, Radius: 0.3, Weight: 0.7, Worth: 1, Flies: true, Sway: 2.5},
	{Name: "skull", Health: 16, Speed: 2.1, Damage: 7, Radius: 0.375, Weight: 1.2, Worth: 2},
	{Name: "spitter", Health: 14, Speed: 1.9, Damage: 7, Radius: 0.375, Weight: 1, Worth: 3, Range: 5.9, Darts: 1, Pause: 3.2, DartHit: 8},
	{Name: "brute", Health: 70, Speed: 1.6, Damage: 14, Radius: 0.625, Weight: 5, Worth: 10},
	{Name: "reaper", Health: 17000, Speed: 2.4, Damage: 24, Radius: 0.875, Weight: 60, Worth: 0, Flies: true, Dash: 5, Boss: true, Darts: 18, Spread: 360. / 18, Pause: 2.6, DartHit: 12},
}

// widest is the largest Radius there is.
const widest = 0.875

// kindNamed returns nil if there is none.
func kindNamed(name string) *kind {
	for i := range kinds {
		if kinds[i].Name == name {
			return &kinds[i]
		}
	}
	return nil
}
