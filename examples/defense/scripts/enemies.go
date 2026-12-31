package scripts

import "github.com/fredrikkvalvik/gomeng/engine/script"

func init() {
	script.RegisterData("enemies", func() EnemyKind { return EnemyKind{Health: 10, Speed: 1, Hurts: 1} })
	script.RegisterPreview(func(p script.Preview, enemy script.Ref[EnemyKind]) {
		p.Show("enemy", enemyOf(enemy).Template, script.Vec2{}, BeEnemy{Kind: enemy})
	})
}

// EnemyKind is everything there is to know about a kind of enemy. They are in
// data/enemies.toml.
type EnemyKind struct {
	Name     string
	Plural   string              // what several of them are called
	Walk     script.AnimationRef // what it looks like
	Template script.TemplateRef  // what walks on the map, with the script Enemy
	Health   int
	Speed    float64 // how fast it walks, in units per second
	Hurts    int     // the lives it takes when it gets to the castle

	Price int // how much of a wave it takes up; 0 if it is only in the last one
	From  int // the first wave it can be in
}

// enemyOf returns the kind of enemy with a key.
func enemyOf(key script.Ref[EnemyKind]) EnemyKind {
	kind, _ := key.Get()
	return kind
}

// unitPixels is how many pixels a unit is, as in game.toml.
const unitPixels = 16
