package scripts

// skill is something the hero can do in a fight for some spirit.
type skill struct {
	Name  string
	Cost  int
	Times int  // the damage of an ordinary attack, this many times; it never misses
	Guard bool // the foe's next attack does much less
}

var skills = []skill{
	{Name: "Power blow", Cost: 2, Times: 2},
	{Name: "Shield", Cost: 1, Guard: true},
}
