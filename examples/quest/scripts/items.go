package scripts

// item is something that can be in the bag. To add one, add it to items; talks,
// chests and foes hand it out by its name.
type item struct {
	Name  string
	About string
	Heals int // health it gives back; it is used up
	Hurts int // damage to a foe; it is used up
	Power int // of a weapon; the hero always holds the strongest
}

var items = []item{
	{Name: "Potion", About: "Gives back 20 health.", Heals: 20},
	{Name: "Honey cake", About: "Gives back 10 health.", Heals: 10},
	{Name: "Fire pot", About: "Throw it at a foe. It never misses.", Hurts: 16},
	{Name: "Wooden sword", About: "Better than nothing.", Power: 2},
	{Name: "Steel sword", About: "Tor's best work. Sharp and light.", Power: 6},
	{Name: "Iron key", About: "Heavy and cold. It must fit a big door."},
	{Name: "Hammer", About: "A smith's hammer. TOR is burnt into the handle."},
	{Name: "Silver bell", About: "The bell of Birkdal. It hums when you hold it."},
}

// itemNamed returns the item with a name.
func itemNamed(name string) item {
	for _, i := range items {
		if i.Name == name {
			return i
		}
	}
	return item{Name: name}
}
