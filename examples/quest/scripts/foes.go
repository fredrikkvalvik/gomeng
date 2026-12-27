package scripts

// foeKind is a kind of foe. In the cave it is an animation of the sheet foes, and in
// a fight a frame of the sheet fight-foes, which has them in this order.
type foeKind struct {
	Kind    string
	Name    string
	Health  int
	Hits    int // the damage it does, and up to 2 more
	Dodges  int // of 100 attacks
	WindsUp int // every so many turns it waits, and then hits twice as hard; 0 for never

	Experience int
	Coins      int
	Loot       []string // names of items
	Learn      []string // facts, when it is beaten
	Boss       bool     // there is no way to flee
}

var foeKinds = []foeKind{
	{Kind: "slime", Name: "Slime", Health: 11, Hits: 2, Experience: 5, Coins: 2},
	{Kind: "bat", Name: "Bat", Health: 9, Hits: 3, Dodges: 30, Experience: 6, Coins: 2},
	{Kind: "goblin", Name: "Goblin", Health: 20, Hits: 4, WindsUp: 4, Experience: 10, Coins: 5},
	{Kind: "king", Name: "Goblin King", Health: 100, Hits: 6, WindsUp: 3, Experience: 40, Coins: 30,
		Loot: []string{"Silver bell"}, Learn: []string{"king beaten"}, Boss: true},
}

// foeOf returns a kind of foe and its place in foeKinds.
func foeOf(kind string) (foeKind, int) {
	for i, f := range foeKinds {
		if f.Kind == kind {
			return f, i
		}
	}
	return foeKind{Kind: kind, Name: kind, Health: 1}, 0
}
