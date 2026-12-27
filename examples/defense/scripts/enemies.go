package scripts

// EnemyKind is everything there is to know about a kind of enemy.
type EnemyKind struct {
	Name   string
	Plural string
	Image  string  // four frames of a walk
	Size   float64 // of a frame, in pixels
	Health int
	Speed  float64 // units per second
	Hurts  int     // the lives it takes when it gets to the castle

	Price int // how much of a wave it takes up; 0 if it is only in the last one
	From  int // the first wave it can be in
}

// boss is the name of the enemy that only the last wave has.
const boss = "ogre king"

var enemyKinds = []EnemyKind{
	{Name: "goblin", Plural: "goblins", Image: "assets/goblin.png", Size: 16, Health: 9, Speed: 1.25, Hurts: 1, Price: 2, From: 1},
	{Name: "wolf", Plural: "wolves", Image: "assets/wolf.png", Size: 16, Health: 10, Speed: 2.4, Hurts: 1, Price: 3, From: 2},
	{Name: "ogre", Plural: "ogres", Image: "assets/ogre.png", Size: 16, Health: 55, Speed: 0.75, Hurts: 2, Price: 7, From: 3},
	{Name: boss, Plural: "ogre kings", Image: "assets/boss.png", Size: 32, Health: 480, Speed: 0.625, Hurts: 10},
}

// enemyNamed returns the kind of enemy with a name.
func enemyNamed(name string) EnemyKind {
	for _, kind := range enemyKinds {
		if kind.Name == name {
			return kind
		}
	}
	return enemyKinds[0]
}

// unitPixels is how many pixels a unit is, as in main.go.
const unitPixels = 16
