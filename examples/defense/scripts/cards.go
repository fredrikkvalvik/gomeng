package scripts

// What a card does where it is dropped.
const (
	builds = "builds" // it becomes a tower or a wall, which enemies walk around
	waits  = "waits"  // it lies there until an enemy steps on it, and bursts
	helps  = "helps"  // it does something at once, wherever it is dropped
)

// CardKind is everything there is to know about a card.
type CardKind struct {
	Name  string
	Words string // what it does, for the player
	Does  string // one of the above
	Cost  int    // energy
	Look  int    // the frame in assets/things.png

	Range  float64 // how far a tower shoots, in units; 0 for a wall
	Pause  float64 // seconds between two shots
	Shot   int     // the frame in assets/shots.png
	Damage int
	Splash float64 // units around the hit in which everything is hurt, or 0
	Slow   float64 // seconds that those who are hit walk at half speed

	Draw   int // cards to draw
	Energy int // energy to get

	Copies int // how many are in the deck at the start of a run
}

// cardKinds are all cards. To add one, add it here: it is offered after a wave
// like the others.
var cardKinds = []CardKind{
	{Name: "Archer", Words: "Shoots fast at one enemy", Does: builds, Cost: 1, Look: 0,
		Range: 2.6, Pause: 0.7, Shot: 0, Damage: 2, Copies: 4},
	{Name: "Cannon", Words: "Slow, but hits an area", Does: builds, Cost: 2, Look: 1,
		Range: 2.9, Pause: 1.8, Shot: 1, Damage: 5, Splash: 1.1, Copies: 1},
	{Name: "Frost", Words: "Slows one enemy down", Does: builds, Cost: 1, Look: 2,
		Range: 2.6, Pause: 1.1, Shot: 2, Damage: 1, Slow: 1.6, Copies: 1},
	{Name: "Wall", Words: "Enemies must walk around it", Does: builds, Cost: 1, Look: 3, Copies: 2},
	{Name: "Fireball", Words: "Bursts when an enemy steps on it", Does: waits, Cost: 1, Look: 4,
		Damage: 14, Splash: 1.5, Copies: 1},
	{Name: "Supplies", Words: "Draw two cards", Does: helps, Look: 5, Draw: 2, Copies: 1},

	{Name: "Ballista", Words: "Strong shots, very far", Does: builds, Cost: 2, Look: 6,
		Range: 4.9, Pause: 1.6, Shot: 3, Damage: 9},
	{Name: "Mortar", Words: "Hits a large area, far away", Does: builds, Cost: 3, Look: 7,
		Range: 4.1, Pause: 2.4, Shot: 1, Damage: 9, Splash: 1.75},
	{Name: "Blizzard", Words: "Slows everything in an area", Does: builds, Cost: 2, Look: 8,
		Range: 2.9, Pause: 1.5, Shot: 2, Damage: 2, Splash: 1.5, Slow: 2},
	{Name: "Meteor", Words: "Like Fireball, but huge", Does: waits, Cost: 2, Look: 9,
		Damage: 36, Splash: 2.4},
	{Name: "Feast", Words: "Get two energy", Does: helps, Look: 10, Energy: 2},
}

// cardNamed returns the card with a name. Messages and saved games have only the
// name, so that a changed number counts for old ones too.
func cardNamed(name string) CardKind {
	for _, card := range cardKinds {
		if card.Name == name {
			return card
		}
	}
	return CardKind{Name: name}
}
